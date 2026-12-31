package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf16"
	"unsafe"
)

type preferences struct {
	Enabled, Hold, Remember, Overlay bool
	Mods, Key, Delay                 int
}

func (p preferences) valid() bool {
	return p.Mods >= 1 && p.Mods <= 7 && (p.Mods&3) != 0 &&
		(p.Key == 32 || p.Key >= 48 && p.Key <= 57 || p.Key >= 65 && p.Key <= 90 || p.Key >= 112 && p.Key <= 122) &&
		(p.Delay == 20 || p.Delay == 30 || p.Delay == 40)
}

type change struct {
	P    preferences
	Done chan string
}

var changes = make(chan change)
var dictation struct {
	sync.Mutex
	preferences
	typing, stopping bool
	target, child    uintptr
	verified, lost   bool
	pid              uint32
	id               uintptr
}

func configPath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Neveshta", "dictation.json")
}

func savePreferences(p preferences) error {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	p.Enabled = p.Enabled && p.Remember
	data, _ := json.Marshal(p)
	if err := os.WriteFile(path+".tmp", data, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// Called only on the widget's locked OS thread. Reserve a replacement
// before releasing the old shortcut so conflicts never lose the old binding.
func applyPreferences(p preferences, persist bool) string {
	dictation.Lock()
	defer dictation.Unlock()
	if !p.valid() {
		return "invalid"
	}
	if dictation.target != 0 || dictation.typing {
		return "busy"
	}
	old := dictation.preferences
	replace := p.Enabled && (!old.Enabled || old.Mods != p.Mods || old.Key != p.Key)
	id := uintptr(89)
	if dictation.id == 89 {
		id = 90
	}
	probe := persist && !p.Enabled && (!old.Enabled || old.Mods != p.Mods || old.Key != p.Key)
	if (replace || probe) && ui("RegisterHotKey", 0, id, uintptr(p.Mods)|0x4000, uintptr(p.Key)) == 0 {
		return "conflict"
	}
	if probe {
		ui("UnregisterHotKey", 0, id)
	}
	if persist && savePreferences(p) != nil {
		if replace {
			ui("UnregisterHotKey", 0, id)
		}
		return "storage"
	}
	if old.Enabled && (replace || !p.Enabled) {
		ui("UnregisterHotKey", 0, dictation.id)
	}
	if replace {
		dictation.id = id
	}
	startupError = ""
	pendingRecovery = recovery{}
	dictation.preferences = p
	return ""
}

var initialized = make(chan struct{})
var startupError string

func initDictation() {
	go watchFocus()
	p := preferences{Mods: 6, Key: 32, Delay: 20, Overlay: true}
	var saved preferences
	if b, err := os.ReadFile(configPath()); err == nil && json.Unmarshal(b, &saved) == nil && saved.valid() {
		p = saved
		p.Enabled = p.Enabled && p.Remember
	}
	startupError = applyPreferences(p, false)
	if startupError != "" {
		warning := startupError
		p.Enabled = false
		applyPreferences(p, false)
		startupError = warning
	}
	close(initialized)
}

func dictationSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Read bool
		preferences
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil {
		http.Error(w, "invalid", 400)
		return
	}
	select {
	case <-initialized:
	case <-time.After(3 * time.Second):
		http.Error(w, "unavailable", 503)
		return
	}
	if req.Read {
		dictation.Lock()
		defer dictation.Unlock()
		json.NewEncoder(w).Encode(struct {
			preferences
			Warning string
		}{dictation.preferences, startupError})
		return
	}
	c := change{req.preferences, make(chan string, 1)}
	select {
	case changes <- c:
	case <-time.After(3 * time.Second):
		http.Error(w, "unavailable", 503)
		return
	}
	select {
	case reason := <-c.Done:
		if reason != "" {
			http.Error(w, reason, 409)
			return
		}
	case <-time.After(5 * time.Second):
		http.Error(w, "unavailable", 503)
		return
	}
	w.WriteHeader(204)
}

func keyDown(k int) bool { return ui("GetAsyncKeyState", uintptr(k))&0x8000 != 0 }
func modifiersDown() bool {
	for _, k := range []int{16, 17, 18, 91, 92} {
		if keyDown(k) {
			return true
		}
	}
	return false
}
func stopDictation() {
	if !dictation.stopping {
		select {
		case commands <- 3:
			dictation.stopping = true
		default:
		}
	}
}
func pollDictation() {
	select {
	case c := <-changes:
		c.Done <- applyPreferences(c.P, true)
	default:
	}
	dictation.Lock()
	defer dictation.Unlock()
	if dictation.target != 0 && (ui("GetForegroundWindow") != dictation.target || focusedChild(dictation.target) != dictation.child) {
		dictation.lost = true
	}
	if dictation.target != 0 && dictation.Hold && !keyDown(dictation.Key) {
		stopDictation()
	}
}
func windowPID(hwnd uintptr) uint32 {
	var pid uint32
	user.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}
func toggleDictation(id uintptr) {
	dictation.Lock()
	defer dictation.Unlock()
	if !dictation.Enabled || dictation.typing || id != dictation.id {
		return
	}
	if dictation.target != 0 {
		if !dictation.Hold {
			stopDictation()
		}
		return
	}
	if current := snapshot(); current.Job != "" && current.Mode != "success" && current.Mode != "failure" {
		return
	}
	target := ui("GetForegroundWindow")
	if target == 0 {
		return
	}
	pid := windowPID(target)
	if pid == 0 {
		return
	}
	pendingRecovery = recovery{}
	child := focusedChild(target)
	verified := child != 0 && verifyField(true) && ui("GetForegroundWindow") == target && focusedChild(target) == child
	select {
	case commands <- 2:
		dictation.child = child
		dictation.verified = verified
		dictation.lost = false
		dictation.target = target
		dictation.pid = pid
		dictation.stopping = false
	default:
	}
}
func dictationCancel(w http.ResponseWriter, r *http.Request) {
	dictation.Lock()
	dictation.target = 0
	dictation.Unlock()
	w.WriteHeader(204)
}
func dictationInsert(w http.ResponseWriter, r *http.Request) {
	var req struct{ Text string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 50000)).Decode(&req) != nil {
		http.Error(w, "Invalid text", 400)
		return
	}
	dictation.Lock()
	if dictation.typing || dictation.target == 0 {
		dictation.Unlock()
		http.Error(w, "missing", 409)
		return
	}
	child, verified, lost := dictation.child, dictation.verified, dictation.lost
	target, pid, p := dictation.target, dictation.pid, dictation.preferences
	dictation.target = 0
	dictation.typing = true
	dictation.Unlock()
	defer func() { dictation.Lock(); dictation.typing = false; dictation.Unlock() }()
	if !verified {
		http.Error(w, "unverified", 409)
		return
	}
	reason := deliverText(r.Context(),req.Text,target,child,pid,p,lost)
	if reason=="focus" || reason=="held" {
		dictation.Lock()
		pendingRecovery=recovery{req.Text,target,child,pid,time.Now().Add(60*time.Second)}
		dictation.Unlock()
	}
	if reason!="" {http.Error(w,reason,409); return}
	w.WriteHeader(204)
}

func deliverText(ctx context.Context,text string,target,child uintptr,pid uint32,p preferences,lost bool) string {
	same := func() bool {
		return !lost && ui("GetForegroundWindow") == target && windowPID(target) == pid && focusedChild(target) == child
	}
	deadline := time.Now().Add(1500 * time.Millisecond)
	for modifiersDown() || keyDown(p.Key) {
		if !same() {
			return "focus"
		}
		if time.Now().After(deadline) {
			return "held"
		}
		time.Sleep(15 * time.Millisecond)
	}
	if !same() || !verifyField(false) {
		return "focus"
	}
	units := utf16.Encode([]rune(text))
	if len(units) == 0 || len(units) > 10000 {
		return "Invalid text"
	}
	// INPUT on Windows x64: DWORD type, padding, 32 byte union.
	type keyboardInput struct {
		Type        uint32
		Pad         uint32
		VK, Scan    uint16
		Flags, Time uint32
		Pad2        uint32
		Extra       uintptr
		Tail        uint64
	}
	if unsafe.Sizeof(keyboardInput{}) != 40 {
		return "Unsupported architecture"
	}
	focused := func() bool {
		return same() && verifyField(false) && same() && !modifiersDown() && !keyDown(p.Key) && ctx.Err() == nil
	}
	send := func(unit uint16, keyUp bool) bool {
		event := keyboardInput{Type: 1, Scan: unit, Flags: 4}
		if keyUp {
			event.Flags = 6
		}
		n, _, _ := user.NewProc("SendInput").Call(1, uintptr(unsafe.Pointer(&event)), unsafe.Sizeof(event))
		return n == 1
	}
	switch typeText(text, focused, send, func() { time.Sleep(time.Duration(p.Delay) * time.Millisecond) }) {
	case errFocusChanged:
		return "partial"
	case errInputBlocked:
		return "blocked"
	}
	return ""
}
