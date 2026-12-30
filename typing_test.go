package main

import (
	"testing"
	"unicode/utf16"
)

func TestTypeTextSendsOneCharacterAtATime(t *testing.T) {
	var got []uint16
	calls := 0
	text := "سلام\n😀."
	err := typeText(text, func() bool { return true }, func(units []uint16) bool {
		calls++
		if len(utf16.Decode(units)) != 1 {
			t.Fatalf("batched input: %v", units)
		}
		got = append(got, units...)
		return true
	}, func() {})
	if err != nil || calls != 7 || string(utf16.Decode(got)) != "سلام 😀." {
		t.Fatalf("calls=%d text=%q err=%v", calls, string(utf16.Decode(got)), err)
	}
}

func TestTypeTextStopsWhenFocusMoves(t *testing.T) {
	sent := 0
	err := typeText("abcdef", func() bool { return sent < 2 }, func([]uint16) bool { sent++; return true }, func() {})
	if err != errFocusChanged || sent != 2 {
		t.Fatalf("sent=%d err=%v", sent, err)
	}
}
