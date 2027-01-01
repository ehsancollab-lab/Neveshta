package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "path/filepath"
    "runtime"
    "sync"
    "syscall"
    "unsafe"
)

type audioOptions struct {
    Device string
    Cues bool
}
type micChoice struct{ ID, Name string }
var prefsLock sync.Mutex

func storeLocal(name string, value any) error {
    prefsLock.Lock()
    defer prefsLock.Unlock()
    root,err:=os.UserCacheDir()
    if err!=nil{return err}
    dir:=filepath.Join(root,"Neveshta")
    if err=os.MkdirAll(dir,0700);err!=nil{return err}
    f,err:=os.CreateTemp(dir,"config-")
    if err!=nil{return err}
    defer os.Remove(f.Name())
    err=json.NewEncoder(f).Encode(value)
    if closeErr:=f.Close();err==nil{err=closeErr}
    if err!=nil{return err}
    return os.Rename(f.Name(),filepath.Join(dir,name))
}
func readLocal(name string, value any) error {
    prefsLock.Lock()
    defer prefsLock.Unlock()
    dir,err:=os.UserCacheDir()
    if err!=nil{return err}
    data,err:=os.ReadFile(filepath.Join(dir,"Neveshta",name))
    if os.IsNotExist(err){return nil}
    if err!=nil{return err}
    return json.Unmarshal(data,value)
}
func wideText(p *uint16)string{
    if p==nil{return ""}
    size,_,_:=syscall.NewLazyDLL("kernel32.dll").NewProc("lstrlenW").Call(uintptr(unsafe.Pointer(p)))
    if size==0 || size>4096{return ""}
    return syscall.UTF16ToString(unsafe.Slice(p,int(size)))
}
func endpointName(d *obj)string{
    var props *obj
    if !d.call(4,0,uintptr(unsafe.Pointer(&props))) || props==nil{return ""}
    defer props.drop()
    key:=struct{ Fmt guid; PID uint32 }{guid{0xa45c254e,0xdf1c,0x4efd,[8]byte{0x80,0x20,0x67,0xd1,0x46,0xa8,0x50,0xe0}},14}
    var v struct{Kind uint16; Pad [6]byte; Text *uint16; Extra uintptr}
    if !props.call(5,uintptr(unsafe.Pointer(&key)),uintptr(unsafe.Pointer(&v))){return ""}
    defer ole.NewProc("PropVariantClear").Call(uintptr(unsafe.Pointer(&v)))
    if v.Kind!=31{return ""}
    return wideText(v.Text)
}
// Only enumerate active capture endpoints. Never accept a loopback device ID.
func microphones(e *obj, wanted string)([]micChoice,*obj){
    choices:=[]micChoice{}
    var collection *obj
    if !e.call(3,1,1,uintptr(unsafe.Pointer(&collection))) || collection==nil{return choices,nil}
    defer collection.drop()
    var count uint32
    if !collection.call(3,uintptr(unsafe.Pointer(&count))){return choices,nil}
    for i:=uint32(0);i<count;i++ {
        var d *obj
        if !collection.call(4,uintptr(i),uintptr(unsafe.Pointer(&d)))||d==nil{continue}
        var id *uint16
        if d.call(5,uintptr(unsafe.Pointer(&id))) && id!=nil {
            name:=wideText(id)
            ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(id)))
            if name!="" && name==wanted{return choices,d}
            if name!="" && wanted=="" {
                label:=endpointName(d)
                if label==""{label=fmt.Sprintf("میکروفون %d",i+1)}
                choices=append(choices,micChoice{name,label})
            }
        }
        d.drop()
    }
    return choices,nil
}
func audioSettings(w http.ResponseWriter,r *http.Request){
    var req struct{Read bool; audioOptions}
    if json.NewDecoder(http.MaxBytesReader(w,r.Body,8192)).Decode(&req)!=nil {http.Error(w,"invalid",400);return}
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    hr,_,_:=ole.NewProc("CoInitializeEx").Call(0,0)
    if int32(hr)<0{w.WriteHeader(503);return}
    defer ole.NewProc("CoUninitialize").Call()
    var e *obj
    hr,_,_=ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)),0,23,uintptr(unsafe.Pointer(&enum)),uintptr(unsafe.Pointer(&e)))
    if int32(hr)<0 || e==nil{w.WriteHeader(503);return}
    defer e.drop()
    if req.Read {
        list,_:=microphones(e,"")
        var saved audioOptions
        if readLocal("audio.json",&saved)!=nil{w.WriteHeader(500);return}
        w.Header().Set("Content-Type","application/json")
        json.NewEncoder(w).Encode(struct{Options audioOptions; Devices []micChoice}{saved,list})
        return
    }
    if req.Device!="" {
        _,dev:=microphones(e,req.Device)
        if dev==nil{w.WriteHeader(409);return}
        dev.drop()
    }
    if storeLocal("audio.json",req.audioOptions)!=nil{w.WriteHeader(500);return}
    w.WriteHeader(204)
}

type anchor struct {Right,Top int32}
type positions map[string]anchor
func monitorID(m uintptr)string{
    var info struct{ monitorInfo; Device [32]uint16 }
    info.Size=uint32(unsafe.Sizeof(info))
    ok,_,_:=user.NewProc("GetMonitorInfoW").Call(m,uintptr(unsafe.Pointer(&info)))
    if ok==0{return ""}
    return syscall.UTF16ToString(info.Device[:])
}
func (a positions) lookup(id string,area rect)rect{
    if v,ok:=a[id];ok && id!="" {return rect{right:area.left+v.Right,top:area.top+v.Top}}
    return rect{}
}
func (a positions) save(id string,area,bounds rect) error{
    if id==""{return nil}
    a[id]=anchor{bounds.right-area.left,bounds.top-area.top}
    return storeLocal("positions.json",a)
}
