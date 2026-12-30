package main

import (
	"testing"
	"unicode/utf16"
)

func TestTypeTextPacesEveryKeyEvent(t *testing.T) {
	var got []uint16
	sends, pauses := 0, 0
	err := typeText("سلام\n😀.", func() bool { return true }, func(unit uint16, keyUp bool) bool {
		if sends != pauses {
			t.Fatalf("key event %d sent without a pause", sends)
		}
		sends++
		if !keyUp {
			got = append(got, unit)
		}
		return true
	}, func() { pauses++ })
	if err != nil || sends != 16 || pauses != 16 || string(utf16.Decode(got)) != "سلام 😀." {
		t.Fatalf("sends=%d pauses=%d text=%q err=%v", sends, pauses, string(utf16.Decode(got)), err)
	}
}

func TestTypeTextStopsWhenFocusMoves(t *testing.T) {
	sent := 0
	err := typeText("abcdef", func() bool { return sent < 4 }, func(uint16, bool) bool { sent++; return true }, func() {})
	if err != errFocusChanged || sent != 4 {
		t.Fatalf("sent=%d err=%v", sent, err)
	}
}
