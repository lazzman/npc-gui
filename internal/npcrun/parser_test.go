package npcrun

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"npc-gui/internal/model"
)

func TestParseLine(t *testing.T) {
	now := time.Date(2026, 10, 31, 12, 0, 0, 0, time.Local)
	entry := ParseLine("p1", "2026-10-31T11:59:58+08:00 INF Successful connection with server a:1", "stdout", now)
	if entry.Level != "info" {
		t.Fatalf("level = %q", entry.Level)
	}
	if entry.Text != "Successful connection with server a:1" {
		t.Fatalf("text = %q", entry.Text)
	}
	if entry.Time != time.Date(2026, 10, 31, 3, 59, 58, 0, time.UTC).UnixMilli() && entry.Time == 0 {
		t.Fatalf("missing timestamp")
	}
	if entry.ProfileID != "p1" || entry.Stream != "stdout" {
		t.Fatalf("metadata = %+v", entry)
	}
}

func TestParseLineFallback(t *testing.T) {
	entry := ParseLine("p1", "\x1b[31mplain message\x1b[0m", "stderr", time.Now())
	if entry.Level != "info" || entry.Text != "plain message" {
		t.Fatalf("entry = %+v", entry)
	}
}

func TestStateMachineTransitions(t *testing.T) {
	sm := NewStateMachine()
	info := sm.Start(100, "hash", "0.34.10")
	if info.State != model.StateRunning || info.PID != 100 {
		t.Fatalf("start info = %+v", info)
	}
	changed, info := sm.ObserveLine("info", "Successful connection with server a:1", 1)
	if !changed || info.State != model.StateOnline || info.OnlineSince != 1 {
		t.Fatalf("online info = %+v changed=%v", info, changed)
	}
	changed, info = sm.ObserveLine("error", "The connection server failed, reconnecting", 2)
	if !changed || info.State != model.StateReconnecting {
		t.Fatalf("reconnecting info = %+v changed=%v", info, changed)
	}
	changed, info = sm.ObserveLine("info", "Successful connection with server a:1", 3)
	if !changed || info.State != model.StateOnline || info.Reconnects != 1 {
		t.Fatalf("re-online info = %+v changed=%v", info, changed)
	}
	info = sm.Exit(false, 1, "boom")
	if info.State != model.StateError || info.PID != 0 || info.LastError != "boom" {
		t.Fatalf("exit info = %+v", info)
	}
}

func TestStateMachineLogfmtConnectedEvent(test *testing.T) {
	for _, scenario := range []struct {
		name      string
		line      string
		wantState string
	}{
		{
			name:      "npc 0.35.8",
			line:      `time=2026-12-31T01:07:19.936Z level=INFO event=connected module=client server="tls://tunnel.example.test:8024|wss://tunnel.example.test:8024/ws?subprotocol=binary" carrier=tls`,
			wantState: model.StateOnline,
		},
		{"quoted event after quoted value", `level=INFO msg="selected \"TLS\" carrier" event="connected"`, model.StateOnline},
		{"disconnected event", `level=INFO event=disconnected module=client`, model.StateRunning},
		{"longer event", `level=INFO event=connected_retry module=client`, model.StateRunning},
		{"different key", `level=INFO previous_event=connected module=client`, model.StateRunning},
		{"event inside message", `level=INFO msg="saw event=connected in output"`, model.StateRunning},
	} {
		test.Run(scenario.name, func(subtest *testing.T) {
			sm := NewStateMachine()
			sm.Start(100, "hash", "0.35.8")
			entry := ParseLine("p1", scenario.line, "stdout", time.UnixMilli(123))
			changed, _ := sm.ObserveLine(entry.Level, entry.Text, entry.Time)
			info := sm.Snapshot(entry.ProfileID)
			wantOnline := scenario.wantState == model.StateOnline
			if info.State != scenario.wantState || changed != wantOnline {
				subtest.Fatalf("state = %q, changed = %v; want state %q, changed = %v", info.State, changed, scenario.wantState, wantOnline)
			}
			if wantOnline && info.OnlineSince != entry.Time {
				subtest.Fatalf("online since = %d, want %d", info.OnlineSince, entry.Time)
			}
		})
	}
}

func TestStateMachineClassifiesRawTextAndStoresRedactedError(t *testing.T) {
	sm := NewStateMachine()
	sm.Start(100, "hash", "0.34.10")
	changed, info := sm.ObserveLineRedacted("info", "Successful connection with server", "Successful ******** with server", 1)
	if !changed || info.State != model.StateOnline {
		t.Fatalf("redacted status line did not mark the connection online: %+v", info)
	}
	changed, info = sm.ObserveLineRedacted("error", "The connection server failed", "The ******** server failed", 2)
	if !changed || info.State != model.StateReconnecting || info.LastError != "The ******** server failed" {
		t.Fatalf("state transition or stored error was not safely redacted: %+v", info)
	}
}

func TestStateMachineFatal(t *testing.T) {
	sm := NewStateMachine()
	sm.Start(1, "", "")
	changed, info := sm.ObserveLine("error", "Config file loading error: missing [common]", 1)
	if !changed || info.State != model.StateError {
		t.Fatalf("fatal info = %+v", info)
	}
}

func TestHandleLineProtectsLogsAndState(t *testing.T) {
	dir := t.TempDir()
	file, err := newRotatingLog(dir, "capture.log", 4096, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(file.Close)
	profile := model.Profile{ID: "test", VKey: "connection", AdmitKey: " connection+Demo=1 "}
	var states []model.RuntimeInfo
	var published []model.LogEntry
	manager := NewManager(dir, 10, func(event string, payload any) {
		switch event {
		case "runtime:logs":
			published = append(published, payload.(model.LogPage).Entries...)
		case "runtime:state":
			states = append(states, payload.(model.RuntimeInfo))
		}
	}, nil)
	run := &instance{
		m: manager, profile: profile, state: NewStateMachine(), redactor: connectionRedactor(profile),
		ring: NewRing(10), logFile: file, logCh: make(chan model.LogEntry, 2), brokerDone: make(chan struct{}),
	}
	run.state.Start(123, "", "")
	run.handleLine("INF Successful connection with server", "stdout")
	run.handleLine("ERR The connection server failed connection+Demo=1 connection%2BDemo%3D1 connection%2bDemo%3d1", "stderr")
	close(run.logCh)
	run.broker()
	file.Close()
	const maskedFailure = "The ******** server failed ******** ******** ********"
	if len(states) != 2 || states[0].State != model.StateOnline || states[1].State != model.StateReconnecting || states[1].LastError != maskedFailure {
		t.Fatal("expected an online event then a reconnect event with a masked error")
	}
	for _, entries := range [][]model.LogEntry{published, run.ring.After(profile.ID, 0, 10).Entries} {
		if len(entries) != 2 || entries[0].Text != "Successful ******** with server" || entries[1].Text != maskedFailure || entries[1].Level != "error" {
			t.Fatal("log buffer and emitted batch must contain only masked text and retain levels")
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "capture.log"))
	if err != nil || !strings.Contains(string(data), maskedFailure) || strings.Contains(string(data), profile.VKey) {
		t.Fatal("disk log did not contain the masked output")
	}
}

func TestRing(t *testing.T) {
	r := NewRing(3)
	for i := 0; i < 5; i++ {
		r.Add(model.LogEntry{Text: "line", Time: int64(i)})
	}
	page := r.After("p", 0, 10)
	if len(page.Entries) != 3 || !page.Truncated {
		t.Fatalf("page = %+v", page)
	}
	page = r.After("p", 3, 10)
	if len(page.Entries) != 2 || page.Entries[0].Seq != 4 {
		t.Fatalf("page after 3 = %+v", page)
	}
	r.Reset()
	if len(r.After("p", 0, 10).Entries) != 0 {
		t.Fatalf("reset failed")
	}
}
