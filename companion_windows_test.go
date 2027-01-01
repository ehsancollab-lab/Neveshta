package main

import (
    "runtime"
    "fmt"
    "os"
    "testing"
    "time"
    "unsafe"
)

func TestTrayLayout(t *testing.T) {
    if unsafe.Sizeof(trayData{})!=952 {t.Fatal("unexpected NOTIFYICONDATAW V2 layout",unsafe.Sizeof(trayData{}))}
}

func TestRecoveryScope(t *testing.T) {
    now:=time.Now()
    r:=recovery{"سلام",11,12,13,now.Add(time.Minute)}
    if !r.matches(now,11,12,13) {t.Fatal("missing valid destination")}
    if r.matches(now,10,12,13)||r.matches(now,11,10,13)||r.matches(now,11,12,10)||
       r.matches(r.until,11,12,13)||(recovery{}).live(now){t.Fatal("unsafe recovery")}
}

func TestOverlayPlacement(t *testing.T) {
    area:=rect{-1920,-80,0,1000}
    x,y:=position(area,rect{},426)
    if x!=-448 || y!=938 {t.Fatal(x,y)}
    x,y=position(area,rect{right:-1900,top:1200},280)
    if x!=-1920 || y!=960 {t.Fatal(x,y)}
    x,y=position(area,rect{right:-400,top:-240},280)
    if x!=-680 || y != -80 {t.Fatal(x,y)}
}

func TestTrayNativeWindowLifecycle(t *testing.T) {
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    marker:=fmt.Sprintf("NVH-%032x",os.Getpid())
    if !validMarker(marker)||validMarker("NVH-")||validMarker(marker[:35]+"!"){t.Fatal("marker validation")}
    class,title:=str("STATIC"),str(marker)
    h,_,err:=user.NewProc("CreateWindowExW").Call(0x08000080,uintptr(unsafe.Pointer(class)),uintptr(unsafe.Pointer(title)),0x90000000,0,0,8,8,0,0,0,0)
    if h==0 {t.Fatal(err)}
    defer ui("DestroyWindow",h)
    defer trayReady.Store(false)
    trayReady.Store(false)
    if bindOwner(marker,true){t.Fatal("hidden without a tray")}
    trayReady.Store(true)
    if !bindOwner(marker,false) || !ownerValid() {t.Fatal("cannot bind test window")}
    if !bindOwner(marker,true) {t.Fatal("cannot hide test window")}
    checkVisible:=func(want bool){
        t.Helper()
        deadline:=time.Now().Add(time.Second)
        for (ui("IsWindowVisible",h)!=0)!=want {
            if time.Now().After(deadline){t.Fatalf("expected visible=%t",want)}
            var msg message
            if ui("PeekMessageW",uintptr(unsafe.Pointer(&msg)),h,0,0,1)!=0 {
                ui("DispatchMessageW",uintptr(unsafe.Pointer(&msg)))
            }
            time.Sleep(time.Millisecond)
        }
    }
    checkVisible(false)
    showOwner(false)
    checkVisible(true)
    user.NewProc("RemovePropW").Call(h,uintptr(unsafe.Pointer(title)))
    if ownerValid(){t.Fatal("stale handle accepted")}
}

func TestPreferencesRoundTrip(t *testing.T) {
    t.Setenv("LocalAppData", t.TempDir())
    a:=positions{}
    if err:=a.save("display2",rect{left:-1900,top:40},rect{right:-320,top:140});err!=nil{t.Fatal(err)}
    var restored positions
    if err:=readLocal("positions.json",&restored);err!=nil{t.Fatal(err)}
    if got:=restored.lookup("display2",rect{left:10,top:5});got.right!=1590 || got.top!=105{t.Fatal(got)}
    if restored.lookup("other",rect{})!=(rect{}){t.Fatal("position leaked to another display")}
    opts:=audioOptions{"mic-id",true}
    if err:=storeLocal("audio.json",opts);err!=nil{t.Fatal(err)}
    var got audioOptions
    if err:=readLocal("audio.json",&got);err!=nil || got!=opts{t.Fatal(err,got)}
}
