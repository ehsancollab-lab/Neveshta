package main

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Capture a native child and a UIA element. Chromium may share a single
// rendering HWND across multiple input fields. Never read field contents.
type guiThreadInfo struct {
	Size, Flags                               uint32
	Active, Focus, Capture, Menu, Move, Caret uintptr
	CaretRect                                 rect
}

func focusedChild(target uintptr) uintptr {
	var g guiThreadInfo
	g.Size = uint32(unsafe.Sizeof(g))
	thread := ui("GetWindowThreadProcessId", target, 0)
	if thread == 0 {
		return 0
	}
	ok, _, _ := user.NewProc("GetGUIThreadInfo").Call(thread, uintptr(unsafe.Pointer(&g)))
	if ok == 0 || g.Active != target || g.Flags&0x1e != 0 {
		return 0
	}
	return g.Focus
}

// COM pointers stay on one MTA thread. Slots follow UIAutomationClient.h.
// A stalled accessibility provider cannot accumulate workers or authorize input.
type automation struct{ table *[36]uintptr }

func (a *automation) release() {
	if a != nil {
		syscall.SyscallN(a.table[2], uintptr(unsafe.Pointer(a)))
	}
}
func (a *automation) property(slot int, want int32) bool {
	var v int32
	hr, _, _ := syscall.SyscallN(a.table[slot], uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(&v)))
	return hr == 0 && v == want
}
func (a *automation) focused() *automation {
	var field *automation
	hr, _, _ := syscall.SyscallN(a.table[8], uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(&field)))
	// Only Edit with keyboard focus. Reject protected fields and
	// unavailable properties. Do not query names, values, or text patterns.
	if hr != 0 || field == nil || !field.property(35, 0) || !field.property(26, 1) ||
		!field.property(21, 50004) {
		field.release()
		return nil
	}
	return field
}
func (a *automation) matches(field *automation) bool {
	if field == nil {
		return false
	}
	now := a.focused()
	if now == nil {
		return false
	}
	defer now.release()
	var same int32
	hr, _, _ := syscall.SyscallN(a.table[3], uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(field)), uintptr(unsafe.Pointer(now)), uintptr(unsafe.Pointer(&same)))
	return hr == 0 && same != 0
}

type focusCheck struct {
	start bool
	reply chan bool
}

var focusChecks = make(chan focusCheck)

func verifyField(start bool) bool {
	timer := time.NewTimer(850 * time.Millisecond)
	defer timer.Stop()
	req := focusCheck{start, make(chan bool, 1)}
	select {
	case focusChecks <- req:
	case <-timer.C:
		return false
	}
	select {
	case ok := <-req.reply:
		return ok
	case <-timer.C:
		return false
	}
}
func watchFocus() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole := syscall.NewLazyDLL(os.Getenv("SystemRoot") + "\\System32\\ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 0)
	if int32(hr) < 0 {
		return
	}
	defer ole.NewProc("CoUninitialize").Call()
	cls := syscall.GUID{Data1: 0xff48dba4, Data2: 0x60ef, Data3: 0x4201, Data4: [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
	iid := syscall.GUID{Data1: 0x30cbe57d, Data2: 0xd9d0, Data3: 0x452a, Data4: [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
	var client, field *automation
	hr, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&client)))
	if hr != 0 || client == nil {
		return
	}
	defer client.release()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case c := <-focusChecks:
			if c.start {
				field.release()
				field = client.focused()
				c.reply <- field != nil
			} else {
				c.reply <- client.matches(field)
			}
		case <-ticker.C:
			if !dictation.TryLock() {
				continue
			}
			recording, typing := dictation.target != 0, dictation.typing
			waiting:=pendingRecovery.live(time.Now())
			dictation.Unlock()
			if field != nil && !typing && recording && !client.matches(field) {
				dictation.Lock()
				if dictation.target!=0 {dictation.lost=true}
				dictation.Unlock()
			}
			if field != nil && !typing && !recording && !waiting {
				field.release()
				field = nil
			}
		}
	}
}
