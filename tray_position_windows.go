package main

import (
	"context"
	"unsafe"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

type panelRect struct {
	left, top, right, bottom int32
}

func workAreaAt(left, top int32) (panelRect, bool) {
	user := windows.NewLazySystemDLL("user32.dll")
	point := panelRect{left, top, left + 1, top + 1}
	monitor, _, _ := user.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&point)), 2)
	var info struct {
		size         uint32
		bounds, work panelRect
		flags        uint32
	}
	info.size = uint32(unsafe.Sizeof(info))
	ok, _, _ := user.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	return info.work, ok != 0
}

func positionPanel(ctx context.Context, width, height int) {
	var pointer struct{ left, top int32 }
	ok, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pointer)))
	if ok == 0 {
		wailsRuntime.WindowCenter(ctx)
		return
	}
	currentLeft, currentTop := wailsRuntime.WindowGetPosition(ctx)
	current, currentOK := workAreaAt(int32(currentLeft), int32(currentTop))
	target, targetOK := workAreaAt(pointer.left, pointer.top)
	if !currentOK || !targetOK {
		wailsRuntime.WindowCenter(ctx)
		return
	}
	if actualWidth, actualHeight := wailsRuntime.WindowGetSize(ctx); actualWidth > 0 && actualHeight > 0 {
		width, height = actualWidth, actualHeight
	}
	left := max(int(target.left)+6, min(int(pointer.left)-width/2, int(target.right)-width-6))
	top := int(target.bottom) - height - 6
	if pointer.top < (target.bottom+target.top)/2 {
		top = int(target.top) + 6
	}
	wailsRuntime.WindowSetPosition(ctx, left-int(current.left), top-int(current.top))
}
