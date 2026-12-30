package main

import (
 "context"
 "encoding/json"
 "encoding/base64"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "time"
 "syscall"
)

var voiceSlots = make(chan struct{},1)

// CPU Studio narration can take longer than five minutes even for a short paragraph.
func speechTimeout(model string) time.Duration {
 if model=="studio" {return 30*time.Minute}
 return 5*time.Minute
}

func voiceHandler(w http.ResponseWriter, r *http.Request) {
 select {case voiceSlots<-struct{}{}: defer func(){<-voiceSlots}();default:http.Error(w,"Speech engine busy",429);return}
 var request struct {
  Text string `json:"text"`
  Model string `json:"model"`
  Voice string `json:"voice"`
  Speed float64 `json:"speed"`
  Emotion float64 `json:"emotion"`
  Reference string `json:"reference"`
 Format string `json:"format"`
 Consent bool `json:"consent"`
 }
 if err := json.NewDecoder(http.MaxBytesReader(w,r.Body,15000000)).Decode(&request); err != nil {
  http.Error(w,"Invalid input",400); return
 }
 if request.Model!="fast" && request.Model!="studio" {http.Error(w,"Unknown model",400);return}
 if len(request.Text)==0 || len(request.Text)>40000 {http.Error(w,"Invalid text length",400);return}
 if request.Model=="studio" && (!request.Consent || request.Reference=="") {http.Error(w,"A consented reference WAV is required",400);return}
 dir,err:=os.Executable();if err!=nil {http.Error(w,"Cannot locate install",500);return}
 script:=filepath.Join(filepath.Dir(dir),"voice","voice.py")
 python:=filepath.Join(os.Getenv("LOCALAPPDATA"),"NeveshtaVoice",request.Model,"Scripts","python.exe")
 gpu:=false
 if request.Model=="studio" {
  cuda:=filepath.Join(os.Getenv("LOCALAPPDATA"),"NeveshtaVoice","studio-cuda","Scripts","python.exe")
  if _,err=os.Stat(cuda);err==nil {python,gpu=cuda,true}
 }
 if _,err=os.Stat(python);err!=nil {http.Error(w,"Install the selected model using voice/setup.ps1 first",503);return}
 temp,err:=os.MkdirTemp("","neveshta-voice-");if err!=nil {http.Error(w,"Cannot create temp directory",500);return};defer os.RemoveAll(temp)
 if request.Format=="" {request.Format="wav"}
 if request.Format!="wav" && request.Format!="mp3" {http.Error(w,"Invalid format",400);return}
 textPath:=filepath.Join(temp,"text.txt");output:=filepath.Join(temp,"speech."+request.Format)
 if err=os.WriteFile(textPath,[]byte(request.Text),0600);err!=nil {http.Error(w,"Cannot stage text",500);return}
 ctx,cancel:=context.WithTimeout(r.Context(),speechTimeout(request.Model));defer cancel()
 args:=[]string{script,"tts","--model",request.Model,"--voice",request.Voice,"--speed",fmt.Sprint(request.Speed),"--text-file",textPath,"--output",output}
 if request.Model=="studio" {
  decoded,err:=base64.StdEncoding.DecodeString(request.Reference)
  if err!=nil || len(decoded)>10000000 {http.Error(w,"Invalid WAV reference",400);return}
  ref:=filepath.Join(temp,"reference.wav")
  if err=os.WriteFile(ref,decoded,0600);err!=nil {http.Error(w,"Cannot stage reference",500);return}
  args=append(args,"--reference",ref,"--consent","--emotion",fmt.Sprint(request.Emotion))
 }
 err=exec.CommandContext(ctx,python,args...).Run()
 // A busy or small GPU can run out of memory; the same environment also runs on the CPU.
 if err!=nil && gpu && ctx.Err()==nil {err=exec.CommandContext(ctx,python,append(args,"--device","cpu")...).Run()}
 if err!=nil {http.Error(w,"Speech generation failed; check model installation",500);return}
 f,err:=os.Open(output);if err!=nil {http.Error(w,"Output unavailable",500);return};defer f.Close()
 if request.Format=="mp3" {w.Header().Set("Content-Type","audio/mpeg")} else {w.Header().Set("Content-Type","audio/wav")};w.Header().Set("Cache-Control","no-store");io.Copy(w,f)
}

func voiceSetup(w http.ResponseWriter,r *http.Request) {
 var request struct{Model string}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,1024)).Decode(&request)!=nil || (request.Model!="fast"&&request.Model!="studio"){http.Error(w,"Invalid model",400);return}
 exe,err:=os.Executable();if err!=nil{http.Error(w,"Install path unavailable",500);return}
 script:=filepath.Join(filepath.Dir(exe),"voice","setup.ps1")
 if _,err=os.Stat(script);err!=nil{http.Error(w,"Setup script unavailable",500);return}
 cmd:=exec.Command(filepath.Join(os.Getenv("SystemRoot"),"System32","WindowsPowerShell","v1.0","powershell.exe"),"-NoProfile","-NoExit","-File",script,request.Model)
 cmd.SysProcAttr=&syscall.SysProcAttr{CreationFlags:0x10}
 if err=cmd.Start();err!=nil{http.Error(w,"Cannot start model setup",500);return};go cmd.Wait()
 w.WriteHeader(204)
}
