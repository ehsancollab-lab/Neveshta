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

func TestLiveSpacesPersianSuffix(t *testing.T) {
	var down, up []uint16
	ctrl := true
	send := wrapLiveSpaces(func(unit uint16, keyUp bool) bool {
		if keyUp {
			up = append(up, unit)
		} else {
			down = append(down, unit)
		}
		return true
	}, func() bool { return ctrl })
	for _, suffix := range []string{" سلام می\u200cکنم", " به شما"} {
		if err := typeText(suffix, func() bool { return true }, send, func() {}); err != nil {
			t.Fatal(err)
		}
		ctrl = false
	}
	const want = "\u2005سلام\u2005می\u200cکنم به شما"
	if string(utf16.Decode(down)) != want || string(utf16.Decode(up)) != want {
		t.Fatalf("down=%q up=%q want=%q", string(utf16.Decode(down)), string(utf16.Decode(up)), want)
	}
}

func TestLiveSpaceCtrlReleasedMidPair(t *testing.T) {
	ctrl := true
	events := 0
	send := wrapLiveSpaces(func(unit uint16, up bool) bool {
		if unit != '\u2005' || up != (events == 1) {
			t.Fatalf("event %d: unit=%U up=%t", events, unit, up)
		}
		events++
		ctrl = false
		return true
	}, func() bool { return ctrl })
	if !send(' ', false) || !send(' ', true) || events != 2 {
		t.Fatalf("expected a matching pair, got %d events", events)
	}
}
