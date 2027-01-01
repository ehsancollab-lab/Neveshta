package main

import (
    "net/http/httptest"
    "strings"
    "testing"
)
func TestLocalWritingConflicts(t *testing.T){
    t.Setenv("LocalAppData",t.TempDir())
    call:=func(s string)int{
        w:=httptest.NewRecorder()
        writingSettings(w,httptest.NewRequest("POST","/",strings.NewReader(s)))
        return w.Code
    }
    const save=`{"Revision":0,"Data":{"rules":[]}}`
    if call(`{"Read":true}`)!=200 || call(save)!=200 || call(save)!=409 || call(`{"Revision":1,"Data":{}}`)!=400 {t.Fatal("writing persistence or conflict handling")}
}
