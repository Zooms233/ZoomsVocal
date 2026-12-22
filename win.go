package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procSetWindowsHookEx = user32.NewProc("SetWindowsHookExW")
	procCallNextHookEx   = user32.NewProc("CallNextHookEx")
	procGetMessage       = user32.NewProc("GetMessageW")
	procSendInput        = user32.NewProc("SendInput")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procCloseClipboard   = user32.NewProc("CloseClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	procGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	procGlobalLock       = kernel32.NewProc("GlobalLock")
	procGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	procCreateMutex      = kernel32.NewProc("CreateMutexW")
)

// 单实例：命名互斥体，进程退出后由系统自动释放。
func alreadyRunning() bool {
	name, _ := syscall.UTF16PtrFromString("voice-input-single-instance")
	h, _, err := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return false
	}
	return err == syscall.Errno(183) // ERROR_ALREADY_EXISTS
}

var hotkeyVK = map[string]uint32{
	"right_alt":  0xA5,
	"left_alt":   0xA4,
	"right_ctrl": 0xA3,
	"left_ctrl":  0xA2,
	"capslock":   0x14,
	"right_win":  0x5C,
}

type kbdLLHook struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type keybdInput struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

type input struct {
	Type uint32
	Ki   keybdInput
	_    [8]byte
}

const (
	whKeyboardLL    = 13
	wmKeyDown       = 0x100
	wmKeyUp         = 0x101
	wmSysKeyDown    = 0x104
	wmSysKeyUp      = 0x105
	keyeventfKeyUp  = 0x0002
	cfUnicodeText   = 13
	gmemMoveable    = 0x0002
	vkControl       = 0x11
	vkV             = 0x56
)

// hook 安装低级键盘钩子，热键按下时回调 onTap，并吞掉该按键。
func hook(vk uint32, onTap func()) {
	runtime.LockOSThread()
	cb := syscall.NewCallback(func(nCode int32, wParam uintptr, lParam uintptr) uintptr {
		if nCode >= 0 {
			kb := (*kbdLLHook)(unsafe.Pointer(lParam))
			if kb.VkCode == vk {
				if wParam == wmKeyUp || wParam == wmSysKeyUp {
					go onTap()
				}
				return 1
			}
		}
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	})

	hmod, _, _ := procGetModuleHandle.Call(0)
	h, _, err := procSetWindowsHookEx.Call(whKeyboardLL, cb, hmod, 0)
	if h == 0 {
		panic(fmt.Sprintf("安装键盘钩子失败: %v", err))
	}

	var msg [48]byte
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		if r == 0 || r == ^uintptr(0) {
			return
		}
	}
}

func setClipboard(text string) error {
	u16, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	if r, _, _ := procOpenClipboard.Call(0); r == 0 {
		return fmt.Errorf("打开剪贴板失败")
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()

	size := uintptr(len(u16) * 2)
	h, _, _ := procGlobalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return fmt.Errorf("分配内存失败")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return fmt.Errorf("锁定内存失败")
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(u16)), u16)
	procGlobalUnlock.Call(h)

	if r, _, _ := procSetClipboardData.Call(cfUnicodeText, h); r == 0 {
		return fmt.Errorf("写入剪贴板失败")
	}
	return nil
}

func sendCtrlV() {
	ins := [4]input{
		{Type: 1, Ki: keybdInput{WVk: vkControl}},
		{Type: 1, Ki: keybdInput{WVk: vkV}},
		{Type: 1, Ki: keybdInput{WVk: vkV, DwFlags: keyeventfKeyUp}},
		{Type: 1, Ki: keybdInput{WVk: vkControl, DwFlags: keyeventfKeyUp}},
	}
	procSendInput.Call(4, uintptr(unsafe.Pointer(&ins[0])), unsafe.Sizeof(ins[0]))
}
