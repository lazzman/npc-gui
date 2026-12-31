package tray

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestClickHandlerDispatchesSingleClickAfterDelay(t *testing.T) {
	called := make(chan string, 2)
	handler := newClickHandler(func() { called <- "single" }, func() { called <- "double" }, 20*time.Millisecond)
	defer handler.Stop()

	handler.Click()
	select {
	case got := <-called:
		if got != "single" {
			t.Fatalf("expected single-click callback, got %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("expected single-click callback after the click interval")
	}
}

func TestClickHandlerDispatchesDoubleClickWithoutSingleClick(t *testing.T) {
	called := make(chan string, 2)
	handler := newClickHandler(func() { called <- "single" }, func() { called <- "double" }, 50*time.Millisecond)
	defer handler.Stop()

	handler.Click()
	handler.Click()
	select {
	case got := <-called:
		if got != "double" {
			t.Fatalf("expected double-click callback, got %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("expected double-click callback")
	}
	select {
	case got := <-called:
		t.Fatalf("expected no single-click callback for a double click, got %q", got)
	case <-time.After(75 * time.Millisecond):
	}
}

func TestClickHandlerClicksJustBeforeDeadlineAreDouble(t *testing.T) {
	called := make(chan string, 2)
	delay := 40 * time.Millisecond
	handler := newClickHandler(func() { called <- "single" }, func() { called <- "double" }, delay)
	defer handler.Stop()

	started := time.Now()
	handler.clickAt(started)
	handler.clickAt(started.Add(delay - time.Nanosecond))
	select {
	case got := <-called:
		if got != "double" {
			t.Fatalf("expected double-click callback just before the deadline, got %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("expected double-click callback just before the deadline")
	}
}

func TestClickHandlerClicksAtOrAfterDeadlineAreSeparate(t *testing.T) {
	for _, offset := range []time.Duration{0, time.Nanosecond} {
		t.Run(offset.String(), func(t *testing.T) {
			called := make(chan string, 2)
			delay := 40 * time.Millisecond
			handler := newClickHandler(func() { called <- "single" }, func() { called <- "double" }, delay)
			defer handler.Stop()

			started := time.Now()
			handler.clickAt(started)
			handler.clickAt(started.Add(delay + offset))
			select {
			case got := <-called:
				if got != "single" {
					t.Fatalf("expected the first click to finish as single, got %q", got)
				}
			case <-time.After(time.Second):
				t.Fatal("expected the first single-click callback at the deadline")
			}
			select {
			case got := <-called:
				t.Fatalf("expected no double-click callback across the deadline, got %q", got)
			default:
			}
		})
	}
}

func TestClickHandlerRapidTripleClickFallsBackToSingle(t *testing.T) {
	called := make(chan string, 2)
	delay := 40 * time.Millisecond
	handler := newClickHandler(func() { called <- "single" }, func() { called <- "double" }, delay)
	defer handler.Stop()

	started := time.Now()
	handler.clickAt(started)
	handler.clickAt(started.Add(10 * time.Millisecond))
	handler.clickAt(started.Add(20 * time.Millisecond))
	select {
	case got := <-called:
		if got != "single" {
			t.Fatalf("expected a rapid triple click to resolve as a single action, got %q", got)
		}
	case <-time.After(time.Second):
		t.Fatal("expected rapid triple click to resolve as a single action")
	}
	select {
	case got := <-called:
		t.Fatalf("expected exactly one action for a rapid triple click, got %q", got)
	case <-time.After(75 * time.Millisecond):
	}
}

func TestClickHandlerStopCancelsPendingSingleClick(t *testing.T) {
	called := make(chan struct{}, 1)
	handler := newClickHandler(func() { called <- struct{}{} }, nil, 20*time.Millisecond)
	handler.Click()
	handler.Stop()

	select {
	case <-called:
		t.Fatal("expected Stop to cancel the pending single-click callback")
	case <-time.After(50 * time.Millisecond):
	}
}

type fakeMenuItem struct {
	mu       sync.Mutex
	title    string
	tooltip  string
	disabled bool
	checked  bool
	checkbox bool
	clicked  chan struct{}
	children []*fakeMenuItem

	titleCalls   int
	tooltipCalls int
	enableCalls  int
	disableCalls int
	checkCalls   int
	uncheckCalls int
}

func newFakeMenuItem(title, tooltip string, checkbox, checked bool) *fakeMenuItem {
	return &fakeMenuItem{
		title:    title,
		tooltip:  tooltip,
		checkbox: checkbox,
		checked:  checked,
		clicked:  make(chan struct{}, 4),
	}
}

func (f *fakeMenuItem) AddSubMenuItemCheckbox(title, tooltip string, checked bool) menuItem {
	child := newFakeMenuItem(title, tooltip, true, checked)
	f.mu.Lock()
	f.children = append(f.children, child)
	f.mu.Unlock()
	return child
}

func (f *fakeMenuItem) SetTitle(title string) {
	f.mu.Lock()
	f.title = title
	f.titleCalls++
	f.mu.Unlock()
}

func (f *fakeMenuItem) SetTooltip(tooltip string) {
	f.mu.Lock()
	f.tooltip = tooltip
	f.tooltipCalls++
	f.mu.Unlock()
}

func (f *fakeMenuItem) Enable() {
	f.mu.Lock()
	f.disabled = false
	f.enableCalls++
	f.mu.Unlock()
}

func (f *fakeMenuItem) Disable() {
	f.mu.Lock()
	f.disabled = true
	f.disableCalls++
	f.mu.Unlock()
}

func (f *fakeMenuItem) Check() {
	f.mu.Lock()
	f.checked = true
	f.checkCalls++
	f.mu.Unlock()
}

func (f *fakeMenuItem) Uncheck() {
	f.mu.Lock()
	f.checked = false
	f.uncheckCalls++
	f.mu.Unlock()
}

func (f *fakeMenuItem) Clicked() <-chan struct{} { return f.clicked }

func (f *fakeMenuItem) triggerClick() {
	f.clicked <- struct{}{}
}

func (f *fakeMenuItem) closeAll() {
	f.mu.Lock()
	children := append([]*fakeMenuItem(nil), f.children...)
	f.mu.Unlock()
	for _, child := range children {
		child.closeAll()
	}
	close(f.clicked)
}

type fakeEntry struct {
	separator bool
	item      *fakeMenuItem
}

type fakeBackend struct {
	mu         sync.Mutex
	tooltip    string
	resetCount int
	entries    []fakeEntry
}

func (b *fakeBackend) SetTooltip(tooltip string) {
	b.mu.Lock()
	b.tooltip = tooltip
	b.mu.Unlock()
}

func (b *fakeBackend) AddMenuItem(title, tooltip string) menuItem {
	item := newFakeMenuItem(title, tooltip, false, false)
	b.mu.Lock()
	b.entries = append(b.entries, fakeEntry{item: item})
	b.mu.Unlock()
	return item
}

func (b *fakeBackend) AddMenuItemCheckbox(title, tooltip string, checked bool) menuItem {
	item := newFakeMenuItem(title, tooltip, true, checked)
	b.mu.Lock()
	b.entries = append(b.entries, fakeEntry{item: item})
	b.mu.Unlock()
	return item
}

func (b *fakeBackend) AddSeparator() {
	b.mu.Lock()
	b.entries = append(b.entries, fakeEntry{separator: true})
	b.mu.Unlock()
}

func (b *fakeBackend) ResetMenu() {
	b.mu.Lock()
	old := b.entries
	b.entries = nil
	b.resetCount++
	b.mu.Unlock()
	for _, entry := range old {
		if entry.item != nil {
			entry.item.closeAll()
		}
	}
}

func (b *fakeBackend) items() []*fakeMenuItem {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]*fakeMenuItem, 0, len(b.entries))
	for _, e := range b.entries {
		if e.item != nil {
			out = append(out, e.item)
		}
	}
	return out
}

func (b *fakeBackend) findByTitle(title string) *fakeMenuItem {
	for _, item := range b.items() {
		item.mu.Lock()
		match := item.title == title
		item.mu.Unlock()
		if match {
			return item
		}
	}
	return nil
}

type fakeController struct {
	mu          sync.Mutex
	snapshot    Snapshot
	toggledCh   chan string
	autostartCh chan struct{}
	onToggle    func(id string) error
	onAutostart func() error
	startAllCnt int
	stopAllCnt  int
	showCnt     int
}

func newFakeController(s Snapshot) *fakeController {
	return &fakeController{
		snapshot:    s,
		toggledCh:   make(chan string, 16),
		autostartCh: make(chan struct{}, 16),
	}
}

func (c *fakeController) setSnapshot(s Snapshot) {
	c.mu.Lock()
	c.snapshot = s
	c.mu.Unlock()
}

func (c *fakeController) TraySnapshot() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.snapshot
}

func (c *fakeController) ShowWindow() {
	c.mu.Lock()
	c.showCnt++
	c.mu.Unlock()
}

func (c *fakeController) TrayStartAll() error {
	c.mu.Lock()
	c.startAllCnt++
	c.mu.Unlock()
	return nil
}

func (c *fakeController) TrayStopAll() error {
	c.mu.Lock()
	c.stopAllCnt++
	c.mu.Unlock()
	return nil
}

func (c *fakeController) TrayToggleProfile(id string) error {
	c.mu.Lock()
	hook := c.onToggle
	c.mu.Unlock()
	var err error
	if hook != nil {
		err = hook(id)
	}
	c.toggledCh <- id
	return err
}

func (c *fakeController) TrayToggleAutostart() error {
	c.mu.Lock()
	hook := c.onAutostart
	c.mu.Unlock()
	var err error
	if hook != nil {
		err = hook()
	}
	c.autostartCh <- struct{}{}
	return err
}
func (c *fakeController) TrayQuit() {}

func makeProfiles(n int) []ProfileItem {
	out := make([]ProfileItem, 0, n)
	for i := 1; i <= n; i++ {
		state := "stopped"
		active := false
		if i == 1 {
			state = "online"
			active = true
		}
		out = append(out, ProfileItem{
			ID:     fmt.Sprintf("p-%d", i),
			Name:   fmt.Sprintf("节点 %d", i),
			State:  state,
			Active: active,
		})
	}
	return out
}

func TestPanelEntryPreservesNativeMenu(t *testing.T) {
	backend := &fakeBackend{}
	controller := newFakeController(Snapshot{Profiles: makeProfiles(2)})
	tr := newWithBackend(controller, backend)
	opened := make(chan struct{}, 1)
	tr.openPanel = func() { opened <- struct{}{} }
	tr.initMenu()
	defer tr.Stop()
	panel := backend.findByTitle("连接面板")
	if panel == nil || backend.findByTitle("显示主窗口") == nil || backend.findByTitle("退出 NPC 客户端") == nil {
		t.Fatal("missing panel or fallback menu actions")
	}
	panel.triggerClick()
	select {
	case <-opened:
	case <-time.After(time.Second):
		t.Fatal("panel entry did not open the panel")
	}
}

func TestTrayEmptyProfiles(t *testing.T) {
	ctrl := newFakeController(Snapshot{Version: "1.2.3"})
	backend := &fakeBackend{}
	tr := newWithBackend(ctrl, backend)
	tr.initMenu()
	defer tr.Stop()

	if backend.resetCount != 0 {
		t.Fatalf("expected 0 resets on initial build, got %d", backend.resetCount)
	}
	start := backend.findByTitle("启动全部连接")
	stop := backend.findByTitle("停止全部连接")
	if start == nil || !start.disabled {
		t.Fatal("expected start-all to be disabled when no profiles exist")
	}
	if stop == nil || !stop.disabled {
		t.Fatal("expected stop-all to be disabled when no profiles exist")
	}
	if got := len(backend.items()); got != 7 {
		t.Fatalf("expected 7 fixed items without profile section, got %d", got)
	}
}

func TestTrayInlineProfilesAndInPlaceUpdate(t *testing.T) {
	ctrl := newFakeController(Snapshot{
		Version: "1.2.3",
		Online:  1,
		Running: 2,
		Total:   3,
		Profiles: []ProfileItem{
			{ID: "a", Name: "生产内网", State: "online", Active: true},
			{ID: "b", Name: "测试环境", State: "reconnecting", Active: true},
			{ID: "c", Name: "本地调试", State: "stopped", Active: false},
		},
	})
	backend := &fakeBackend{}
	tr := newWithBackend(ctrl, backend)
	tr.initMenu()
	defer tr.Stop()

	prod := backend.findByTitle("生产内网 · 在线")
	staging := backend.findByTitle("测试环境 · 重连中")
	local := backend.findByTitle("本地调试 · 已停止")
	if prod == nil || !prod.checkbox || !prod.checked || prod.disabled {
		t.Fatalf("unexpected prod item: %+v", prod)
	}
	if staging == nil || !staging.checked || staging.disabled {
		t.Fatalf("unexpected staging item: %+v", staging)
	}
	if local == nil || local.checked || local.disabled {
		t.Fatalf("unexpected local item: %+v", local)
	}
	if prod.tooltip != "点击停止 生产内网" || local.tooltip != "点击启动 本地调试" {
		t.Fatalf("unexpected tooltips: prod=%q local=%q", prod.tooltip, local.tooltip)
	}

	// Clicking a profile triggers TrayToggleProfile with its exact ID.
	local.triggerClick()
	select {
	case id := <-ctrl.toggledCh:
		if id != "c" {
			t.Fatalf("expected toggled profile c, got %q", id)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for profile toggle")
	}

	// State transitions update in-place without ResetMenu and skip unchanged items.
	prodTitleCallsBefore := prod.titleCalls
	ctrl.setSnapshot(Snapshot{
		Version: "1.2.3",
		Online:  1,
		Running: 2,
		Total:   3,
		Profiles: []ProfileItem{
			{ID: "a", Name: "生产内网", State: "online", Active: true},
			{ID: "b", Name: "测试环境", State: "stopping", Active: true},
			{ID: "c", Name: "本地调试", State: "error", Active: false},
		},
	})
	tr.Update()

	if backend.resetCount != 0 {
		t.Fatalf("expected in-place update without reset, got %d resets", backend.resetCount)
	}
	if prod.titleCalls != prodTitleCallsBefore {
		t.Fatalf("unchanged item should not trigger redundant SetTitle calls")
	}
	if staging.title != "测试环境 · 停止中" || !staging.disabled {
		t.Fatalf("expected stopping profile to be disabled with 停止中 label, got %q disabled=%v", staging.title, staging.disabled)
	}
	if local.title != "本地调试 · 异常" || local.checked || local.disabled {
		t.Fatalf("expected error profile to be unchecked and enabled, got %q checked=%v disabled=%v", local.title, local.checked, local.disabled)
	}
}

func TestTrayAdaptiveSubmenuThresholdAndRebuild(t *testing.T) {
	// Exactly InlineProfileLimit (8) stays inline.
	ctrl := newFakeController(Snapshot{
		Version:  "1.0.0",
		Online:   1,
		Running:  1,
		Total:    InlineProfileLimit,
		Profiles: makeProfiles(InlineProfileLimit),
	})
	backend := &fakeBackend{}
	tr := newWithBackend(ctrl, backend)
	tr.initMenu()
	defer tr.Stop()

	if backend.findByTitle("节点 8 · 已停止") == nil {
		t.Fatal("expected 8 profiles to render inline")
	}

	// Adding a 9th profile switches into submenu mode via ResetMenu.
	ctrl.setSnapshot(Snapshot{
		Version:  "1.0.0",
		Online:   1,
		Running:  1,
		Total:    InlineProfileLimit + 1,
		Profiles: makeProfiles(InlineProfileLimit + 1),
	})
	tr.Update()

	if backend.resetCount != 1 {
		t.Fatalf("expected 1 reset when crossing inline limit, got %d", backend.resetCount)
	}
	parent := backend.findByTitle(fmt.Sprintf("连接档案 · 在线 1/%d", InlineProfileLimit+1))
	if parent == nil {
		t.Fatal("expected folded submenu parent item")
	}
	if len(parent.children) != InlineProfileLimit+1 {
		t.Fatalf("expected %d submenu children, got %d", InlineProfileLimit+1, len(parent.children))
	}

	// Clicking a submenu item toggles the corresponding profile.
	parent.children[8].triggerClick()
	select {
	case id := <-ctrl.toggledCh:
		if id != "p-9" {
			t.Fatalf("expected toggled profile p-9, got %q", id)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for submenu profile toggle")
	}

	// Updating online count updates submenu title in-place without ResetMenu.
	updated := makeProfiles(InlineProfileLimit + 1)
	updated[8].State = "online"
	updated[8].Active = true
	ctrl.setSnapshot(Snapshot{
		Version:  "1.0.0",
		Online:   2,
		Running:  2,
		Total:    InlineProfileLimit + 1,
		Profiles: updated,
	})
	tr.Update()

	if backend.resetCount != 1 {
		t.Fatalf("expected submenu state change not to reset menu, got %d", backend.resetCount)
	}
	if parent.title != fmt.Sprintf("连接档案 · 在线 2/%d", InlineProfileLimit+1) {
		t.Fatalf("unexpected submenu title: %q", parent.title)
	}
	if parent.children[8].title != "节点 9 · 在线" || !parent.children[8].checked {
		t.Fatalf("expected child 9 to update in-place, got %q checked=%v", parent.children[8].title, parent.children[8].checked)
	}

	// Dropping back to <= 8 unfolds back to inline mode.
	ctrl.setSnapshot(Snapshot{
		Version:  "1.0.0",
		Online:   1,
		Running:  1,
		Total:    2,
		Profiles: makeProfiles(2),
	})
	tr.Update()

	if backend.resetCount != 2 {
		t.Fatalf("expected reset when returning to inline mode, got %d", backend.resetCount)
	}
	if backend.findByTitle("节点 2 · 已停止") == nil {
		t.Fatal("expected profiles to unfold back into top-level menu")
	}
}

func TestTrayBulkActionsAndNameTruncation(t *testing.T) {
	longName := "这是一个非常非常非常非常非常非常非常长的连接档案名称用于测试截断"
	ctrl := newFakeController(Snapshot{
		Version: "1.0.0",
		Online:  1,
		Running: 1,
		Total:   1,
		Profiles: []ProfileItem{
			{ID: "only", Name: longName, State: "online", Active: true},
		},
	})
	backend := &fakeBackend{}
	tr := newWithBackend(ctrl, backend)
	tr.initMenu()
	defer tr.Stop()

	start := backend.findByTitle("启动全部连接")
	stop := backend.findByTitle("停止全部连接")
	if !start.disabled {
		t.Fatal("expected start-all to be disabled when all profiles are active")
	}
	if stop.disabled {
		t.Fatal("expected stop-all to be enabled when a profile is active")
	}

	expectedTitle := truncateRunes(longName, maxProfileNameRunes) + " · 在线"
	if backend.findByTitle(expectedTitle) == nil {
		t.Fatalf("expected truncated profile title %q", expectedTitle)
	}

	// Flip the single profile to stopped -> start-all enabled, stop-all disabled.
	ctrl.setSnapshot(Snapshot{
		Version: "1.0.0",
		Online:  0,
		Running: 0,
		Total:   1,
		Profiles: []ProfileItem{
			{ID: "only", Name: longName, State: "stopped", Active: false},
		},
	})
	tr.Update()

	if start.disabled {
		t.Fatal("expected start-all to be enabled when profile is stopped")
	}
	if !stop.disabled {
		t.Fatal("expected stop-all to be disabled when no profile is active")
	}
}

func TestTrayErrorSurfacingAndDuplicateNameDisambiguation(t *testing.T) {
	profiles := makeProfiles(InlineProfileLimit + 1)
	profiles[0] = ProfileItem{ID: "p-1", Name: "生产\n内网", Host: "hk.example.test", State: "online", Active: true}
	profiles[1] = ProfileItem{ID: "p-2", Name: "生产  内网", Host: "us.example.test", State: "error", Active: false}

	ctrl := newFakeController(Snapshot{
		Version:  "1.2.3",
		Online:   1,
		Running:  1,
		Total:    len(profiles),
		Profiles: profiles,
	})
	backend := &fakeBackend{}
	tr := newWithBackend(ctrl, backend)
	tr.initMenu()
	defer tr.Stop()

	if backend.findByTitle("在线 1 · 运行 1 · 异常 1 · 档案 9") == nil {
		t.Fatalf("expected status row to surface error count, got items: %+v", backend.items())
	}
	if backend.tooltip != "NPC 客户端 · 在线 1 · 异常 1" {
		t.Fatalf("expected tooltip to surface error count, got %q", backend.tooltip)
	}
	parent := backend.findByTitle("连接档案 · 在线 1/9 · 异常 1")
	if parent == nil {
		t.Fatal("expected folded submenu title to surface error count")
	}
	if parent.children[0].title != "生产 内网 (hk.example.test) · 在线" {
		t.Fatalf("expected normalized disambiguated title for p-1, got %q", parent.children[0].title)
	}
	if parent.children[1].title != "生产 内网 (us.example.test) · 异常" {
		t.Fatalf("expected normalized disambiguated title for p-2, got %q", parent.children[1].title)
	}
	if parent.children[0].tooltip != "点击停止 生产 内网 (hk.example.test)" {
		t.Fatalf("unexpected tooltip: %q", parent.children[0].tooltip)
	}

	// Clearing the error returns status, tooltip, and submenu title to quiet state.
	profiles[1].State = "stopped"
	ctrl.setSnapshot(Snapshot{
		Version:  "1.2.3",
		Online:   1,
		Running:  1,
		Total:    len(profiles),
		Profiles: profiles,
	})
	tr.Update()

	if backend.findByTitle("在线 1 · 运行 1 · 档案 9") == nil {
		t.Fatal("expected status row to drop error count once cleared")
	}
	if backend.tooltip != "NPC 客户端 · 在线 1 · 运行 1" {
		t.Fatalf("expected quiet tooltip once errors clear, got %q", backend.tooltip)
	}
	if parent.title != "连接档案 · 在线 1/9" {
		t.Fatalf("expected quiet submenu title once errors clear, got %q", parent.title)
	}
}

func TestTrayProfileToggleDeduplicatesInFlightClicks(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	ctrl := newFakeController(Snapshot{
		Version: "1.0.0",
		Total:   1,
		Profiles: []ProfileItem{
			{ID: "p-1", Name: "节点 1", State: "stopped", Active: false},
		},
	})
	ctrl.onToggle = func(id string) error {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		return nil
	}
	backend := &fakeBackend{}
	tr := newWithBackend(ctrl, backend)
	tr.initMenu()
	defer tr.Stop()

	item := backend.findByTitle("节点 1 · 已停止")
	if item == nil {
		t.Fatal("missing profile item")
	}
	item.triggerClick()
	<-started
	// Second click while the first toggle is still in flight should be ignored
	// while still resyncing the checkbox widget state.
	item.triggerClick()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		item.mu.Lock()
		calls := item.uncheckCalls
		item.mu.Unlock()
		if calls > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	item.mu.Lock()
	droppedResyncCalls := item.uncheckCalls
	item.mu.Unlock()
	if droppedResyncCalls == 0 {
		t.Fatal("expected dropped duplicate click to force checkbox resync")
	}
	close(release)

	select {
	case id := <-ctrl.toggledCh:
		if id != "p-1" {
			t.Fatalf("unexpected id %q", id)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for first toggle")
	}
	select {
	case extra := <-ctrl.toggledCh:
		t.Fatalf("expected duplicate in-flight click to be ignored, got extra toggle %q", extra)
	case <-time.After(80 * time.Millisecond):
	}
}

func TestTrayCheckboxResyncsAfterFailedToggleWithoutNoisyBackgroundWrites(t *testing.T) {
	ctrl := newFakeController(Snapshot{
		Version:       "1.0.0",
		Total:         1,
		LaunchAtLogin: false,
		Profiles: []ProfileItem{
			{ID: "p-1", Name: "节点 1", State: "stopped", Active: false},
		},
	})
	ctrl.onToggle = func(id string) error {
		return errors.New("start failed")
	}
	ctrl.onAutostart = func() error {
		return errors.New("autostart failed")
	}
	backend := &fakeBackend{}
	tr := newWithBackend(ctrl, backend)
	tr.initMenu()
	defer tr.Stop()

	profileItem := backend.findByTitle("节点 1 · 已停止")
	autostartItem := backend.findByTitle("开机自启")
	if profileItem == nil || autostartItem == nil {
		t.Fatal("expected profile and autostart menu items")
	}

	// Background updates without a click should not rewrite unchanged checkbox states.
	tr.Update()
	profileItem.mu.Lock()
	bgProfileWrites := profileItem.checkCalls + profileItem.uncheckCalls
	profileItem.mu.Unlock()
	autostartItem.mu.Lock()
	bgAutostartWrites := autostartItem.checkCalls + autostartItem.uncheckCalls
	autostartItem.mu.Unlock()
	if bgProfileWrites != 0 || bgAutostartWrites != 0 {
		t.Fatalf("expected zero redundant checkbox writes on background Update, got profile=%d autostart=%d", bgProfileWrites, bgAutostartWrites)
	}

	// Failed profile toggle must still force Uncheck() so a host-toggled widget is restored.
	profileItem.triggerClick()
	select {
	case <-ctrl.toggledCh:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for failed profile toggle")
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		profileItem.mu.Lock()
		writes := profileItem.uncheckCalls
		profileItem.mu.Unlock()
		if writes > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	profileItem.mu.Lock()
	profileUnchecks := profileItem.uncheckCalls
	profileItem.mu.Unlock()
	if profileUnchecks == 0 {
		t.Fatal("expected failed profile click to force Uncheck() resync")
	}

	// Failed autostart toggle must also force Uncheck() resync.
	autostartItem.triggerClick()
	select {
	case <-ctrl.autostartCh:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for failed autostart toggle")
	}
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		autostartItem.mu.Lock()
		writes := autostartItem.uncheckCalls
		autostartItem.mu.Unlock()
		if writes > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	autostartItem.mu.Lock()
	autostartUnchecks := autostartItem.uncheckCalls
	autostartItem.mu.Unlock()
	if autostartUnchecks == 0 {
		t.Fatal("expected failed autostart click to force Uncheck() resync")
	}
}
