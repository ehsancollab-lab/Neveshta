package main

import (
	"errors"
	"unicode/utf16"
)

var (
	errFocusChanged = errors.New("focus changed")
	errInputBlocked = errors.New("input blocked")
)

// typeText delivers one character per send call. Windows 11 Notepad corrupts a
// whole transcript sent as one SendInput batch: after the first word every
// character repeats the last one.
func typeText(text string, focused func() bool, send func([]uint16) bool, pause func()) error {
	for i, r := range []rune(text) {
		if i > 0 {
			pause()
		}
		if r < 32 {
			r = ' '
		}
		if !focused() {
			return errFocusChanged
		}
		if !send(utf16.Encode([]rune{r})) {
			return errInputBlocked
		}
	}
	return nil
}
