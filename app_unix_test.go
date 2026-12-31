//go:build !windows

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"npc-gui/internal/model"
	"npc-gui/internal/npcrun"
	"npc-gui/internal/tray"
)

func writeFakeNpcScript(t *testing.T, dir, body string) string {
	t.Helper()
	script := filepath.Join(dir, "fake-npc.sh")
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

func saveFixtureProfile(t *testing.T, app *App, name, server string) model.Profile {
	t.Helper()
	p := model.NewProfile()
	p.Name = name
	p.Server = server
	p.VKey = "fixture-vkey"
	p.ConnType = "tls"
	res := app.SaveProfile(p)
	if !res.Result.OK {
		t.Fatalf("save profile %s failed: %s", name, res.Result.Message)
	}
	return res.Profile
}

func waitForManagerLog(t *testing.T, manager *npcrun.Manager, profileID, text string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		for _, entry := range manager.Logs(profileID, 0, 100).Entries {
			if entry.Text == text {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("did not observe npc log %q before timeout", text)
}

func TestStartAllSkipsErrorProfileWithLivePIDAndTrayToggleStopsIt(t *testing.T) {
	dir := t.TempDir()
	app := testProfileApp(t, dir)
	defer app.manager.Close()

	// Emit a fatal-style error line while staying alive so state=error with PID>0.
	script := writeFakeNpcScript(t, dir, "#!/bin/sh\necho '2026-12-29T12:00:00+08:00 ERR web_user may have been occupied'\nsleep 20\n")
	app.binary = &model.BinaryInfo{Path: script, Version: "0.0.1"}
	app.manager.SetBinary(script, "0.0.1")

	p1 := saveFixtureProfile(t, app, "异常存活节点", "edge1.example.test:8024")
	p2 := saveFixtureProfile(t, app, "待启动节点", "edge2.example.test:8024")

	if res := app.StartProfile(p1.ID); !res.OK {
		t.Fatalf("StartProfile(p1) failed: %+v", res)
	}

	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		info := app.manager.Get(p1.ID)
		if info.State == model.StateError && info.PID > 0 {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	info := app.manager.Get(p1.ID)
	if info.State != model.StateError || info.PID <= 0 {
		t.Fatalf("expected p1 in error state with live PID, got %+v", info)
	}

	snap := app.TraySnapshot()
	if len(snap.Profiles) != 2 || !snap.Profiles[0].Active || snap.Profiles[0].State != model.StateError {
		t.Fatalf("unexpected tray snapshot for error+PID profile: %+v", snap.Profiles)
	}

	// StartAll must skip p1 (error with PID > 0) and only start p2.
	results := app.StartAll()
	if len(results) != 1 || results[0].ProfileID != p2.ID || !results[0].OK {
		t.Fatalf("expected StartAll to skip active error profile p1 and start only p2, got %+v", results)
	}

	// Toggling p1 from tray must stop the lingering process.
	if err := app.TrayToggleProfile(p1.ID); err != nil {
		t.Fatalf("TrayToggleProfile(p1) stop failed: %v", err)
	}
	after := app.manager.Get(p1.ID)
	if after.State != model.StateStopped || after.PID != 0 {
		t.Fatalf("expected p1 stopped with PID 0, got %+v", after)
	}
}

func TestTrayToggleProfileCallsStopWhileStopping(t *testing.T) {
	for iteration := 1; iteration <= 3; iteration++ {
		t.Run(fmt.Sprintf("iteration_%d", iteration), exerciseTrayToggleProfileCallsStopWhileStopping)
	}
}

func exerciseTrayToggleProfileCallsStopWhileStopping(t *testing.T) {
	dir := t.TempDir()
	app := testProfileApp(t, dir)

	// Publish readiness only after installing the trap; hold the process until the test releases it.
	script := writeFakeNpcScript(t, dir, "#!/bin/sh\ntrap 'trap \"\" TERM; printf \"NPC_TEST_STOPPING\\n\"; while [ ! -f .stop-test-release ]; do sleep 0.01; done; exit 0' TERM\nprintf 'NPC_TEST_READY\\n'\nwhile true; do sleep 0.05; done\n")
	app.binary = &model.BinaryInfo{Path: script, Version: "0.0.1"}
	app.manager.SetBinary(script, "0.0.1")

	p := saveFixtureProfile(t, app, "慢停止节点", "edge1.example.test:8024")
	releaseFile := filepath.Join(filepath.Dir(app.store.ConfigPath(p.ID)), ".stop-test-release")
	defer func() {
		_ = os.WriteFile(releaseFile, []byte("release"), 0o600)
		app.manager.Close()
	}()
	if res := app.StartProfile(p.ID); !res.OK {
		t.Fatalf("StartProfile failed: %+v", res)
	}
	waitForManagerLog(t, app.manager, p.ID, "NPC_TEST_READY", 3*time.Second)

	firstStopDone := make(chan model.OperationResult, 1)
	go func() {
		firstStopDone <- app.StopProfile(p.ID)
	}()
	waitForManagerLog(t, app.manager, p.ID, "NPC_TEST_STOPPING", 2*time.Second)
	if info := app.manager.Get(p.ID); info.State != model.StateStopping || info.PID <= 0 {
		t.Fatalf("expected process to remain in stopping state after its trap started, got %+v", info)
	}

	// Calling TrayToggleProfile while in StateStopping must delegate to StopProfile
	// and wait for completion rather than returning immediately while still running.
	trayStopDone := make(chan error, 1)
	go func() {
		trayStopDone <- app.TrayToggleProfile(p.ID)
	}()
	select {
	case err := <-trayStopDone:
		t.Fatalf("TrayToggleProfile returned before the held process was released: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	if err := os.WriteFile(releaseFile, []byte("release"), 0o600); err != nil {
		t.Fatalf("release fake npc process: %v", err)
	}
	select {
	case err := <-trayStopDone:
		if err != nil {
			t.Fatalf("TrayToggleProfile while stopping failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("TrayToggleProfile did not finish after the fake process was released")
	}
	select {
	case res := <-firstStopDone:
		if !res.OK {
			t.Fatalf("first StopProfile failed: %+v", res)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("first StopProfile did not finish after the fake process was released")
	}
	after := app.manager.Get(p.ID)
	if after.State != model.StateStopped || after.PID != 0 {
		t.Fatalf("expected profile stopped after TrayToggleProfile returned, got %+v", after)
	}
}

func TestBeforeCloseConfirmOnQuitDoesNotHideDock(t *testing.T) {
	dir := t.TempDir()
	app := testProfileApp(t, dir)
	defer app.manager.Close()

	script := writeFakeNpcScript(t, dir, "#!/bin/sh\nsleep 20\n")
	app.binary = &model.BinaryInfo{Path: script, Version: "0.0.1"}
	app.manager.SetBinary(script, "0.0.1")
	app.tray = tray.New(app)

	settings := app.currentSettings()
	settings.MinimizeToTray = false
	settings.ConfirmOnQuit = true
	if _, err := app.store.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}

	p := saveFixtureProfile(t, app, "运行中节点", "edge1.example.test:8024")
	if res := app.StartProfile(p.ID); !res.OK {
		t.Fatalf("StartProfile failed: %+v", res)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if app.manager.RunningCount() > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if app.manager.RunningCount() == 0 {
		t.Fatal("expected running profile before testing beforeClose")
	}

	var events []string
	app.hideWindowFn = func(context.Context) { events = append(events, "hide") }
	app.setDockVisFn = func(bool) { events = append(events, "dock") }

	if !app.beforeClose(context.Background()) {
		t.Fatal("expected beforeClose to request confirmation while profiles are running")
	}
	if len(events) != 0 {
		t.Fatalf("expected confirm-on-quit path not to hide window or dock, got %v", events)
	}
}

func TestExplicitQuitStopsRunningProfilesAndBypassesBeforeClose(t *testing.T) {
	dir := t.TempDir()
	app := testProfileApp(t, dir)
	defer app.manager.Close()

	script := writeFakeNpcScript(t, dir, "#!/bin/sh\nsleep 20\n")
	app.binary = &model.BinaryInfo{Path: script, Version: "0.0.1"}
	app.manager.SetBinary(script, "0.0.1")
	app.tray = tray.New(app)

	p := saveFixtureProfile(t, app, "退出测试节点", "edge1.example.test:8024")
	if res := app.StartProfile(p.ID); !res.OK {
		t.Fatalf("StartProfile failed: %+v", res)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if app.manager.RunningCount() > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if app.manager.RunningCount() == 0 {
		t.Fatal("expected running profile before testing explicit quit")
	}

	var events []string
	app.hideWindowFn = func(context.Context) { events = append(events, "hide") }
	app.setDockVisFn = func(bool) { events = append(events, "dock") }
	app.quitAppFn = func(ctx context.Context) {
		events = append(events, "quit")
		if app.beforeClose(ctx) {
			t.Error("expected beforeClose to allow exit once quitting is set")
		}
	}
	app.wakeQuitFn = func() { events = append(events, "wake") }

	// Explicit quit (used by Dock Quit and Tray Quit) must stop all running
	// profiles, bypass minimize-to-tray/confirm-on-quit, and remain idempotent.
	app.quitFromTray()
	app.quitFromTray()

	if app.manager.RunningCount() != 0 {
		t.Fatalf("expected all profiles stopped on explicit quit, still running=%d", app.manager.RunningCount())
	}
	after := app.manager.Get(p.ID)
	if after.State != model.StateStopped || after.PID != 0 {
		t.Fatalf("expected stopped profile with PID 0, got %+v", after)
	}
	if len(events) != 2 || events[0] != "quit" || events[1] != "wake" {
		t.Fatalf("expected exactly [quit wake] without hide/dock calls, got %v", events)
	}
}
