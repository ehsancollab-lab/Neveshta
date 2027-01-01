package main

import (
	"crypto/rand"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed app/*
var files embed.FS

// Serve embedded ASR data without archive filenames. Download managers
// can intercept even loopback .gz requests and return an empty response.
func serveASR(w http.ResponseWriter, path string) bool {
	var file string
	switch path {
	case "asr/acoustic":
		file = "app/fa.tzf.gz"
	case "asr/vad":
		file = "app/silero_vad.onnx.gz"
	default:
		return false
	}
	data, err := files.ReadFile(file)
	if err != nil {
		http.Error(w, "Missing embedded ASR data", http.StatusInternalServerError)
		return true
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(data)
	return true
}

// An explicit local QA launch substitutes only the dictation audio source.
// The HTTP caller cannot select a file. Never fall back to a live microphone
// on a fixture error. All downstream recognition and focus checks stay active.
func replayDictation(w http.ResponseWriter, r *http.Request, path string) {
	const block = 3200 // 50 ms, mono 16 kHz float32
	const limit = 60 * 20 * block
	f, err := os.Open(path)
	if err != nil {
		http.Error(w, "fixture missing", 400)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit || info.Size() < block || info.Size()%4 != 0 {
		http.Error(w, "invalid fixture", 400)
		return
	}
	pcm, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil || int64(len(pcm)) != info.Size() {
		http.Error(w, "fixture changed", 400)
		return
	}
	w.Header().Set("X-Source", "fixture")
	w.Header().Set("Content-Type", "application/octet-stream")
	// Flush all audio, padded with silence, then wait for the real stop key.
	pcm = append(pcm, make([]byte, block*10+(block-len(pcm)%block)%block)...)
	if _, err = w.Write(pcm); err != nil {
		return
	}
	w.(http.Flusher).Flush()
	select {
	case <-r.Context().Done():
	case <-time.After(90 * time.Second):
	}
}

func main() {
	root, _ := fs.Sub(files, "app")
	if len(os.Args) == 2 && os.Args[1] == "--extract" {
		if err := os.CopyFS("app", root); err != nil {
			panic(err)
		}
		return
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	b := make([]byte, 16)
	if _, err = rand.Read(b); err != nil {
		panic(err)
	}
	path := fmt.Sprintf("/%x/", b)
	host := l.Addr().String()
	url := "http://" + host + path
	handler := http.StripPrefix(path, http.FileServer(http.FS(root)))
	desktopKey := make([]byte,16)
	if _,err:=rand.Read(desktopKey);err!=nil {panic(err)}
	token:=fmt.Sprintf("%x",desktopKey)
	desktopURL:=url+"#desktop="+token
	if len(os.Args)==2 && os.Args[1]=="--tray" {desktopURL+="&tray=1"}
	timer := time.AfterFunc(180*time.Second, func() { showOwner(false);os.Exit(0) })
	srv := http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || !strings.HasPrefix(r.URL.Path, path) {
			http.NotFound(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == path+"closed" && r.Header.Get("Origin") == "http://"+host {
			showOwner(false)
			stateLock.Lock()
			state = State{}
			stateLock.Unlock()
			dictation.Lock()
			dictation.target = 0
			pendingRecovery = recovery{}
			dictation.Unlock()
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		if r.Method == "POST" && r.URL.Path == path+"state" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("X-Transcript") == "state" {
			update(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; script-src 'self' 'wasm-unsafe-eval'; worker-src 'self'; media-src blob:; font-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		if r.URL.Path == path+"history" && (r.Method == "GET" || (r.Method == "POST" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("X-Transcript") == "save")) {
			history(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == path+"listen" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("X-Transcript") == "record" {
			if r.URL.Query().Get("mic") == "1" {
				dictation.Lock()
				session := dictation.session
				dictation.Unlock()
				w.Header().Set("X-Dictation", fmt.Sprint(session))
			}
			if len(os.Args) == 3 && os.Args[1] == "--qa-dictation" && strings.HasSuffix(os.Args[2], ".f32le") && r.URL.Query().Get("mic") == "1" {
				replayDictation(w, r, os.Args[2])
			} else {
				capture(w, r)
			}
			return
		}
		if r.Method == "POST" && r.URL.Path == path+"voice/status" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("X-Transcript") == "voice" {
			voiceStatus(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == path+"voice/setup" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("X-Transcript") == "voice" {
			voiceSetup(w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == path+"voice" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("X-Transcript") == "voice" {
			voiceHandler(w, r)
			return
		}
		if r.Method == "POST" && r.Header.Get("Origin") == "http://"+host && r.Header.Get("X-Transcript") == "dictation" {
			switch r.URL.Path {
			case path + "dictation/minimize",path+"dictation/attach":
				if r.Header.Get("X-Desktop-Key")!=token || !bindOwner(r.Header.Get("X-Window-Marker"),r.URL.Path==path+"dictation/minimize") { w.WriteHeader(409);return }
				w.WriteHeader(204)
				return
			case path+"dictation/writing":
                writingSettings(w,r)
                return
            case path+"dictation/audio":
                audioSettings(w,r)
                return
            case path + "dictation/settings":
				dictationSettings(w, r)
				return
			case path + "dictation/cancel":
				dictationCancel(w, r)
				return
			case path + "dictation/insert":
				dictationInsert(w, r)
				return
			}
		}
		if r.Method != "GET" {
			http.NotFound(w, r)
			return
		}
		if serveASR(w, strings.TrimPrefix(r.URL.Path, path)) {
			return
		}
		if r.URL.Path == path+"alive" {
			w.Header().Set("Content-Type", "application/octet-stream")
			ticker := time.NewTicker(25 * time.Second)
			defer ticker.Stop()
			for {
				timer.Reset(180 * time.Second)
				if _, err := w.Write([]byte{0}); err != nil {
					return
				}
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
					return
				case cmd := <-commands:
					if _, err := w.Write([]byte{cmd}); err != nil {
						return
					}
				case <-ticker.C:
				}
			}

		}
		if strings.HasSuffix(r.URL.Path, ".svg") {
			w.Header().Set("Content-Type", "image/svg+xml")
		}
		if strings.HasSuffix(r.URL.Path, ".js") {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		}
		handler.ServeHTTP(w, r)
	})}
	go widget()
	go srv.Serve(l)
	for _, browser := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
		for _, key := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			dir := os.Getenv(key)
			if dir == "" {
				continue
			}
			if exec.Command(filepath.Join(dir, browser), "--app="+desktopURL, "--disable-backgrounding-occluded-windows", "--disable-renderer-backgrounding", "--window-size=1360,880").Start() == nil {
				select {}
			}
		}
	}
	if exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url).Start() == nil {
		select {}
	}
}
