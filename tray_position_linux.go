package main

import (
	"context"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func positionPanel(ctx context.Context, width, _ int) {
	screens, err := wailsRuntime.ScreenGetAll(ctx)
	if err == nil {
		for _, screen := range screens {
			if screen.IsCurrent || screen.IsPrimary {
				wailsRuntime.WindowSetPosition(ctx, max(0, screen.Size.Width-width-12), 38)
				return
			}
		}
	}
	wailsRuntime.WindowCenter(ctx)
}
