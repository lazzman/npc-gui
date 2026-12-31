// Package tray integrates a system tray icon with the Wails event loop.
package tray

import (
	_ "embed"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/systray"
)

// InlineProfileLimit is the maximum number of profiles shown directly in the
// top-level tray menu before folding them into a submenu.
const InlineProfileLimit = 8

const (
	maxProfileNameRunes = 28
	maxHostHintRunes    = 24
	doubleClickInterval = 500 * time.Millisecond
)

//go:embed assets/trayTemplate.png
var trayTemplate []byte

//go:embed assets/trayIcon.png
var trayIcon []byte

//go:embed assets/trayIcon.ico
var trayICO []byte

// ProfileItem describes one connection profile rendered in the tray menu.
type ProfileItem struct {
	ID       string
	Name     string
	Host     string
	Protocol string
	State    string
	Active   bool
}

// Snapshot is the state rendered by the tray menu.
type Snapshot struct {
	Version       string
	Online        int
	Running       int
	Total         int
	LaunchAtLogin bool
	Theme         string
	Profiles      []ProfileItem
}

// Controller is implemented by the main application.
type Controller interface {
	TraySnapshot() Snapshot
	ShowWindow()
	TrayStartAll() error
	TrayStopAll() error
	TrayToggleProfile(id string) error
	TrayToggleAutostart() error
	TrayQuit()
}

type menuItem interface {
	AddSubMenuItemCheckbox(title, tooltip string, checked bool) menuItem
	SetTitle(title string)
	SetTooltip(tooltip string)
	Enable()
	Disable()
	Check()
	Uncheck()
	Clicked() <-chan struct{}
}

type menuBackend interface {
	SetTooltip(tooltip string)
	AddMenuItem(title, tooltip string) menuItem
	AddMenuItemCheckbox(title, tooltip string, checked bool) menuItem
	AddSeparator()
	ResetMenu()
}

type systrayItem struct {
	raw *systray.MenuItem
}

func (s systrayItem) AddSubMenuItemCheckbox(title, tooltip string, checked bool) menuItem {
	return systrayItem{raw: s.raw.AddSubMenuItemCheckbox(title, tooltip, checked)}
}

func (s systrayItem) SetTitle(title string)     { s.raw.SetTitle(title) }
func (s systrayItem) SetTooltip(tooltip string) { s.raw.SetTooltip(tooltip) }
func (s systrayItem) Enable()                   { s.raw.Enable() }
func (s systrayItem) Disable()                  { s.raw.Disable() }
func (s systrayItem) Check()                    { s.raw.Check() }
func (s systrayItem) Uncheck()                  { s.raw.Uncheck() }
func (s systrayItem) Clicked() <-chan struct{}  { return s.raw.ClickedCh }

type systrayBackend struct{}

func (systrayBackend) SetTooltip(tooltip string) { systray.SetTooltip(tooltip) }
func (systrayBackend) AddMenuItem(title, tooltip string) menuItem {
	return systrayItem{raw: systray.AddMenuItem(title, tooltip)}
}
func (systrayBackend) AddMenuItemCheckbox(title, tooltip string, checked bool) menuItem {
	return systrayItem{raw: systray.AddMenuItemCheckbox(title, tooltip, checked)}
}
func (systrayBackend) AddSeparator() { systray.AddSeparator() }
func (systrayBackend) ResetMenu()    { systray.ResetMenu() }

type profileLayoutMode int

const (
	layoutEmpty profileLayoutMode = iota
	layoutInline
	layoutSubmenu
)

type cachedItem struct {
	item         menuItem
	title        string
	tooltip      string
	disabled     bool
	checked      bool
	checkedDirty atomic.Bool
}

func (c *cachedItem) invalidateChecked() {
	c.checkedDirty.Store(true)
}

func (c *cachedItem) setTitle(title string) {
	if c.title == title {
		return
	}
	c.title = title
	c.item.SetTitle(title)
}

func (c *cachedItem) setTooltip(tooltip string) {
	if c.tooltip == tooltip {
		return
	}
	c.tooltip = tooltip
	c.item.SetTooltip(tooltip)
}

func (c *cachedItem) setDisabled(disabled bool) {
	if c.disabled == disabled {
		return
	}
	c.disabled = disabled
	if disabled {
		c.item.Disable()
	} else {
		c.item.Enable()
	}
}

func (c *cachedItem) setChecked(checked bool) {
	dirty := c.checkedDirty.Swap(false)
	if !dirty && c.checked == checked {
		return
	}
	c.checked = checked
	if checked {
		c.item.Check()
	} else {
		c.item.Uncheck()
	}
}

// Tray owns the menu icon and menu items.
type Tray struct {
	ctrl      Controller
	openPanel func()
	backend   menuBackend
	clicks    *clickHandler

	mu           sync.Mutex
	ready        bool
	built        bool
	tooltip      string
	layoutMode   profileLayoutMode
	profileIDs   []string
	header       *cachedItem
	status       *cachedItem
	start        *cachedItem
	stop         *cachedItem
	profilesMenu *cachedItem
	profileItems []*cachedItem
	autostart    *cachedItem
	genDone      chan struct{}

	actionMu      sync.Mutex
	toggling      map[string]bool
	bulkBusy      bool
	autostartBusy bool
}

// New creates a tray controller backed by fyne.io/systray.
func New(ctrl Controller) *Tray {
	return newWithBackend(ctrl, systrayBackend{})
}

func newWithBackend(ctrl Controller, backend menuBackend) *Tray {
	return &Tray{
		ctrl:     ctrl,
		backend:  backend,
		toggling: map[string]bool{},
	}
}

// Start attaches the icon to the current Cocoa/Windows event loop.
func (t *Tray) Start(openPanel func()) {
	t.openPanel = openPanel
	t.clicks = newClickHandler(openPanel, t.ctrl.ShowWindow, doubleClickInterval)
	systray.SetOnTapped(t.clicks.Click)
	startTray(t.onReady, func() {})
}

// Stop releases the tray menu. The process must already be exiting.
func (t *Tray) Stop() {
	t.mu.Lock()
	t.ready = false
	t.stopWatchersLocked()
	t.mu.Unlock()
	if t.clicks != nil {
		t.clicks.Stop()
	}
	stopTrayIcon()
}

type clickHandler struct {
	mu         sync.Mutex
	timer      *time.Timer
	generation uint64
	clickCount int
	deadline   time.Time
	single     func()
	double     func()
	delay      time.Duration
}

func newClickHandler(single, double func(), delay time.Duration) *clickHandler {
	return &clickHandler{single: single, double: double, delay: delay}
}

func (h *clickHandler) Click() {
	h.clickAt(time.Now())
}

func (h *clickHandler) clickAt(now time.Time) {
	h.mu.Lock()
	if h.timer == nil {
		h.startLocked(now)
		h.mu.Unlock()
		return
	}
	if now.Before(h.deadline) {
		h.clickCount++
		h.mu.Unlock()
		return
	}
	callback := h.callbackLocked()
	h.cancelPendingLocked()
	h.startLocked(now)
	h.mu.Unlock()
	if callback != nil {
		callback()
	}
}

func (h *clickHandler) startLocked(now time.Time) {
	h.generation++
	generation := h.generation
	h.clickCount = 1
	h.deadline = now.Add(h.delay)
	h.timer = time.AfterFunc(h.delay, func() {
		h.finish(generation)
	})
}

func (h *clickHandler) finish(generation uint64) {
	h.mu.Lock()
	if h.generation != generation || h.timer == nil {
		h.mu.Unlock()
		return
	}
	callback := h.callbackLocked()
	h.cancelPendingLocked()
	h.mu.Unlock()
	if callback != nil {
		callback()
	}
}

func (h *clickHandler) callbackLocked() func() {
	if h.clickCount == 2 {
		return h.double
	}
	return h.single
}

func (h *clickHandler) cancelPendingLocked() {
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
	h.generation++
	h.clickCount = 0
	h.deadline = time.Time{}
}

func (h *clickHandler) Stop() {
	h.mu.Lock()
	h.cancelPendingLocked()
	h.mu.Unlock()
}

func (t *Tray) onReady() {
	switch runtime.GOOS {
	case "darwin":
		systray.SetTemplateIcon(trayTemplate, trayIcon)
	case "windows":
		systray.SetIcon(trayICO)
	default:
		systray.SetIcon(trayIcon)
	}
	systray.SetTooltip("NPC 客户端")

	t.initMenu()
}

func (t *Tray) initMenu() {
	t.mu.Lock()
	t.ready = true
	t.mu.Unlock()
	t.Update()
}

// Update refreshes menu labels, profile items, and check states from the controller.
func (t *Tray) Update() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.ready {
		return
	}
	snapshot := t.ctrl.TraySnapshot()
	t.applySnapshotLocked(snapshot)
}

func (t *Tray) applySnapshotLocked(snapshot Snapshot) {
	desiredMode := layoutModeFor(len(snapshot.Profiles))
	if !t.built || t.layoutMode != desiredMode || !sameProfileIDs(t.profileIDs, snapshot.Profiles) {
		t.rebuildMenuLocked(snapshot, desiredMode)
		return
	}
	t.updateInPlaceLocked(snapshot)
}

func (t *Tray) rebuildMenuLocked(snapshot Snapshot, mode profileLayoutMode) {
	t.stopWatchersLocked()
	if t.built {
		t.backend.ResetMenu()
	}

	headerTitle := headerLabel(snapshot.Version)
	headerRaw := t.backend.AddMenuItem(headerTitle, "NPC GUI")
	headerRaw.Disable()
	header := &cachedItem{item: headerRaw, title: headerTitle, tooltip: "NPC GUI", disabled: true}

	statusTitle := statusLabel(snapshot)
	statusRaw := t.backend.AddMenuItem(statusTitle, "运行状态")
	statusRaw.Disable()
	status := &cachedItem{item: statusRaw, title: statusTitle, tooltip: "运行状态", disabled: true}

	t.backend.AddSeparator()

	var panelClicks <-chan struct{}
	if t.openPanel != nil {
		panelClicks = t.backend.AddMenuItem("连接面板", "查看状态并快速启停连接").Clicked()
	}
	showRaw := t.backend.AddMenuItem("显示主窗口", "显示 NPC 客户端")
	startRaw := t.backend.AddMenuItem("启动全部连接", "启动所有未运行的连接")
	startItem := &cachedItem{item: startRaw, title: "启动全部连接", tooltip: "启动所有未运行的连接"}
	stopRaw := t.backend.AddMenuItem("停止全部连接", "停止所有运行中的连接")
	stopItem := &cachedItem{item: stopRaw, title: "停止全部连接", tooltip: "停止所有运行中的连接"}

	canStartAll, canStopAll := bulkActionState(snapshot)
	startItem.setDisabled(!canStartAll)
	stopItem.setDisabled(!canStopAll)

	nameCounts := countProfileNames(snapshot.Profiles)
	var profilesMenu *cachedItem
	profileItems := make([]*cachedItem, 0, len(snapshot.Profiles))
	profileIDs := make([]string, 0, len(snapshot.Profiles))

	switch mode {
	case layoutInline:
		t.backend.AddSeparator()
		for _, p := range snapshot.Profiles {
			title, tip, checked, disabled := formatProfileItem(p, nameCounts[cleanDisplayName(p.Name)] > 1)
			raw := t.backend.AddMenuItemCheckbox(title, tip, checked)
			ci := &cachedItem{item: raw, title: title, tooltip: tip, checked: checked}
			ci.setDisabled(disabled)
			profileItems = append(profileItems, ci)
			profileIDs = append(profileIDs, p.ID)
		}
	case layoutSubmenu:
		t.backend.AddSeparator()
		subTitle := profilesSubmenuLabel(snapshot)
		parentRaw := t.backend.AddMenuItem(subTitle, "展开并单独启停连接档案")
		profilesMenu = &cachedItem{item: parentRaw, title: subTitle, tooltip: "展开并单独启停连接档案"}
		for _, p := range snapshot.Profiles {
			title, tip, checked, disabled := formatProfileItem(p, nameCounts[cleanDisplayName(p.Name)] > 1)
			raw := parentRaw.AddSubMenuItemCheckbox(title, tip, checked)
			ci := &cachedItem{item: raw, title: title, tooltip: tip, checked: checked}
			ci.setDisabled(disabled)
			profileItems = append(profileItems, ci)
			profileIDs = append(profileIDs, p.ID)
		}
	}

	t.backend.AddSeparator()
	autostartRaw := t.backend.AddMenuItemCheckbox("开机自启", "登录时自动启动 NPC 客户端", snapshot.LaunchAtLogin)
	autostartItem := &cachedItem{
		item:    autostartRaw,
		title:   "开机自启",
		tooltip: "登录时自动启动 NPC 客户端",
		checked: snapshot.LaunchAtLogin,
	}

	t.backend.AddSeparator()
	quitRaw := t.backend.AddMenuItem("退出 NPC 客户端", "停止全部连接并退出")

	t.setTooltipLocked(tooltipLabel(snapshot))
	t.header = header
	t.status = status
	t.start = startItem
	t.stop = stopItem
	t.profilesMenu = profilesMenu
	t.profileItems = profileItems
	t.profileIDs = profileIDs
	t.layoutMode = mode
	t.autostart = autostartItem
	t.built = true

	genDone := make(chan struct{})
	t.genDone = genDone

	go t.watchCore(genDone, panelClicks, showRaw, startRaw, stopRaw, autostartItem, quitRaw)
	for i, ci := range profileItems {
		go t.watchProfile(genDone, profileIDs[i], ci)
	}
}

func (t *Tray) updateInPlaceLocked(snapshot Snapshot) {
	t.header.setTitle(headerLabel(snapshot.Version))
	t.status.setTitle(statusLabel(snapshot))
	t.setTooltipLocked(tooltipLabel(snapshot))

	canStartAll, canStopAll := bulkActionState(snapshot)
	t.start.setDisabled(!canStartAll)
	t.stop.setDisabled(!canStopAll)

	if t.profilesMenu != nil {
		t.profilesMenu.setTitle(profilesSubmenuLabel(snapshot))
	}
	nameCounts := countProfileNames(snapshot.Profiles)
	for i, p := range snapshot.Profiles {
		if i >= len(t.profileItems) {
			break
		}
		title, tip, checked, disabled := formatProfileItem(p, nameCounts[cleanDisplayName(p.Name)] > 1)
		ci := t.profileItems[i]
		ci.setTitle(title)
		ci.setTooltip(tip)
		ci.setChecked(checked)
		ci.setDisabled(disabled)
	}

	t.autostart.setChecked(snapshot.LaunchAtLogin)
}

func (t *Tray) setTooltipLocked(tooltip string) {
	if t.tooltip == tooltip {
		return
	}
	t.tooltip = tooltip
	t.backend.SetTooltip(tooltip)
}

func (t *Tray) stopWatchersLocked() {
	if t.genDone != nil {
		close(t.genDone)
		t.genDone = nil
	}
}

func (t *Tray) runProfileToggle(id string) {
	t.actionMu.Lock()
	if t.toggling[id] {
		t.actionMu.Unlock()
		go t.Update()
		return
	}
	t.toggling[id] = true
	t.actionMu.Unlock()

	go func() {
		defer func() {
			t.actionMu.Lock()
			delete(t.toggling, id)
			t.actionMu.Unlock()
		}()
		_ = t.ctrl.TrayToggleProfile(id)
		t.Update()
	}()
}

func (t *Tray) runBulkAction(fn func() error) {
	t.actionMu.Lock()
	if t.bulkBusy {
		t.actionMu.Unlock()
		return
	}
	t.bulkBusy = true
	t.actionMu.Unlock()

	go func() {
		defer func() {
			t.actionMu.Lock()
			t.bulkBusy = false
			t.actionMu.Unlock()
		}()
		_ = fn()
		t.Update()
	}()
}

func (t *Tray) runAutostartToggle() {
	t.actionMu.Lock()
	if t.autostartBusy {
		t.actionMu.Unlock()
		go t.Update()
		return
	}
	t.autostartBusy = true
	t.actionMu.Unlock()

	go func() {
		defer func() {
			t.actionMu.Lock()
			t.autostartBusy = false
			t.actionMu.Unlock()
		}()
		_ = t.ctrl.TrayToggleAutostart()
		t.Update()
	}()
}

func (t *Tray) watchCore(done, panelClicks <-chan struct{}, show, startAll, stopAll menuItem, autostart *cachedItem, quit menuItem) {
	for {
		select {
		case <-done:
			return
		case _, ok := <-panelClicks:
			if !ok {
				return
			}
			t.openPanel()
		case _, ok := <-show.Clicked():
			if !ok {
				return
			}
			go t.ctrl.ShowWindow()
		case _, ok := <-startAll.Clicked():
			if !ok {
				return
			}
			t.runBulkAction(t.ctrl.TrayStartAll)
		case _, ok := <-stopAll.Clicked():
			if !ok {
				return
			}
			t.runBulkAction(t.ctrl.TrayStopAll)
		case _, ok := <-autostart.item.Clicked():
			if !ok {
				return
			}
			autostart.invalidateChecked()
			t.runAutostartToggle()
		case _, ok := <-quit.Clicked():
			if !ok {
				return
			}
			t.ctrl.TrayQuit()
			return
		}
	}
}

func (t *Tray) watchProfile(done <-chan struct{}, profileID string, ci *cachedItem) {
	for {
		select {
		case <-done:
			return
		case _, ok := <-ci.item.Clicked():
			if !ok {
				return
			}
			ci.invalidateChecked()
			t.runProfileToggle(profileID)
		}
	}
}

// Ready reports whether the menu has been built.
func (t *Tray) Ready() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.ready
}

func layoutModeFor(count int) profileLayoutMode {
	switch {
	case count <= 0:
		return layoutEmpty
	case count <= InlineProfileLimit:
		return layoutInline
	default:
		return layoutSubmenu
	}
}

func sameProfileIDs(existing []string, profiles []ProfileItem) bool {
	if len(existing) != len(profiles) {
		return false
	}
	for i := range existing {
		if existing[i] != profiles[i].ID {
			return false
		}
	}
	return true
}

func errorProfileCount(profiles []ProfileItem) int {
	count := 0
	for _, p := range profiles {
		if p.State == "error" {
			count++
		}
	}
	return count
}

func headerLabel(version string) string {
	if version == "" {
		version = "dev"
	}
	return "NPC 客户端 v" + version
}

func statusLabel(snapshot Snapshot) string {
	if errs := errorProfileCount(snapshot.Profiles); errs > 0 {
		return fmt.Sprintf("在线 %d · 运行 %d · 异常 %d · 档案 %d", snapshot.Online, snapshot.Running, errs, snapshot.Total)
	}
	return fmt.Sprintf("在线 %d · 运行 %d · 档案 %d", snapshot.Online, snapshot.Running, snapshot.Total)
}

func tooltipLabel(snapshot Snapshot) string {
	if errs := errorProfileCount(snapshot.Profiles); errs > 0 {
		return fmt.Sprintf("NPC 客户端 · 在线 %d · 异常 %d", snapshot.Online, errs)
	}
	return fmt.Sprintf("NPC 客户端 · 在线 %d · 运行 %d", snapshot.Online, snapshot.Running)
}

func profilesSubmenuLabel(snapshot Snapshot) string {
	total := snapshot.Total
	if total == 0 {
		total = len(snapshot.Profiles)
	}
	if errs := errorProfileCount(snapshot.Profiles); errs > 0 {
		return fmt.Sprintf("连接档案 · 在线 %d/%d · 异常 %d", snapshot.Online, total, errs)
	}
	return fmt.Sprintf("连接档案 · 在线 %d/%d", snapshot.Online, total)
}

func bulkActionState(snapshot Snapshot) (canStartAll, canStopAll bool) {
	if snapshot.Total == 0 && len(snapshot.Profiles) == 0 {
		return false, false
	}
	if len(snapshot.Profiles) == 0 {
		return true, true
	}
	for _, p := range snapshot.Profiles {
		if p.Active {
			canStopAll = true
		} else {
			canStartAll = true
		}
	}
	if snapshot.Running > 0 {
		canStopAll = true
	}
	return canStartAll, canStopAll
}

func cleanDisplayName(raw string) string {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" {
		return "未命名连接"
	}
	return name
}

func cleanHostHint(raw string) string {
	return strings.Join(strings.Fields(raw), " ")
}

func countProfileNames(profiles []ProfileItem) map[string]int {
	counts := make(map[string]int, len(profiles))
	for _, p := range profiles {
		counts[cleanDisplayName(p.Name)]++
	}
	return counts
}

func formatProfileItem(p ProfileItem, disambiguate bool) (title, tooltip string, checked, disabled bool) {
	fullName := cleanDisplayName(p.Name)
	display := truncateRunes(fullName, maxProfileNameRunes)
	host := cleanHostHint(p.Host)
	if disambiguate && host != "" && !strings.EqualFold(host, fullName) {
		display = fmt.Sprintf("%s (%s)", display, truncateRunes(host, maxHostHintRunes))
	}

	tipTarget := fullName
	if host != "" && !strings.EqualFold(host, fullName) {
		tipTarget = fmt.Sprintf("%s (%s)", fullName, host)
	}

	label := profileStateLabel(p.State)
	title = fmt.Sprintf("%s · %s", display, label)
	if p.State == "stopping" {
		return title, "正在停止 " + tipTarget, true, true
	}
	if p.Active {
		return title, "点击停止 " + tipTarget, true, false
	}
	return title, "点击启动 " + tipTarget, false, false
}

func profileStateLabel(state string) string {
	switch state {
	case "starting":
		return "连接中"
	case "running":
		return "运行中"
	case "online":
		return "在线"
	case "reconnecting":
		return "重连中"
	case "stopping":
		return "停止中"
	case "error":
		return "异常"
	default:
		return "已停止"
	}
}

func truncateRunes(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "…"
}
