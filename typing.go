package main

import (
	"errors"
	"unicode/utf16"
)

var (
	errFocusChanged = errors.New("focus changed")
	errInputBlocked = errors.New("input blocked")
)

// typeText delivers one key event per send call with a pause after each. Windows 11
// Notepad resolves VK_PACKET input late: when the next character arrives too soon,
// earlier ones are replaced by it. A pause between down and up and between
// characters keeps the text intact.
func typeText(text string, focused func() bool, send func(unit uint16, keyUp bool) bool, pause func()) error {
	for _, r := range text {
		if r < 32 {
			r = ' '
		}
		for _, unit := range utf16.Encode([]rune{r}) {
			if !focused() {
				return errFocusChanged
			}
			for _, keyUp := range []bool{false, true} {
				if !send(unit, keyUp) {
					return errInputBlocked
				}
				pause()
			}
		}
	}
	return nil
}

// Chromium editors can consume Ctrl+Space even for a Unicode packet.
// U+2005 is a breakable typographic space, unlike NBSP. Keep it confined
// to the Windows event pair: transcripts and suffix comparisons use U+0020.
// Never synthesize a release of the user's physical Ctrl key.
func wrapLiveSpaces(send func(uint16, bool) bool, ctrlDown func() bool) func(uint16, bool) bool {
	var mapped bool
	return func(unit uint16, up bool) bool {
		if unit == ' ' {
			if !up {
				mapped = ctrlDown()
			}
			if mapped {
				unit = '\u2005'
			}
		}
		return send(unit, up)
	}
}
