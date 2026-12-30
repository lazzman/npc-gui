package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"npc-gui/internal/autostart"
	"npc-gui/internal/buildinfo"
	"npc-gui/internal/model"
	"npc-gui/internal/tray"
)

// SetStartHidden records whether the application was launched by autostart.
func (a *App) SetStartHidden(hidden bool) {
	a.mu.Lock()
	a.startHidden = hidden
	a.mu.Unlock()
}

func (a *App) syncAutostart(settings model.Settings) {
	if settings.LaunchAtLogin {
		if err := autostart.SetEnabled(true); err != nil {
			a.logf("autostart enable failed: %v", err)
		}
		return
	}
	if autostart.IsEnabled() {
		if err := autostart.SetEnabled(false); err != nil {
			a.logf("autostart disable failed: %v", err)
		}
	}
}

func (a *App) startTray() {
	a.mu.Lock()
	if a.tray != nil || a.quitting {
		a.mu.Unlock()
		return
	}
	t := tray.New(a)
	a.tray = t
	a.mu.Unlock()
	runOnMain(func() { t.Start(a.toggleTrayPanel) })
	a.logf("tray attached")
	go func() {
		time.Sleep(2 * time.Second)
		a.logf("tray ready=%v", t.Ready())
	}()
}

func (a *App) stopTray() {
	a.mu.RLock()
	t := a.tray
	panel := a.panel
	a.mu.RUnlock()
	if panel != nil {
		panel.cancel()
	}
	if t != nil {
		t.Stop()
	}
}

func (a *App) trayActive() bool {
	a.mu.RLock()
	fn := a.trayActiveFn
	t := a.tray
	a.mu.RUnlock()
	if fn != nil {
		return fn()
	}
	return t != nil && t.Ready()
}

func (a *App) trayStarted() bool {
	a.mu.RLock()
	t := a.tray
	a.mu.RUnlock()
	return t != nil
}

func (a *App) updateTray() {
	a.mu.RLock()
	t := a.tray
	panel := a.panel
	a.mu.RUnlock()
	if panel != nil {
		select {
		case panel.changed <- struct{}{}:
		default:
		}
	}
	if t != nil {
		t.Update()
	}
}

// TraySnapshot implements tray.Controller.
func (a *App) TraySnapshot() tray.Snapshot {
	snapshot := tray.Snapshot{Version: buildinfo.Version}
	settings := a.currentSettings()
	snapshot.LaunchAtLogin = settings.LaunchAtLogin
	snapshot.Theme = settings.Theme
	runtimes := map[string]model.RuntimeInfo{}
	if a.manager != nil {
		for _, info := range a.manager.List() {
			runtimes[info.ProfileID] = info
			if info.State == model.StateOnline {
				snapshot.Online++
			}
			if info.PID > 0 {
				snapshot.Running++
			}
		}
	}
	if a.store != nil {
		profiles := a.store.Profiles()
		snapshot.Total = len(profiles)
		snapshot.Profiles = make([]tray.ProfileItem, 0, len(profiles))
		for _, p := range profiles {
			info, ok := runtimes[p.ID]
			state := model.StateStopped
			if ok && info.State != "" {
				state = info.State
			}
			snapshot.Profiles = append(snapshot.Profiles, tray.ProfileItem{
				ID:       p.ID,
				Name:     trayProfileName(p),
				Host:     trayHostOnly(p.Server),
				Protocol: p.ConnType,
				State:    state,
				Active:   isProfileActive(state, info.PID),
			})
		}
	}
	return snapshot
}

func trayProfileName(p model.Profile) string {
	if name := strings.TrimSpace(p.Name); name != "" {
		return name
	}
	if host := trayHostOnly(p.Server); host != "" {
		return host
	}
	return "未命名连接"
}

func trayHostOnly(server string) string {
	s := strings.TrimSpace(server)
	if s == "" {
		return ""
	}
	if i := strings.IndexByte(s, '?'); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '#'); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
		if j := strings.IndexByte(s, '@'); j >= 0 {
			s = s[j+1:]
		}
	} else if j := strings.IndexByte(s, '@'); j >= 0 {
		s = s[:j]
	}
	if i := strings.IndexByte(s, '/'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if host, _, err := net.SplitHostPort(s); err == nil && host != "" {
		return host
	}
	return strings.Trim(s, "[]")
}

func isProfileActive(state string, pid int) bool {
	switch state {
	case model.StateStarting, model.StateRunning, model.StateOnline, model.StateReconnecting, model.StateStopping:
		return true
	default:
		return pid > 0
	}
}

// ShowWindow implements tray.Controller.
func (a *App) ShowWindow() {
	a.showMainWindow()
}

func (a *App) setDockVisible(visible bool) {
	a.mu.RLock()
	fn := a.setDockVisFn
	a.mu.RUnlock()
	if fn != nil {
		fn(visible)
		return
	}
	setDockVisible(visible)
}

func (a *App) hideToTray(ctx context.Context) {
	a.mu.RLock()
	hideFn := a.hideWindowFn
	a.mu.RUnlock()
	if hideFn != nil {
		hideFn(ctx)
	} else if ctx != nil {
		wailsRuntime.WindowHide(ctx)
	}
	a.setDockVisible(false)
}

func (a *App) showMainWindow() {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	a.cancelHiddenFallbackLocked()
	ctx := a.ctx
	showFn := a.showWindowFn
	a.mu.Unlock()
	if showFn == nil && ctx == nil {
		return
	}
	a.setDockVisible(true)
	if showFn != nil {
		showFn(ctx)
		return
	}
	wailsRuntime.WindowUnminimise(ctx)
	wailsRuntime.WindowShow(ctx)
}

func (a *App) cancelHiddenFallbackLocked() {
	a.hiddenFallbackGen++
	if a.hiddenFallbackTimer != nil {
		a.hiddenFallbackTimer.Stop()
		a.hiddenFallbackTimer = nil
	}
}

func (a *App) runHiddenFallback(gen uint64) {
	a.mu.Lock()
	if a.quitting || gen != a.hiddenFallbackGen {
		a.mu.Unlock()
		return
	}
	a.hiddenFallbackTimer = nil
	a.mu.Unlock()
	if a.trayActive() {
		return
	}
	a.mu.Lock()
	stale := a.quitting || gen != a.hiddenFallbackGen
	a.mu.Unlock()
	if stale {
		return
	}
	a.ShowWindow()
}

func (a *App) applyHiddenStartup(settings model.Settings) {
	a.mu.RLock()
	startHidden := a.startHidden
	delay := a.hiddenFallbackDelay
	a.mu.RUnlock()
	if !startHidden {
		return
	}
	if !settings.TrayEnabled {
		a.showMainWindow()
		return
	}
	if delay <= 0 {
		delay = 4 * time.Second
	}
	a.setDockVisible(false)
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	a.cancelHiddenFallbackLocked()
	gen := a.hiddenFallbackGen
	a.hiddenFallbackTimer = time.AfterFunc(delay, func() {
		a.runHiddenFallback(gen)
	})
	a.mu.Unlock()
}

// TrayStartAll implements tray.Controller.
func (a *App) TrayStartAll() error {
	err := operationErrors(a.StartAll())
	if err != nil {
		a.reportTrayError("启动全部连接失败", err.Error())
	}
	return err
}

// TrayStopAll implements tray.Controller.
func (a *App) TrayStopAll() error {
	err := operationErrors(a.StopAll())
	if err != nil {
		a.reportTrayError("停止全部连接失败", err.Error())
	}
	return err
}

// TrayToggleProfile implements tray.Controller.
func (a *App) TrayToggleProfile(id string) error {
	if a.store == nil || a.manager == nil {
		return errors.New("应用尚未初始化")
	}
	p, ok := a.store.GetProfile(id)
	if !ok {
		return errors.New("档案不存在")
	}
	info := a.manager.Get(id)
	var res model.OperationResult
	var action string
	if isProfileActive(info.State, info.PID) {
		action = "停止"
		res = a.StopProfile(id)
	} else {
		action = "启动"
		res = a.StartProfile(id)
	}
	if !res.OK {
		msg := strings.TrimSpace(res.Message)
		if msg == "" {
			msg = res.Code
		}
		a.reportTrayError(action+"连接失败", fmt.Sprintf("%s %s失败：%s", trayProfileName(p), action, msg))
		return errors.New(msg)
	}
	return nil
}

// TrayToggleAutostart implements tray.Controller.
func (a *App) TrayToggleAutostart() error {
	err := a.toggleAutostart()
	if err != nil {
		a.reportTrayError("开机自启设置失败", err.Error())
	}
	return err
}

func (a *App) reportTrayError(title, message string) {
	if strings.TrimSpace(message) == "" {
		return
	}
	a.emit("app:notice", map[string]string{"level": "error", "message": message})
	if a.currentSettings().Notifications && !a.isQuitting() {
		sendNotification(title, truncate(message, 140))
	}
}

// TrayQuit implements tray.Controller.
func (a *App) TrayQuit() {
	go a.quitFromTray()
}

func operationErrors(results []model.OperationResult) error {
	var messages []string
	for _, result := range results {
		if !result.OK {
			message := result.Message
			if message == "" {
				message = result.Code
			}
			if message != "" {
				messages = append(messages, message)
			}
		}
	}
	if len(messages) == 0 {
		return nil
	}
	return errors.New(strings.Join(messages, "；"))
}

func (a *App) toggleAutostart() error {
	settings := a.currentSettings()
	desired := !settings.LaunchAtLogin
	if err := autostart.SetEnabled(desired); err != nil {
		return fmt.Errorf("设置开机自启失败：%w", err)
	}
	settings.LaunchAtLogin = desired
	if a.store != nil {
		if _, err := a.store.SaveSettings(settings); err != nil {
			return fmt.Errorf("保存设置失败：%w", err)
		}
	}
	a.emit("settings:changed", settings)
	a.updateTray()
	return nil
}

func (a *App) quitRuntime(ctx context.Context) {
	a.mu.RLock()
	quitFn := a.quitAppFn
	wakeFn := a.wakeQuitFn
	a.mu.RUnlock()
	if quitFn != nil {
		quitFn(ctx)
	} else {
		wailsRuntime.Quit(ctx)
	}
	if wakeFn != nil {
		wakeFn()
		return
	}
	// Wails runs OnBeforeClose and C.Quit in a goroutine; wait briefly before
	// posting a wakeup event so macOS [NSApp run] exits promptly even when
	// triggered from the Dock menu outside the application window.
	go func() {
		time.Sleep(50 * time.Millisecond)
		wakeMainLoopForQuit()
	}()
}

func (a *App) quitFromTray() {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	a.quitting = true
	a.cancelHiddenFallbackLocked()
	a.mu.Unlock()
	if a.manager != nil {
		a.manager.Close()
	}
	a.quitRuntime(a.baseContext())
}

func (a *App) logf(format string, args ...any) {
	if a.logger != nil {
		a.logger.Info(fmt.Sprintf(format, args...))
	}
}
