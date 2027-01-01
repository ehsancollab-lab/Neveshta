package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
)

type Item struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Raw string `json:"raw,omitempty"`
	Text    string `json:"text"`
	Folder  string `json:"folder"`
	Pinned  bool   `json:"pinned"`
	Created int64  `json:"created"`
}

var valid = regexp.MustCompile("^[0-9a-f-]{36}$")
var mu sync.Mutex

func history(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	bad := func() { http.Error(w, "History unavailable", 500) }
	base, err := os.UserCacheDir()
	if err != nil {
		bad()
		return
	}
	dir := filepath.Join(base, "Neveshta", "History")
	legacy := r.Method == "GET" && r.URL.Query().Get("source") == "legacy"
	if legacy {
		dir = filepath.Join(base, "Transcript App", "History")
	}
	if r.Method != "GET" && os.MkdirAll(dir, 0700) != nil {
		bad()
		return
	}
	if r.Method == "GET" {
		entries, err := os.ReadDir(dir)
		if os.IsNotExist(err) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode([]Item{})
			return
		}
		if err != nil {
			bad()
			return
		}
		items := []Item{}
		for _, e := range entries {
			if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			var i Item
			if err != nil || json.Unmarshal(b, &i) != nil || !valid.MatchString(i.ID) || i.ID+".json" != e.Name() {
				w.Header().Set("X-Damaged", "true")
				continue
			}
			if i.Kind != "folder" && i.Kind != "file" && i.Kind != "live" {
				continue
			}

			items = append(items, i)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
		return
	}
	var i Item
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20)).Decode(&i) != nil || !valid.MatchString(i.ID) {
		w.WriteHeader(400)
		return
	}
	dest := filepath.Join(dir, i.ID+".json")
	if i.Kind == "delete" {
		if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
			bad()
			return
		}
	} else {
		if i.Kind != "live" && i.Kind != "file" && i.Kind != "folder" {
			w.WriteHeader(400)
			return
		}
		f, err := os.CreateTemp(dir, "tmp-")
		if err != nil {
			bad()
			return
		}
		defer os.Remove(f.Name())
		err = json.NewEncoder(f).Encode(i)
		if err == nil {
			err = f.Sync()
		}
		if f.Close() != nil || err != nil || os.Rename(f.Name(), dest) != nil {
			bad()
			return
		}
	}
	w.WriteHeader(204)
}
