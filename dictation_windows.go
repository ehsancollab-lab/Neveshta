package main

import (
 "encoding/json"
 "net/http"
 "sync"
 "time"
 "unicode/utf16"
 "unsafe"
)

var dictation struct {
 sync.Mutex
 enabled bool
 registered bool
 typing bool
 target uintptr
 pid uint32
}
func dictationSettings(w http.ResponseWriter,r *http.Request) {
 var req struct{Enabled bool}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,1024)).Decode(&req)!=nil {http.Error(w,"Invalid input",400);return}
 dictation.Lock();defer dictation.Unlock()
 if req.Enabled && !dictation.registered {http.Error(w,"Hotkey unavailable",409);return}
 dictation.enabled=req.Enabled
 if !req.Enabled {dictation.target=0}
 w.WriteHeader(204)
}
func toggleDictation() {
 dictation.Lock();defer dictation.Unlock()
 if !dictation.enabled||dictation.typing{return}
 if dictation.target!=0 {
  select{case commands<-3:default:};return
 }
 if snapshot().Job!="" {return}
 target:=ui("GetForegroundWindow")
 if target==0{return}
 var pid uint32
 ui("GetWindowThreadProcessId",target,uintptr(unsafe.Pointer(&pid)))
 if pid==0{return}
 select{case commands<-2:dictation.target=target;dictation.pid=pid;default:}
}
func dictationCancel(w http.ResponseWriter,r *http.Request) {
 dictation.Lock();dictation.target=0;dictation.Unlock();w.WriteHeader(204)
}
// Send keyboard Unicode events only to the same foreground window that
// initiated the hotkey. Never use clipboard, never press Enter, never refocus.
func dictationInsert(w http.ResponseWriter,r *http.Request) {
 var req struct{Text string}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,50000)).Decode(&req)!=nil {http.Error(w,"Invalid text",400);return}
 dictation.Lock()
 target,pid,enabled:=dictation.target,dictation.pid,dictation.enabled
 dictation.target=0
 dictation.typing=true
 dictation.Unlock()
 defer func(){dictation.Lock();dictation.typing=false;dictation.Unlock()}()
 var nowPID uint32
 ui("GetWindowThreadProcessId",target,uintptr(unsafe.Pointer(&nowPID)))
 if target==0||!enabled||ui("GetForegroundWindow")!=target||pid!=nowPID {http.Error(w,"Focus changed; copy the transcript manually",409);return}
 units:=utf16.Encode([]rune(req.Text))
 if len(units)==0||len(units)>10000 {http.Error(w,"Invalid text",400);return}
 // INPUT on Windows x64: DWORD type, padding, 32 byte union.
 type keyboardInput struct{Type uint32; Pad uint32; VK,Scan uint16; Flags,Time uint32; Pad2 uint32; Extra uintptr; Tail uint64}
 if unsafe.Sizeof(keyboardInput{})!=40 {http.Error(w,"Unsupported architecture",500);return}
 focused:=func()bool{return ui("GetForegroundWindow")==target}
 send:=func(units []uint16)bool{
  events:=make([]keyboardInput,0,len(units)*2)
  for _,c:=range units{events=append(events,keyboardInput{Type:1,Scan:c,Flags:4},keyboardInput{Type:1,Scan:c,Flags:6})}
  return ui("SendInput",uintptr(len(events)),uintptr(unsafe.Pointer(&events[0])),unsafe.Sizeof(events[0]))==uintptr(len(events))
 }
 switch typeText(req.Text,focused,send,func(){time.Sleep(5*time.Millisecond)}) {
 case errFocusChanged: http.Error(w,"Focus changed; the text may be partially inserted",409);return
 case errInputBlocked: http.Error(w,"Windows blocked or partially inserted text; check your document",409);return
 }
 w.WriteHeader(204)
}
func registerDictationHotkey() bool{ ok:=ui("RegisterHotKey",0,89,0x4000|2|4,0x20)!=0;dictation.Lock();dictation.registered=ok;dictation.Unlock();return ok }
func unregisterDictationHotkey(){ui("UnregisterHotKey",0,89)}
