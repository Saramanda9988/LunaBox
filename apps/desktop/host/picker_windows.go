package host

import (
	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"

	"lunabox/backend/appruntime"
)

var enableWindow = windows.NewLazySystemDLL("user32.dll").NewProc("EnableWindow")

func (r *Runtime) OpenFile(o appruntime.OpenDialogOptions) (string, error) {
	if !r.IsolateFilePicker.Load() {
		return r.open(o, false)
	}
	if r.Win == nil || r.PickerContext == nil {
		return "", appruntime.ErrUnavailable
	}

	// 子进程的对话框没有主窗口句柄，主进程负责维持模态交互。
	// 只在主线程切换输入状态，等待子进程的工作留在调用方的后台协程。
	var owner uintptr
	mygo.RunOnMain(func() {
		hwnd := r.Win.NativeHandle()
		if hwnd == 0 {
			return
		}
		// EnableWindow 返回非零表示窗口原本就禁用。重复请求按取消处理，
		// 由第一次请求负责恢复输入。
		if disabled, _, _ := enableWindow.Call(hwnd, 0); disabled == 0 {
			owner = hwnd
		}
	})
	if owner == 0 {
		return "", nil
	}
	defer mygo.RunOnMain(func() {
		if r.Win.NativeHandle() == owner {
			enableWindow.Call(owner, 1)
			if r.Win.IsVisible() && !r.Win.IsMinimized() {
				r.Win.Focus()
			}
		}
	})
	return isolatedFile(r.PickerContext, o)
}
