package main

import (
	"log/slog"
	"os"
	"strings"
	"testing"

	"npc-gui/internal/model"
	"npc-gui/internal/npcrun"
	"npc-gui/internal/store"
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
