package main

import (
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
