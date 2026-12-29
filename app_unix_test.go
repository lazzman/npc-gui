//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"npc-gui/internal/model"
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
	dir := t.TempDir()
	app := testProfileApp(t, dir)
	defer app.manager.Close()

	// Delay exit slightly after SIGTERM so we can observe StateStopping while still alive.
	script := writeFakeNpcScript(t, dir, "#!/bin/sh\ntrap 'sleep 0.25; exit 0' TERM\nwhile true; do sleep 0.05; done\n")
	app.binary = &model.BinaryInfo{Path: script, Version: "0.0.1"}
	app.manager.SetBinary(script, "0.0.1")

	p := saveFixtureProfile(t, app, "慢停止节点", "edge1.example.test:8024")
	if res := app.StartProfile(p.ID); !res.OK {
		t.Fatalf("StartProfile failed: %+v", res)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if app.manager.Get(p.ID).PID > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	firstStopDone := make(chan model.OperationResult, 1)
	go func() {
		firstStopDone <- app.StopProfile(p.ID)
	}()

	deadline = time.Now().Add(2 * time.Second)
	observedStopping := false
	for time.Now().Before(deadline) {
		if app.manager.Get(p.ID).State == model.StateStopping {
			observedStopping = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !observedStopping {
		t.Fatal("did not observe StateStopping before process exited")
	}

	// Calling TrayToggleProfile while in StateStopping must delegate to StopProfile
	// and wait for completion rather than returning immediately while still running.
	if err := app.TrayToggleProfile(p.ID); err != nil {
		t.Fatalf("TrayToggleProfile while stopping failed: %v", err)
	}
	after := app.manager.Get(p.ID)
	if after.State != model.StateStopped || after.PID != 0 {
		t.Fatalf("expected profile stopped after TrayToggleProfile returned, got %+v", after)
	}
	if res := <-firstStopDone; !res.OK {
		t.Fatalf("first StopProfile failed: %+v", res)
	}
}
