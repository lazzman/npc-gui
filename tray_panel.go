package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"npc-gui/internal/model"
	"npc-gui/internal/tray"
)

const (
	panelFlag   = "--tray-panel"
	panelPrefix = "npc-panel:"
	panelWidth  = 428
)

type panelSession struct {
	cancel  context.CancelFunc
	changed chan struct{}
}

type panelCommand struct {
	Action string
	ID     string
}

type panelState struct {
	Snapshot tray.Snapshot
	Reply    bool
	Message  string
}

func (a *App) toggleTrayPanel() {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	if a.panel != nil {
		a.panel.cancel()
		a.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	panel := &panelSession{cancel: cancel, changed: make(chan struct{}, 1)}
	a.panel = panel
	a.mu.Unlock()
	go func() {
		err := a.serveTrayPanel(ctx, panel)
		a.mu.Lock()
		a.panel = nil
		a.mu.Unlock()
		if err != nil && ctx.Err() == nil {
			a.logf("tray panel failed: %v", err)
			a.ShowWindow()
		}
		cancel()
	}()
}

func (a *App) serveTrayPanel(ctx context.Context, panel *panelSession) error {
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, binary, panelFlag)
	cmd.Env = append(os.Environ(), "devserver=127.0.0.1:0")
	input, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer output.Close()
	if err = cmd.Start(); err != nil {
		return err
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	actions := make(chan panelCommand)
	go func() {
		defer close(actions)
		scanner := bufio.NewScanner(output)
		for scanner.Scan() {
			payload, found := strings.CutPrefix(scanner.Text(), panelPrefix)
			var action panelCommand
			if !found || json.Unmarshal([]byte(payload), &action) != nil {
				continue
			}
			select {
			case actions <- action:
			case <-ctx.Done():
				return
			}
		}
	}()
	encoder := json.NewEncoder(input)
	if err := encoder.Encode(a.TraySnapshot().Total); err != nil {
		return err
	}
	startup := time.NewTimer(12 * time.Second)
	defer startup.Stop()
	ready := false
	for {
		var state panelState
		select {
		case <-ctx.Done():
			return nil
		case <-startup.C:
			return errors.New("tray panel did not become ready")
		case <-panel.changed:
			if !ready {
				continue
			}
		case action, ok := <-actions:
			if !ok {
				return cmd.Wait()
			}
			if action.Action == "ready" {
				startup.Stop()
				ready = true
			}
			state.Reply = true
			if err := a.handlePanelCommand(action); err != nil {
				state.Message = err.Error()
			}
		}
		state.Snapshot = a.TraySnapshot()
		if err := encoder.Encode(state); err != nil {
			if ready {
				return nil
			}
			return err
		}
	}
}

func (a *App) handlePanelCommand(command panelCommand) error {
	if a.isQuitting() {
		return nil
	}
	switch command.Action {
	case "ready", "refresh":
		return nil
	case "start", "stop":
		if a.store == nil || a.manager == nil {
			return errors.New("应用尚未初始化")
		}
		if _, found := a.store.GetProfile(command.ID); !found {
			return errors.New("连接已不存在")
		}
		info := a.manager.Get(command.ID)
		if isProfileActive(info.State, info.PID) == (command.Action == "start") {
			return nil
		}
		if command.Action == "start" {
			return operationErrors([]model.OperationResult{a.StartProfile(command.ID)})
		}
		return operationErrors([]model.OperationResult{a.StopProfile(command.ID)})
	case "startAll":
		return a.TrayStartAll()
	case "stopAll":
		return a.TrayStopAll()
	case "enableLogin", "disableLogin":
		if a.currentSettings().LaunchAtLogin != (command.Action == "enableLogin") {
			return a.TrayToggleAutostart()
		}
	case "open", "settings", "inspect":
		a.ShowWindow()
		if command.Action != "open" {
			a.emit("tray:navigate", map[string]string{"action": command.Action, "id": command.ID})
		}
	case "quit":
		a.TrayQuit()
	default:
		return errors.New("不支持的托盘操作")
	}
	return nil
}

type TrayPanel struct {
	ctx     context.Context
	started chan struct{}
	connect sync.Once
	decoder *json.Decoder
	height  int
}

func runTrayPanel() error {
	prepareTrayPanelApp()
	decoder := json.NewDecoder(os.Stdin)
	var count int
	if err := decoder.Decode(&count); err != nil {
		return err
	}
	panel := &TrayPanel{decoder: decoder, started: make(chan struct{}), height: 188 + 44*min(7, max(1, count))}
	os.Args = os.Args[:1]
	return wails.Run(&options.App{
		Title:            "NPC GUI · 连接面板",
		Width:            panelWidth,
		Height:           panel.height,
		DisableResize:    true,
		Frameless:        true,
		AlwaysOnTop:      true,
		StartHidden:      true,
		BackgroundColour: &options.RGBA{R: 243, G: 243, B: 245, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		Mac:              &mac.Options{DisableZoom: true},
		OnStartup: func(ctx context.Context) {
			panel.ctx = ctx
			setDockVisible(false)
			close(panel.started)
		},
		Bind: []interface{}{panel},
	})
}

func (panel *TrayPanel) Connect() error {
	<-panel.started
	panel.connect.Do(func() {
		go func() {
			for {
				var state panelState
				if err := panel.decoder.Decode(&state); err != nil {
					panel.Close()
					return
				}
				wailsRuntime.EventsEmit(panel.ctx, "tray:state", state)
			}
		}()
	})
	return panel.Send("ready", "")
}

func (panel *TrayPanel) Send(action, id string) error {
	payload, err := json.Marshal(panelCommand{Action: action, ID: id})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(os.Stdout, panelPrefix+string(payload))
	return err
}

func (panel *TrayPanel) Show() {
	<-panel.started
	positionPanel(panel.ctx, panelWidth, panel.height)
	wailsRuntime.WindowShow(panel.ctx)
}

func (panel *TrayPanel) Close() {
	<-panel.started
	wailsRuntime.Quit(panel.ctx)
}
