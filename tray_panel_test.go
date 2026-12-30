package main

import (
	"encoding/json"
	"strings"
	"testing"

	"npc-gui/internal/model"
)

func TestPanelSnapshotOmitsProfileSecrets(t *testing.T) {
	app := testProfileApp(t, t.TempDir())
	defer app.manager.Close()
	profile := model.NewProfile()
	profile.Name = "示例连接"
	profile.Server = "edge.example.test:8024"
	profile.ConnType = "https"
	profile.VKey = "fixture-key"
	profile.AdmitKey = "fixture-admission"
	profile.ProxyURL = "socks5://demo:fixture-proxy@proxy.example.test:1080"
	if result := app.SaveProfile(profile); !result.Result.OK {
		t.Fatal(result.Result.Message)
	}
	snapshot := app.TraySnapshot()
	if len(snapshot.Profiles) != 1 || snapshot.Profiles[0].Protocol != "https" || snapshot.Profiles[0].Host != "edge.example.test" {
		t.Fatal("tray snapshot missing connection details")
	}
	payload, err := json.Marshal(panelState{Snapshot: snapshot})
	if err != nil || strings.Contains(string(payload), "fixture-") {
		t.Fatal("tray must not receive profile keys or proxy credentials")
	}
	if err := app.handlePanelCommand(panelCommand{Action: "start", ID: snapshot.Profiles[0].ID}); err == nil || !strings.Contains(err.Error(), "尚未配置 npc") {
		t.Fatalf("panel should receive the missing binary error, got %v", err)
	}
	if err := app.handlePanelCommand(panelCommand{Action: "stop", ID: snapshot.Profiles[0].ID}); err != nil {
		t.Fatal("stopping an already stopped connection should not start it", err)
	}
	for _, command := range []panelCommand{{Action: "start", ID: "missing"}, {Action: "unknown"}} {
		if app.handlePanelCommand(command) == nil {
			t.Fatal("unknown action or stale ID accepted")
		}
	}
}
