package host

import (
	"os"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

var (
	procCreateWindowExW = pickerUser32.NewProc("CreateWindowExW")
	procDestroyWindow   = pickerUser32.NewProc("DestroyWindow")
	procShowWindow      = pickerUser32.NewProc("ShowWindow")
	procIsWindowEnabled = pickerUser32.NewProc("IsWindowEnabled")
	procGetModuleHandle = pickerKernel32.NewProc("GetModuleHandleW")
)

func TestPickerHandoffReenablesOwnerBeforeDialogHides(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const (
		wsPopup   = 0x80000000
		wsVisible = 0x10000000
		swHide    = 0
	)
	hInst, _, _ := procGetModuleHandle.Call(0)
	dlgClass, err := syscall.UTF16PtrFromString("#32770")
	if err != nil {
		t.Fatal(err)
	}
	empty, err := syscall.UTF16PtrFromString("")
	if err != nil {
		t.Fatal(err)
	}

	offscreen := int32(-32000)
	createPopup := func(owner uintptr) uintptr {
		h, _, callErr := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(dlgClass)),
			uintptr(unsafe.Pointer(empty)),
			wsPopup|wsVisible,
			uintptr(offscreen), uintptr(offscreen), 100, 100,
			owner, 0, hInst, 0,
		)
		if h == 0 {
			t.Fatalf("CreateWindowExW failed: %v", callErr)
		}
		return h
	}

	owner := createPopup(0)
	defer procDestroyWindow.Call(owner)
	procEnableWindow.Call(owner, 0)
	if enabled, _, _ := procIsWindowEnabled.Call(owner); enabled != 0 {
		t.Fatal("owner should start disabled")
	}

	// PID 不匹配时不恢复，避免句柄复用误伤其他进程窗口。
	handoffOwnerWindow(owner, uint32(os.Getpid())+1, uint32(os.Getpid()))
	if enabled, _, _ := procIsWindowEnabled.Call(owner); enabled != 0 {
		t.Fatal("mismatched parent PID must not re-enable owner")
	}

	unhook := installPickerHandoff(owner, uint32(os.Getpid()))
	defer unhook()

	dlg := createPopup(0)
	defer procDestroyWindow.Call(dlg)

	// 文件对话框弹出的子提示框（有 owner）关闭时不应提前恢复主窗口。
	subDlg := createPopup(dlg)
	defer procDestroyWindow.Call(subDlg)
	procShowWindow.Call(subDlg, swHide)
	if enabled, _, _ := procIsWindowEnabled.Call(owner); enabled != 0 {
		t.Fatal("owned sub-dialog hiding must not re-enable owner")
	}

	// 主文件对话框隐藏前应先恢复主窗口，避免系统跳过禁用的主窗口激活下层窗口。
	procShowWindow.Call(dlg, swHide)
	if enabled, _, _ := procIsWindowEnabled.Call(owner); enabled == 0 {
		t.Fatal("owner was not re-enabled when picker dialog hid")
	}
}
