package host

import (
	"os"
	"sync"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"

	"lunabox/backend/appruntime"
)

var (
	pickerUser32   = windows.NewLazySystemDLL("user32.dll")
	pickerKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procEnableWindow             = pickerUser32.NewProc("EnableWindow")
	procAllowSetForegroundWindow = pickerUser32.NewProc("AllowSetForegroundWindow")
	procSetForegroundWindow      = pickerUser32.NewProc("SetForegroundWindow")
	procGetForegroundWindow      = pickerUser32.NewProc("GetForegroundWindow")
	procGetWindow                = pickerUser32.NewProc("GetWindow")
	procGetAncestor              = pickerUser32.NewProc("GetAncestor")
	procGetClassNameW            = pickerUser32.NewProc("GetClassNameW")
	procGetWindowThreadProcessId = pickerUser32.NewProc("GetWindowThreadProcessId")
	procIsWindow                 = pickerUser32.NewProc("IsWindow")
	procIsWindowVisible          = pickerUser32.NewProc("IsWindowVisible")
	procIsIconic                 = pickerUser32.NewProc("IsIconic")
	procSetWindowsHookExW        = pickerUser32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx      = pickerUser32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx           = pickerUser32.NewProc("CallNextHookEx")
	procGetCurrentThreadId       = pickerKernel32.NewProc("GetCurrentThreadId")
)

const (
	whCallWndProc       = 4
	wmShowWindow        = 0x0018
	wmWindowPosChanging = 0x0046
	swpHideWindow       = 0x0080
	gaRoot              = 2
	gwOwner             = 4
)

type cwpStruct struct {
	LParam  uintptr
	WParam  uintptr
	Message uint32
	Hwnd    uintptr
}

type windowPos struct {
	Hwnd            uintptr
	HwndInsertAfter uintptr
	X, Y, Cx, Cy    int32
	Flags           uint32
}

type pickerHandoffState struct {
	hook      uintptr
	owner     uintptr
	parentPID uint32
	myPID     uint32
	handedOff bool
}

var (
	pickerHookOnce sync.Once
	pickerHookCB   uintptr
	activeHandoff  *pickerHandoffState
)

func (r *Runtime) OpenFile(o appruntime.OpenDialogOptions) (string, error) {
	if !r.IsolateFilePicker.Load() {
		return r.open(o, false)
	}
	if r.Win == nil || r.PickerContext == nil {
		return "", appruntime.ErrUnavailable
	}
	if !r.pickerOpen.CompareAndSwap(false, true) {
		return "", nil
	}
	defer r.pickerOpen.Store(false)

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
		if disabled, _, _ := procEnableWindow.Call(hwnd, 0); disabled == 0 {
			owner = hwnd
		}
	})
	if owner == 0 {
		return "", nil
	}
	defer mygo.RunOnMain(func() {
		if r.Win.NativeHandle() == owner {
			// 正常关闭时子进程已在对话框隐藏前恢复主窗口并交还焦点；
			// 这里作为兜底，防止子进程异常退出导致主窗口一直处于禁用状态。
			wasDisabled, _, _ := procEnableWindow.Call(owner, 1)
			if (wasDisabled != 0 || r.Win.IsFocused()) && r.Win.IsVisible() && !r.Win.IsMinimized() {
				r.Win.Focus()
			}
		}
	})
	return isolatedFile(r.PickerContext, pickerRequest{
		Options:   o,
		Owner:     owner,
		ParentPID: uint32(os.Getpid()),
	})
}

func allowPickerForeground(pid int) {
	if pid > 0 {
		procAllowSetForegroundWindow.Call(uintptr(pid))
	}
}

func getPickerHookCallback() uintptr {
	pickerHookOnce.Do(func() {
		pickerHookCB = syscall.NewCallback(func(code, wp, lp uintptr) uintptr {
			st := activeHandoff
			var hook uintptr
			if st != nil {
				hook = st.hook
				if int32(code) >= 0 && lp != 0 && !st.handedOff {
					cwp := (*cwpStruct)(nativePtr(lp))
					if isHidingPickerDialog(cwp) {
						st.handedOff = true
						handoffOwnerWindow(st.owner, st.parentPID, st.myPID)
					}
				}
			}
			r, _, _ := procCallNextHookEx.Call(hook, code, wp, lp)
			return r
		})
	})
	return pickerHookCB
}

// installPickerHandoff 在文件选择子进程的 UI 线程上安装消息钩子，
// 在系统文件对话框隐藏前先重新启用主窗口并将前台焦点交还给主进程。
// 必须在运行对话框的同一 UI 线程调用，返回的清理函数也需在该线程调用。
func installPickerHandoff(owner uintptr, parentPID uint32) func() {
	if owner == 0 || parentPID == 0 {
		return func() {}
	}
	st := &pickerHandoffState{
		owner:     owner,
		parentPID: parentPID,
		myPID:     uint32(os.Getpid()),
	}
	prev := activeHandoff
	activeHandoff = st
	tid, _, _ := procGetCurrentThreadId.Call()
	st.hook, _, _ = procSetWindowsHookExW.Call(whCallWndProc, getPickerHookCallback(), 0, tid)
	return func() {
		if st.hook != 0 {
			procUnhookWindowsHookEx.Call(st.hook)
			st.hook = 0
		}
		if activeHandoff == st {
			activeHandoff = prev
		}
		if !st.handedOff {
			st.handedOff = true
			handoffOwnerWindow(st.owner, st.parentPID, st.myPID)
		}
	}
}

func isHidingPickerDialog(cwp *cwpStruct) bool {
	hiding := cwp.Message == wmShowWindow && cwp.WParam == 0
	if !hiding && cwp.Message == wmWindowPosChanging && cwp.LParam != 0 {
		pos := (*windowPos)(nativePtr(cwp.LParam))
		hiding = pos.Flags&swpHideWindow != 0
	}
	if !hiding {
		return false
	}
	if vis, _, _ := procIsWindowVisible.Call(cwp.Hwnd); vis == 0 {
		return false
	}
	root, _, _ := procGetAncestor.Call(cwp.Hwnd, gaRoot)
	if root != cwp.Hwnd {
		return false
	}
	if own, _, _ := procGetWindow.Call(cwp.Hwnd, gwOwner); own != 0 {
		return false
	}
	return windowClassName(cwp.Hwnd) == "#32770"
}

func nativePtr(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}

func windowClassName(hwnd uintptr) string {
	var buf [32]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:n])
}

func handoffOwnerWindow(owner uintptr, parentPID, myPID uint32) {
	if ok, _, _ := procIsWindow.Call(owner); ok == 0 {
		return
	}
	var ownerPID uint32
	procGetWindowThreadProcessId.Call(owner, uintptr(unsafe.Pointer(&ownerPID)))
	if ownerPID != parentPID {
		return
	}
	// 必须在对话框隐藏前恢复主窗口，否则 Windows 会跳过已禁用的主窗口，
	// 激活下层的其他应用窗口并把主窗口压到下层。
	procEnableWindow.Call(owner, 1)

	fg, _, _ := procGetForegroundWindow.Call()
	var fgPID uint32
	if fg != 0 {
		procGetWindowThreadProcessId.Call(fg, uintptr(unsafe.Pointer(&fgPID)))
	}
	if fgPID != myPID {
		return
	}
	procAllowSetForegroundWindow.Call(uintptr(parentPID))
	vis, _, _ := procIsWindowVisible.Call(owner)
	mini, _, _ := procIsIconic.Call(owner)
	if vis != 0 && mini == 0 {
		procSetForegroundWindow.Call(owner)
	}
}
