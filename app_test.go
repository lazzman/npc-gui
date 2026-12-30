package main

import (
	"context"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"

	"npc-gui/internal/model"
	"npc-gui/internal/npcrun"
	"npc-gui/internal/store"
	"npc-gui/internal/tray"
)

func testProfileApp(t *testing.T, dir string) *App {
	t.Helper()
	storage, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &App{
		dataDir: dir,
		store:   storage,
		manager: npcrun.NewManager(dir, 500, func(string, any) {}, slog.Default()),
	}
}

func TestLaunchProfileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	app := testProfileApp(t, dir)
	preview := app.ImportCommand("npc -launch=npc://fixture-client@edge.example.test:8024/ws?subprotocol=binary&admit_key=fixture%2Baccess -proxy=socks5://proxy.example.test:1080 -proto_version=0")
	if len(preview.Errors) != 0 || len(preview.Candidates) != 1 || len(app.store.Profiles()) != 0 {
		t.Fatal("parsing must yield one unsaved profile")
	}
	draft := preview.Candidates[0].Profile
	draft.AdmitKey = " " + draft.AdmitKey + " "
	saved := app.CommitImport([]model.Profile{draft})
	if !saved.Result.OK || len(saved.Profiles) != 1 {
		t.Fatalf("failed to commit launch profile: %s", saved.Result.Message)
	}
	profileID := saved.Profiles[0].ID
	reloaded := testProfileApp(t, dir)
	profile, found := reloaded.store.GetProfile(profileID)
	if !found || profile.AdmitKey != "fixture+access" || profile.VKey != "fixture-client" || profile.Subprotocol != "binary" || profile.ConnType != "auto" || profile.ProtoVersion == nil || *profile.ProtoVersion != 0 || profile.ProxyURL != "socks5://proxy.example.test:1080" {
		t.Fatal("launch fields did not survive commit and reload")
	}
	config, err := os.ReadFile(reloaded.store.ConfigPath(profileID))
	if err != nil {
		t.Fatal(err)
	}
	revealed := reloaded.PreviewConfig(profileID, true)
	if revealed.Content != string(config) || !strings.Contains(revealed.Content, "admit_key=fixture%2Baccess") || !strings.Contains(revealed.Content, "vkey=fixture-client") || !strings.Contains(revealed.Command, "-proto_version=0") {
		t.Fatal("explicit preview and persisted configuration must match")
	}
	masked := reloaded.PreviewConfig(profileID, false)
	if strings.Contains(masked.Content+masked.Command+revealed.Command, "fixture") || !strings.Contains(masked.Content, "subprotocol=binary") {
		t.Fatal("default preview or process arguments exposed a credential or lost its transport")
	}
}

func TestInvalidLaunchDoesNotWritePartialProfiles(t *testing.T) {
	app := testProfileApp(t, t.TempDir())
	valid := model.NewProfile()
	valid.Server = "edge.example.test:8024/ws"
	valid.Name = "fixture"
	valid.VKey = "fixture-client"
	valid.ConnType = "auto"
	for _, suffix := range []string{"%zz", "?admit_key=fixture-hidden", "?%61DMIT_KEY=fixture-hidden"} {
		invalid := valid
		invalid.Server += suffix
		if suffix == "%zz" {
			invalid.AdmitKey = "fixture-hidden"
		}
		manual := app.SaveProfile(invalid)
		batch := app.CommitImport([]model.Profile{valid, invalid})
		for _, result := range []model.OperationResult{manual.Result, batch.Result} {
			if result.OK || result.FieldErrors["server"] == "" || strings.Contains(result.Message+result.FieldErrors["server"], "fixture-hidden") {
				t.Fatal("expected a value-free server validation error")
			}
		}
		if len(batch.Profiles) != 0 || len(app.store.Profiles()) != 0 {
			t.Fatal("invalid manual or batch submission wrote a profile")
		}
	}
}

func TestTraySnapshotAndToggleProfile(t *testing.T) {
	app := testProfileApp(t, t.TempDir())
	p1 := model.NewProfile()
	p1.Name = "生产环境"
	p1.Server = "edge1.example.test:8024"
	p1.VKey = "fixture-key-1"
	p1.ConnType = "tls"
	saved1 := app.SaveProfile(p1)
	if !saved1.Result.OK {
		t.Fatalf("save p1 failed: %s", saved1.Result.Message)
	}

	p2 := model.NewProfile()
	p2.Name = "测试环境"
	p2.Server = "edge2.example.test:8024"
	p2.VKey = "fixture-key-2"
	p2.ConnType = "tcp"
	saved2 := app.SaveProfile(p2)
	if !saved2.Result.OK {
		t.Fatalf("save p2 failed: %s", saved2.Result.Message)
	}

	snap := app.TraySnapshot()
	if snap.Total != 2 || len(snap.Profiles) != 2 {
		t.Fatalf("expected 2 tray profiles, got total=%d len=%d", snap.Total, len(snap.Profiles))
	}
	if snap.Profiles[0].ID != saved1.Profile.ID || snap.Profiles[0].Name != "生产环境" || snap.Profiles[0].State != model.StateStopped || snap.Profiles[0].Active {
		t.Fatalf("unexpected first tray profile: %+v", snap.Profiles[0])
	}
	if snap.Profiles[1].ID != saved2.Profile.ID || snap.Profiles[1].Name != "测试环境" || snap.Profiles[1].State != model.StateStopped || snap.Profiles[1].Active {
		t.Fatalf("unexpected second tray profile: %+v", snap.Profiles[1])
	}

	// Without an npc binary configured, toggling a stopped profile attempts to start it and reports a readable error.
	if err := app.TrayToggleProfile(saved1.Profile.ID); err == nil || !strings.Contains(err.Error(), "npc") {
		t.Fatalf("expected missing npc binary error on tray start, got %v", err)
	}
	if err := app.TrayToggleProfile("nonexistent"); err == nil {
		t.Fatal("expected error for unknown profile id")
	}
	if snap.Profiles[0].Host != "edge1.example.test" || snap.Profiles[1].Host != "edge2.example.test" {
		t.Fatalf("unexpected tray hosts: %+v", snap.Profiles)
	}
}

func TestTrayHostOnlySanitizesCredentialsAndVariants(t *testing.T) {
	cases := map[string]string{
		"edge.example.test:8024":                            "edge.example.test",
		"edge.example.test:8024/ws":                         "edge.example.test",
		"edge.example.test:8024@sni.example.test/ws":        "edge.example.test",
		"[2001:db8::1]:8024":                                "2001:db8::1",
		"edge.example.test:8024?vkey=secret&admit_key=hide": "edge.example.test",
		"npc://secret-vkey@edge.example.test:8024/ws?a=1":   "edge.example.test",
	}
	for raw, want := range cases {
		got := trayHostOnly(raw)
		if got != want || strings.Contains(got, "secret") || strings.Contains(got, "hide") {
			t.Fatalf("trayHostOnly(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestCloseToTrayAndShowWindowToggleDockOrder(t *testing.T) {
	app := testProfileApp(t, t.TempDir())
	app.ctx = context.Background()
	app.tray = tray.New(app)

	var events []string
	app.hideWindowFn = func(context.Context) { events = append(events, "hide") }
	app.showWindowFn = func(context.Context) { events = append(events, "show") }
	app.setDockVisFn = func(visible bool) {
		if visible {
			events = append(events, "dock:true")
		} else {
			events = append(events, "dock:false")
		}
	}

	if !app.beforeClose(app.ctx) {
		t.Fatal("expected beforeClose to intercept close when minimize-to-tray is enabled")
	}
	app.ShowWindow()
	app.secondInstance(options.SecondInstanceData{})

	want := []string{"hide", "dock:false", "dock:true", "show", "dock:true", "show"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("unexpected window/dock sequence: got %v, want %v", events, want)
	}

	app.mu.Lock()
	app.quitting = true
	app.mu.Unlock()
	app.ShowWindow()
	if app.beforeClose(app.ctx) {
		t.Fatal("expected beforeClose to allow exit when quitting")
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("expected no window/dock calls while quitting, got %v", events)
	}
}

func TestBeforeCloseDoesNotHideDockWhenMinimizeToTrayDisabled(t *testing.T) {
	app := testProfileApp(t, t.TempDir())
	app.ctx = context.Background()
	app.tray = tray.New(app)

	settings := app.currentSettings()
	settings.MinimizeToTray = false
	if _, err := app.store.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	var events []string
	app.hideWindowFn = func(context.Context) { events = append(events, "hide") }
	app.setDockVisFn = func(visible bool) { events = append(events, "dock") }

	if app.beforeClose(app.ctx) {
		t.Fatal("expected beforeClose to allow exit when minimize-to-tray is disabled and no profiles run")
	}
	if len(events) != 0 {
		t.Fatalf("expected no hide or dock calls, got %v", events)
	}
}

func TestBeforeCloseDoesNotHideDockWhenTrayNotStarted(t *testing.T) {
	app := testProfileApp(t, t.TempDir())
	app.ctx = context.Background()
	// TrayEnabled and MinimizeToTray are both true by default, but tray was never started (app.tray == nil).

	var events []string
	app.hideWindowFn = func(context.Context) { events = append(events, "hide") }
	app.setDockVisFn = func(visible bool) { events = append(events, "dock") }

	if app.beforeClose(app.ctx) {
		t.Fatal("expected beforeClose to allow exit when tray is not started")
	}
	if len(events) != 0 {
		t.Fatalf("expected no hide or dock calls without started tray, got %v", events)
	}
}

func TestShowWindowSkipsDockWhenContextUnavailable(t *testing.T) {
	app := testProfileApp(t, t.TempDir())
	// Neither ctx nor showWindowFn is set.
	dockCalled := false
	app.setDockVisFn = func(bool) { dockCalled = true }

	app.ShowWindow()
	app.secondInstance(options.SecondInstanceData{})

	if dockCalled {
		t.Fatal("expected setDockVisible not to be called when window context is unavailable")
	}
}

func TestApplyHiddenStartupDockPolicy(t *testing.T) {
	t.Run("hidden with tray hides dock and fires fallback when tray stays inactive", func(t *testing.T) {
		app := testProfileApp(t, t.TempDir())
		app.SetStartHidden(true)
		app.hiddenFallbackDelay = 25 * time.Millisecond
		app.trayActiveFn = func() bool { return false }

		var (
			mu       sync.Mutex
			events   []string
			fallback = make(chan struct{}, 1)
		)
		app.showWindowFn = func(context.Context) {
			mu.Lock()
			events = append(events, "show")
			mu.Unlock()
			select {
			case fallback <- struct{}{}:
			default:
			}
		}
		app.setDockVisFn = func(visible bool) {
			mu.Lock()
			if visible {
				events = append(events, "dock:true")
			} else {
				events = append(events, "dock:false")
			}
			mu.Unlock()
		}

		settings := model.DefaultSettings()
		settings.TrayEnabled = true
		app.applyHiddenStartup(settings)

		select {
		case <-fallback:
		case <-time.After(time.Second):
			t.Fatal("expected hidden-startup fallback to show window when tray never becomes ready")
		}

		mu.Lock()
		got := append([]string(nil), events...)
		mu.Unlock()
		want := []string{"dock:false", "dock:true", "show"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("hidden with tray skips fallback when tray becomes active", func(t *testing.T) {
		app := testProfileApp(t, t.TempDir())
		app.SetStartHidden(true)
		app.hiddenFallbackDelay = 25 * time.Millisecond
		app.trayActiveFn = func() bool { return true }

		var (
			mu     sync.Mutex
			events []string
		)
		app.showWindowFn = func(context.Context) {
			mu.Lock()
			events = append(events, "show")
			mu.Unlock()
		}
		app.setDockVisFn = func(visible bool) {
			mu.Lock()
			if visible {
				events = append(events, "dock:true")
			} else {
				events = append(events, "dock:false")
			}
			mu.Unlock()
		}

		settings := model.DefaultSettings()
		settings.TrayEnabled = true
		app.applyHiddenStartup(settings)

		time.Sleep(80 * time.Millisecond)

		mu.Lock()
		got := append([]string(nil), events...)
		mu.Unlock()
		want := []string{"dock:false"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("hidden with tray cancels fallback on shutdown", func(t *testing.T) {
		app := testProfileApp(t, t.TempDir())
		app.SetStartHidden(true)
		app.hiddenFallbackDelay = 25 * time.Millisecond
		app.trayActiveFn = func() bool { return false }

		var (
			mu     sync.Mutex
			events []string
		)
		app.showWindowFn = func(context.Context) {
			mu.Lock()
			events = append(events, "show")
			mu.Unlock()
		}
		app.setDockVisFn = func(visible bool) {
			mu.Lock()
			if visible {
				events = append(events, "dock:true")
			} else {
				events = append(events, "dock:false")
			}
			mu.Unlock()
		}

		settings := model.DefaultSettings()
		settings.TrayEnabled = true
		app.applyHiddenStartup(settings)
		app.shutdown(context.Background())

		time.Sleep(80 * time.Millisecond)

		mu.Lock()
		got := append([]string(nil), events...)
		mu.Unlock()
		want := []string{"dock:false"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("expected shutdown to cancel fallback timer, got %v, want %v", got, want)
		}
	})

	t.Run("stale fallback callback is ignored after beforeClose exit", func(t *testing.T) {
		app := testProfileApp(t, t.TempDir())
		app.ctx = context.Background()
		app.SetStartHidden(true)
		app.hiddenFallbackDelay = time.Hour
		app.trayActiveFn = func() bool { return false }

		settings := app.currentSettings()
		settings.TrayEnabled = true
		settings.MinimizeToTray = false
		if _, err := app.store.SaveSettings(settings); err != nil {
			t.Fatal(err)
		}

		var (
			mu     sync.Mutex
			events []string
		)
		app.showWindowFn = func(context.Context) {
			mu.Lock()
			events = append(events, "show")
			mu.Unlock()
		}
		app.setDockVisFn = func(visible bool) {
			mu.Lock()
			if visible {
				events = append(events, "dock:true")
			} else {
				events = append(events, "dock:false")
			}
			mu.Unlock()
		}

		app.applyHiddenStartup(settings)
		app.mu.RLock()
		staleGen := app.hiddenFallbackGen
		app.mu.RUnlock()

		// beforeClose allows exit without setting quitting; it must invalidate the pending generation.
		if app.beforeClose(app.ctx) {
			t.Fatal("expected beforeClose to allow exit when minimize-to-tray is disabled")
		}
		// Simulate Timer.Stop() returning false for a callback that already started with staleGen.
		app.runHiddenFallback(staleGen)

		mu.Lock()
		got := append([]string(nil), events...)
		mu.Unlock()
		want := []string{"dock:false"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("expected stale callback after beforeClose not to restore window/dock, got %v, want %v", got, want)
		}
	})

	t.Run("stale fallback callback is ignored when canceled during trayActive", func(t *testing.T) {
		app := testProfileApp(t, t.TempDir())
		app.ctx = context.Background()
		app.SetStartHidden(true)
		app.hiddenFallbackDelay = time.Hour

		var (
			mu     sync.Mutex
			events []string
		)
		app.hideWindowFn = func(context.Context) {
			mu.Lock()
			events = append(events, "hide")
			mu.Unlock()
		}
		app.showWindowFn = func(context.Context) {
			mu.Lock()
			events = append(events, "show")
			mu.Unlock()
		}
		app.setDockVisFn = func(visible bool) {
			mu.Lock()
			if visible {
				events = append(events, "dock:true")
			} else {
				events = append(events, "dock:false")
			}
			mu.Unlock()
		}

		// Simulate the user showing and immediately re-hiding the window while trayActive() is running.
		app.trayActiveFn = func() bool {
			app.ShowWindow()
			app.hideToTray(app.ctx)
			return false
		}

		settings := model.DefaultSettings()
		settings.TrayEnabled = true
		app.applyHiddenStartup(settings)
		app.mu.RLock()
		staleGen := app.hiddenFallbackGen
		app.mu.RUnlock()

		app.runHiddenFallback(staleGen)

		mu.Lock()
		got := append([]string(nil), events...)
		mu.Unlock()
		want := []string{"dock:false", "dock:true", "show", "hide", "dock:false"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("expected stale callback not to re-show window after user hide, got %v, want %v", got, want)
		}
	})

	t.Run("hidden without tray shows window and keeps dock", func(t *testing.T) {
		app := testProfileApp(t, t.TempDir())
		app.SetStartHidden(true)

		var events []string
		app.showWindowFn = func(context.Context) { events = append(events, "show") }
		app.setDockVisFn = func(visible bool) {
			if visible {
				events = append(events, "dock:true")
			} else {
				events = append(events, "dock:false")
			}
		}

		settings := model.DefaultSettings()
		settings.TrayEnabled = false
		app.applyHiddenStartup(settings)

		want := []string{"dock:true", "show"}
		if !reflect.DeepEqual(events, want) {
			t.Fatalf("got %v, want %v", events, want)
		}
	})

	t.Run("normal startup leaves dock untouched", func(t *testing.T) {
		app := testProfileApp(t, t.TempDir())

		var events []string
		app.showWindowFn = func(context.Context) { events = append(events, "show") }
		app.setDockVisFn = func(visible bool) { events = append(events, "dock") }

		app.applyHiddenStartup(model.DefaultSettings())
		if len(events) != 0 {
			t.Fatalf("expected no events on normal startup, got %v", events)
		}
	})
}
