package main

import (
	"os"
	"strings"
	"testing"

	"npc-gui/internal/model"
	"npc-gui/internal/store"
)

func testProfileApp(t *testing.T, dir string) *App {
	t.Helper()
	storage, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &App{dataDir: dir, store: storage}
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
