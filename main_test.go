package main

import (
    "os"
    "encoding/json"
	"bytes"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEmbeddedSpeechData(t *testing.T) {
	ui, err := files.ReadFile("app/ui.js")
	if err != nil {
		t.Fatal(err)
	}
	for route, file := range map[string]string{
		"asr/vad":      "silero_vad.onnx.gz",
		"asr/acoustic": "fa.tzf.gz",
	} {
		data, err := files.ReadFile("app/" + file)
		if err != nil || len(data) == 0 {
			t.Fatalf("restore assets before testing %s", file)
		}
		w := httptest.NewRecorder()
		if !serveASR(w, route) || w.Code != 200 || !bytes.Equal(data, w.Body.Bytes()) {
			t.Fatalf("incorrect embedded asset at %s", route)
		}
		if w.Header().Get("Content-Disposition") != "inline" || w.Header().Get("Content-Type") != "application/octet-stream" {
			t.Fatalf("unexpected download headers for %s", route)
		}
		if !bytes.Contains(ui, []byte(`read("`+route+`")`)) || bytes.Contains(ui, []byte(file)) {
			t.Fatalf("UI must fetch %s without an archive filename", route)
		}
	}
	if serveASR(httptest.NewRecorder(), "asr/unknown") {
		t.Fatal("unexpected route")
	}
}

func TestStudioBudget(t *testing.T) {
	if speechTimeout("studio") != 30*time.Minute || speechTimeout("fast") != 5*time.Minute {
		t.Fatal("unexpected speech deadline")
	}
}

func TestShortcutPreferences(t *testing.T) {
 p:=preferences{Mods:6,Key:32,Delay:20}
 if !p.valid(){t.Fatal("default rejected")}
 for _,key:=range []int{0,13,16,27,91,123,255}{
  p.Key=key
  if p.valid(){t.Fatalf("invalid key %d",key)}
 }
 p.Key=112
 for _,mods:=range []int{0,4,8,-1}{
  p.Mods=mods
  if p.valid(){t.Fatalf("invalid modifier %d",mods)}
 }
 p.Mods=3
 p.Delay=0
 if p.valid(){t.Fatal("unpaced typing allowed")}
}

func TestRememberIsOptIn(t *testing.T) {
 t.Setenv("LocalAppData",t.TempDir())
 for _,remember:=range []bool{false,true}{
  p:=preferences{Enabled:true,Mods:3,Key:65,Delay:30,Remember:remember,Hold:true}
  if err:=savePreferences(p);err!=nil{t.Fatal(err)}
  data,err:=os.ReadFile(configPath())
  var got preferences
  p.Enabled=remember
  if err!=nil || json.Unmarshal(data,&got)!=nil || got!=p{t.Fatal("incorrect saved settings",got,err)}
 }
}
