package main

import (
    "encoding/json"
    "io"
    "net/http"
    "sync"
)

var writingLock sync.Mutex
type writingRecord struct {
    Revision uint64
    Data json.RawMessage
}
func writingSettings(w http.ResponseWriter,r *http.Request){
    var req struct{Read bool; writingRecord}
    dec:=json.NewDecoder(http.MaxBytesReader(w,r.Body,512000))
    if dec.Decode(&req)!=nil || dec.Decode(new(any))!=io.EOF {w.WriteHeader(400);return}
    writingLock.Lock()
    defer writingLock.Unlock()
    var saved writingRecord
    if readLocal("writing.json",&saved)!=nil{w.WriteHeader(500);return}
    if !req.Read {
        if saved.Revision!=req.Revision{w.WriteHeader(409);return}
        var payload struct{Rules []json.RawMessage `json:"rules"`}
        if json.Unmarshal(req.Data,&payload)!=nil || payload.Rules==nil || len(payload.Rules)>500 {w.WriteHeader(400);return}
        saved=writingRecord{saved.Revision+1,req.Data}
        if storeLocal("writing.json",saved)!=nil {w.WriteHeader(500);return}
    }
    w.Header().Set("Content-Type","application/json")
    json.NewEncoder(w).Encode(saved)
}
