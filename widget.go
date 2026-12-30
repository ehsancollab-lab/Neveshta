package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

type State struct {
	Mode      string
	Percent   int
	Start     int64
	Hidden    bool
	Dictating bool
	Job       string
}

var state State
var stateLock sync.Mutex
var commands = make(chan byte, 1)

func update(w http.ResponseWriter, r *http.Request) {
	var s State
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&s) != nil {
		w.WriteHeader(400)
		return
	}
	stateLock.Lock()
	state = s
	stateLock.Unlock()
	w.WriteHeader(204)
}
func snapshot() State { stateLock.Lock(); defer stateLock.Unlock(); return state }
