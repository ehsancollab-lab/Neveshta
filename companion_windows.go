package main

import (
    "context"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "sync"
    "sync/atomic"
    "syscall"
    "time"
    "unsafe"
)

// NOTIFYICONDATAW V2 (through dwInfoFlags), Windows x64.
type trayData struct {
    Size uint32
    Window uintptr
    ID, Flags, Message uint32
    Icon uintptr
    Tip [128]uint16
    State, Mask uint32
    Info [256]uint16
    Timeout uint32
    Title [64]uint16
    InfoFlags uint32
}
const trayEvent = 0x8000 + 74
var shellNotify = syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"),"System32","shell32.dll")).NewProc("Shell_NotifyIconW")
var trayReady atomic.Bool
var owner struct {
    sync.Mutex
    hwnd uintptr
    pid uint32
    tag *uint16
    hidden bool
}

func (d *trayData) notify(action uintptr) bool {
    n,_,_:=shellNotify.Call(action,uintptr(unsafe.Pointer(d)))
    return n!=0
}
func (d *trayData) update(action uintptr,tip string) {
    d.Tip=[128]uint16{}
    copy(d.Tip[:],syscall.StringToUTF16(tip))
    ok:=d.notify(action)
    if !ok && action==1 { ok=d.notify(0) }
    trayReady.Store(ok)
    if !ok {showOwner(false)}
}

// A window property disappears on HWND destruction, even if Chromium
// reuses both the HWND and the browser process for a different window.
func ownerValid() bool {
    if owner.hwnd==0 || owner.tag==nil || windowPID(owner.hwnd)!=owner.pid {return false}
    v,_,_:=user.NewProc("GetPropW").Call(owner.hwnd,uintptr(unsafe.Pointer(owner.tag)))
    return v==uintptr(os.Getpid())
}
func showOwner(activate bool) {
    owner.Lock()
    defer owner.Unlock()
    if (!activate && !owner.hidden) || !ownerValid(){return}
    cmd:=uintptr(8) // SW_SHOWNA on shell failure or server shutdown
    if activate {cmd=9}
    if ui("ShowWindowAsync",owner.hwnd,cmd)!=0 {owner.hidden=false}
    if activate {ui("SetForegroundWindow",owner.hwnd)}
}

func validMarker(s string) bool {
    if len(s)!=36 || !strings.HasPrefix(s,"NVH-"){return false}
    for _,c:=range s[4:] {
        if !(c>='0' && c<='9' || c>='a' && c<='f'){return false}
    }
    return true
}

// Only the dedicated --app launch receives the desktop capability.
// A temporary exact title identifies that window without activating it.
func bindOwner(marker string, hide bool) bool {
    if !validMarker(marker) || !trayReady.Load(){return false}
    tag:=str(marker)
    defer runtime.KeepAlive(tag)
    h,_,_:=user.NewProc("FindWindowW").Call(0,uintptr(unsafe.Pointer(tag)))
    if h==0 {
        // Some browsers append the product name to the app title.
        h=ui("GetForegroundWindow")
        if h==0{return false}
        var title [256]uint16
        user.NewProc("GetWindowTextW").Call(h,uintptr(unsafe.Pointer(&title[0])),uintptr(len(title)))
        if !strings.HasPrefix(syscall.UTF16ToString(title[:]),marker+" "){return false}
    }
    if ui("IsWindowVisible",h)==0{return false}
    pid:=windowPID(h)
    if pid==0{return false}
    owner.Lock()
    defer owner.Unlock()
    if ownerValid() {
        if owner.hwnd!=h || owner.pid!=pid{return false}
    } else {
        ok,_,_:=user.NewProc("SetPropW").Call(h,uintptr(unsafe.Pointer(tag)),uintptr(os.Getpid()))
        if ok==0{return false}
        owner.hwnd,owner.pid,owner.tag=h,pid,tag
    }
    if !hide{return true}
    if !trayReady.Load() || !ownerValid() {return false}
    owner.hidden=ui("ShowWindowAsync",h,0)!=0
    return owner.hidden
}

func trayMenu(win uintptr) {
    menu:=ui("CreatePopupMenu")
    if menu==0{return}
    defer ui("DestroyMenu",menu)
    add:=func(id uintptr,label string) {
        name:=str(label)
        user.NewProc("AppendMenuW").Call(menu,0,id,uintptr(unsafe.Pointer(name)))
    }
    add(1,"نمایش نوشتا")
    s:=snapshot()
    if s.Dictating && s.Mode=="live" {add(2,"لغو دیکته")}
    var point struct{X,Y int32}
    user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&point)))
    ui("SetForegroundWindow",win)
    id:=ui("TrackPopupMenu",menu,0x100|0x2|0x8000,uintptr(point.X),uintptr(point.Y),0,win,0)
    ui("PostMessageW",win,0,0,0)
    switch id {
    case 1: showOwner(true)
    case 2:
        if now:=snapshot(); now.Job==s.Job && now.Dictating && now.Mode=="live" {cancelCurrent()}
    }
}
func cancelCurrent() {
    dictation.Lock()
    defer dictation.Unlock()
    if dictation.target==0{return}
    dictation.lost=true
    dictation.stopping=true
    // Keep cancellation ordered behind the start event. Never dispatch
    // a delayed cancel into the next recording.
    select {
    case commands<-4: dictation.target=0
    default: cancelQueued=true
    }
}
var cancelQueued bool // widget thread only

func createCompanion(win uintptr) (*trayData,uintptr) {
    key:=str("TaskbarCreated")
    msg:=ui("RegisterWindowMessageW",uintptr(unsafe.Pointer(key)))
    runtime.KeepAlive(key)
    exe,_:=os.Executable()
    iconPath:=str(filepath.Join(filepath.Dir(exe),"neveshta.ico"))
    icon:=ui("LoadImageW",0,uintptr(unsafe.Pointer(iconPath)),1,16,16,0x10)
    runtime.KeepAlive(iconPath)
    if icon==0{icon=ui("LoadIconW",0,32512)}
    d:=&trayData{Window:win,ID:1,Flags:7,Message:trayEvent,Icon:icon}
    d.Size=uint32(unsafe.Sizeof(*d))
    d.update(0,"نوشتا")
    return d,msg
}

// The widget thread owns every registration. Never reserve Escape at idle.
type companionKeys struct{ escape,retry bool }
func (keys *companionKeys) syncKeys(recording,waiting bool) {
    set:=func(on bool,current *bool,id,mods,key uintptr){
        if on==*current{return}
        if on {
            *current=ui("RegisterHotKey",0,id,0x4000|mods,key)!=0
        } else {
            ui("UnregisterHotKey",0,id)
            *current=false
        }
    }
    set(recording,&keys.escape,91,0,27)
    set(waiting,&keys.retry,92,5,90)
}

type recovery struct {
    text string
    window, child uintptr
    pid uint32
    until time.Time
}
// Protected by dictation.Mutex. No disk copy, clipboard, or automatic retry.
var pendingRecovery recovery
func (r recovery) live(now time.Time)bool{
    return r.text!="" && now.Before(r.until)
}
func (r recovery) matches(now time.Time,window,child uintptr,pid uint32)bool{
    return r.live(now) && window!=0 && child!=0 && pid!=0 &&
        window==r.window && child==r.child && pid==r.pid
}
func companionTick(keys *companionKeys,d *trayData,last *string) {
    dictation.Lock()
    if cancelQueued {
        if dictation.target==0 {cancelQueued=false} else {
            select {case commands<-4:dictation.target=0;cancelQueued=false;default:}
        }
    }
    if !pendingRecovery.live(time.Now()) || !dictation.Enabled {pendingRecovery=recovery{}}
    waiting:=pendingRecovery.text!="" && !dictation.typing
    recording:=dictation.target!=0
    enabled:=dictation.Enabled
    dictation.Unlock()
    keys.syncKeys(recording,waiting)
    tip:="نوشتا"
    switch {
    case recording && keys.escape: tip+=" · لغو ضبط با Esc"
    case waiting && keys.retry: tip+=" · درج دوباره در همان کادر با Alt + Shift + Z"
    case enabled: tip+=" · تایپ صوتی روشن"
    }
    if tip!=*last {d.update(1,tip); *last=tip}
}

func retryInsertion() {
    dictation.Lock()
    r:=pendingRecovery
    h:=ui("GetForegroundWindow")
    if !dictation.Enabled || dictation.typing || dictation.target!=0 ||
        !r.matches(time.Now(),h,focusedChild(h),windowPID(h)) {
        dictation.Unlock()
        return
    }
    p:=dictation.preferences
    p.Key=90
    dictation.typing=true
    pendingRecovery=recovery{}
    dictation.Unlock()
    defer func(){dictation.Lock();dictation.typing=false;dictation.Unlock()}()
    reason:=deliverText(context.Background(),r.text,h,r.child,r.pid,p,0,false)
    if reason!="" && reason!="partial" && reason!="blocked" {
        dictation.Lock()
        if dictation.Enabled && r.live(time.Now()){pendingRecovery=r}
        dictation.Unlock()
    }
}

// Store the last drag position per monitor relative to the work area. Keep the
// right edge anchored when switching from the recorder to the status bar.
type monitorInfo struct {
    Size uint32
    Bounds, Work rect
    Flags uint32
}
func monitorWork(m uintptr,fallback rect)rect {
    var info monitorInfo
    info.Size=uint32(unsafe.Sizeof(info))
    ok,_,_:=user.NewProc("GetMonitorInfoW").Call(m,uintptr(unsafe.Pointer(&info)))
    if ok==0{return fallback}
    return info.Work
}
func position(area,anchor rect,width int32)(int32,int32){
    if anchor==(rect{}){anchor=rect{right:area.right-22,top:area.bottom-62}}
    x:=max(area.left,min(anchor.right-width,area.right-width))
    y:=max(area.top,min(anchor.top,area.bottom-40))
    return x,y
}
