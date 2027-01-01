package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL(os.Getenv("SystemRoot") + "\\System32\\user32.dll")

func ui(name string, args ...uintptr) uintptr { r, _, _ := user.NewProc(name).Call(args...); return r }
func str(s string) *uint16                    { p, _ := syscall.UTF16PtrFromString(s); return p }

type rect struct{ left, top, right, bottom int32 }
type message struct {
	hwnd   uintptr
	msg    uint32
	wp, lp uintptr
	t      uint32
	x, y   int32
	more   uint32
}

func widget() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var area rect
	ui("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&area)), 0)
	makeWindow := func(kind, text string, ex, style, x, y, w, h, parent, id uintptr) uintptr {
		k, t := str(kind), str(text)
		handle := ui("CreateWindowExW", ex, uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(t)), style, x, y, w, h, parent, id, 0, 0)
		runtime.KeepAlive(k)
		runtime.KeepAlive(t)
		return handle
	}
	win := makeWindow("STATIC", "نوشتا", 0x08000088, 0x80000000, 0, 0, 426, 40, 0, 0)
	if win == 0 {
		return
	}
	g := syscall.NewLazyDLL(os.Getenv("SystemRoot") + "\\System32\\gdi32.dll")
	font, _, _ := g.NewProc("GetStockObject").Call(17)
	if data, err := files.ReadFile("app/DastkhatBarFaNum-Regular.ttf"); err == nil && len(data) > 0 {
		var n uint32
		added, _, _ := g.NewProc("AddFontMemResourceEx").Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&n)))
		runtime.KeepAlive(data)
		if added != 0 {
			name := str("Dastkhat Bar FaNum")
			face, _, _ := g.NewProc("CreateFontW").Call(^uintptr(14), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(name)))
			runtime.KeepAlive(name)
			if face != 0 {
				font = face
			}
		}
	}
	gd := func(name string, args ...uintptr) uintptr { v, _, _ := g.NewProc(name).Call(args...); return v }
	var original, width uintptr
	var clicked, dismissed string
	var showing bool
	var s State
	var meters [2][14]int
	const white = 0xffffff
	const red = 0x2c2cd3
	var keys companionKeys
    paint := func() {
		var ps struct {
			dc              uintptr
			erase           int32
			bounds          rect
			restore, update int32
			reserved        [32]byte
		}
		target := ui("BeginPaint", win, uintptr(unsafe.Pointer(&ps)))
		defer ui("EndPaint", win, uintptr(unsafe.Pointer(&ps)))
		if width == 0 || target == 0 {
			return
		}
		dc := gd("CreateCompatibleDC", target)
		bmp := gd("CreateCompatibleBitmap", target, width, 40)
		old := gd("SelectObject", dc, bmp)
		gd("SelectObject", dc, font)
		gd("SetBkMode", dc, 1)
		gd("SetTextColor", dc, white)
		gd("SelectObject", dc, gd("GetStockObject", 8))
		gd("SelectObject", dc, gd("GetStockObject", 18))
		box := func(x, y, w, h, r, color uintptr) {
			gd("SetDCBrushColor", dc, color)
			gd("RoundRect", dc, x, y, x+w+1, y+h+1, r, r)
		}
		label := func(x, w uintptr, text string) {
			bounds := rect{int32(x), 0, int32(x + w), 40}
			t := str(text)
			ui("DrawTextW", dc, uintptr(unsafe.Pointer(t)), ^uintptr(0), uintptr(unsafe.Pointer(&bounds)), 0x25)
			runtime.KeepAlive(t)
		}
		box(0, 0, width, 40, 0, 0x191919)
		elapsed := max(int64(0), (time.Now().UnixMilli()-s.Start)/1000)
		clock := fmt.Sprintf("%02d:%02d:%02d", elapsed/3600, elapsed/60%60, elapsed%60)
		box(width-34, 6, 28, 28, 28, 0x2a2a2a)
		label(width-34, 28, "×")
		if s.Mode == "inserting" || s.Mode == "success" || s.Mode == "failure" {
			caption := map[string]string{"inserting": "در حال درج متن…", "success": "ارسال کلیدها تمام شد", "failure": "درج کامل نشد · متن در نوشتا است"}
			if s.Mode=="failure" && keys.retry {caption["failure"]="همان کادر · Alt + Shift + Z"}
            label(10, 225, caption[s.Mode])
		} else if s.Mode == "file" {
			label(40, 78, clock)
			label(126, 116, fmt.Sprintf("تبدیل فایل  %d٪", s.Percent))
			for j := 0; j < 8; j++ {
				a := float64(j) * math.Pi / 4
				color := uintptr(0x714523)
				if j == int(time.Now().UnixMilli()/125%8) {
					color = 0xff9944
				}
				box(uintptr(24+7*math.Cos(a)), uintptr(19+7*math.Sin(a)), 3, 3, 3, color)
			}
		} else {
			box(14, 15, 10, 10, 10, red)
			box(41, 11, 7, 12, 7, white)
			box(38, 20, 2, 5, 1, white)
			box(49, 20, 2, 5, 1, white)
			box(39, 24, 11, 2, 1, white)
			box(44, 25, 2, 4, 1, white)
			box(148, 17, 5, 7, 1, white)
			for j := uintptr(0); j < 6; j++ {
				box(153+j, 17-j, 1, 7+2*j, 0, white)
			}
			box(162, 16, 2, 9, 2, white)
			for c, m := range meters {
				for j, v := range m {
					box(uintptr(68+110*c+4*j), uintptr(19-v), 2, uintptr(2+2*v), 2, 0xbfbfbf)
				}
			}
			if s.Mode == "finish" {
				label(254, 82, "پردازش…")
			} else {
				label(254, 82, clock)
			}
			box(352, 6, 28, 28, 28, red)
			if s.Mode == "finish" || s.Job == clicked {
				label(352, 28, "…")
			} else {
				box(362, 16, 8, 8, 2, white)
			}
		}
		gd("BitBlt", target, 0, 0, width, 40, dc, 0, 0, 0xcc0020)
		gd("SelectObject", dc, old)
		gd("DeleteObject", bmp)
		gd("DeleteDC", dc)
	}
	anchors:=positions{}
    if readLocal("positions.json",&anchors)!=nil || anchors==nil {anchors=positions{}}
	var monitor uintptr
	refresh := func() {
		stateLock.Lock()
		s = state
		meters = peaks
		stateLock.Unlock()
		show := s.Hidden && s.Job != "" && s.Job != dismissed
		if !s.Hidden {
			dismissed = ""
		}
		if !show {
			if showing {
				ui("ShowWindow", win, 0)
			}
			showing = false
			return
		}
		size := uintptr(426)
		if s.Mode != "live" && s.Mode != "finish" {
			size = 280
		}
		if size != width || !showing {
			width = size
			if !showing { monitor=ui("MonitorFromWindow",ui("GetForegroundWindow"),2) }
			work:=monitorWork(monitor,area)
            x,y:=position(work,anchors.lookup(monitorID(monitor),work),int32(width))
			ui("SetWindowPos", win, ^uintptr(0), uintptr(x), uintptr(y), width, 40, 0x10)
			region := gd("CreateRoundRectRgn", 0, 0, width+1, 41, 40, 40)
			ui("SetWindowRgn", win, region, 1)
			ui("ShowWindow", win, 4)
			showing = true
		}
		ui("InvalidateRect", win, 0, 0)
	}
	tray, explorerRestart := createCompanion(win)
	defer tray.notify(2)
	
	var lastTip string
	proc := syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		if explorerRestart!=0 && m==explorerRestart {tray.update(0,lastTip);return 0}
		switch m {
		case trayEvent:
			if l==0x202 {showOwner(true)}
            if l==0x205 {trayMenu(win)}
			return 0
		case 0x21: // WM_MOUSEACTIVATE
			return 3 // MA_NOACTIVATE
		case 0x84:
			return 1
		case 0x113:
			if w == 2 {
				pollDictation()
				companionTick(&keys,tray,&lastTip)
				return 0
			}
			refresh()
			return 0
		case 0xf:
			paint()
			return 0
		case 0x14:
			return 1
		case 0x201:
			x := l & 0xffff
			if x >= width-38 && s.Mode != "file" {
				if s.Mode == "inserting" || (s.Dictating && (s.Mode == "live" || s.Mode == "finish")) {
					select {
					case commands <- 4:
						clicked = s.Job
					default:
					}
					return 0
				}
				dismissed = s.Job
				refresh()
				return 0
			}
			if (s.Mode == "file" && x >= width-38) || (s.Mode == "live" && x >= 348 && x < 384) {
				if s.Job != clicked {
					select {
					case commands <- 1:
						clicked = s.Job
					default:
					}
				}
				return 0
			}
			ui("ReleaseCapture")
			ui("SendMessageW", h, 0xA1, 2, 0)
			var bounds rect
			if ok,_,_:=user.NewProc("GetWindowRect").Call(h,uintptr(unsafe.Pointer(&bounds)));ok!=0 {
				monitor=ui("MonitorFromWindow",h,2)
				_ = anchors.save(monitorID(monitor),monitorWork(monitor,area),bounds)
			}
			return 0
		case 0x10:
			dismissed = s.Job
			refresh()
			return 0
		}
		return ui("CallWindowProcW", original, h, m, w, l)
	})
	original = ui("SetWindowLongPtrW", win, ^uintptr(3), proc)
	if original == 0 {
		return
	}
	ui("SetTimer", win, 1, 125, 0)
	initDictation()
	ui("SetTimer", win, 2, 40, 0)
	defer func() {
		if dictation.Enabled {
			ui("UnregisterHotKey", 0, dictation.id)
		}
	}()
	var msg message
	for int32(ui("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)) > 0 {
		if msg.msg==0x312 && msg.wp==91 && keys.escape {
			cancelCurrent()
			continue
		}
		if msg.msg==0x312 && msg.wp==92 && keys.retry {go retryInsertion();continue}
		if msg.msg == 0x312 && (msg.wp == 89 || msg.wp == 90) {
			if !cancelQueued {toggleDictation(msg.wp)}
			continue
		}
		ui("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		ui("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
}
