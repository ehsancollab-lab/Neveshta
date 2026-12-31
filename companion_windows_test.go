package main

import (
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
