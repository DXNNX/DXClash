// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"strconv"

	"fyne.io/fyne/v2/widget"

	"dxclash/internal/text"
)

const groupSize = 3

func formatThousands(digits string) string {
	n, err := strconv.ParseUint(digits, 10, 64)
	if err != nil {
		return digits
	}
	s := strconv.FormatUint(n, 10)
	for i := len(s) - groupSize; i > 0; i -= groupSize {
		s = s[:i] + text.ThousandsSeparator + s[i:]
	}
	return s
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func onlyDigits(s string) []rune {
	var digits []rune
	for _, r := range s {
		if isDigit(r) {
			digits = append(digits, r)
		}
	}
	return digits
}

func newCommaEntry(onChange func()) *widget.Entry {
	e := widget.NewEntry()
	e.OnChanged = func(raw string) {
		digits := onlyDigits(raw)
		formatted := ""
		if len(digits) > 0 {
			formatted = formatThousands(string(digits))
		}
		if formatted == raw {
			if onChange != nil {
				onChange()
			}
			return
		}
		before := digitsBeforeCursor(raw, e.CursorColumn)
		e.SetText(formatted)
		e.CursorColumn = cursorAfterDigits(formatted, before)
		e.Refresh()
	}
	return e
}

func digitsBeforeCursor(raw string, cursor int) int {
	runes := []rune(raw)
	return len(onlyDigits(string(runes[:min(cursor, len(runes))])))
}

func cursorAfterDigits(formatted string, n int) int {
	pos, seen := 0, 0
	runes := []rune(formatted)
	for pos < len(runes) && seen < n {
		if isDigit(runes[pos]) {
			seen++
		}
		pos++
	}
	return pos
}

// newBoundedEntry holds a small number: digits only, never above the limit
// maxOf reports when the key lands. The field corrects itself as the user
// types, so what the window shows is what the bot will run.
func newBoundedEntry(maxOf func() int, onChange func()) *widget.Entry {
	e := widget.NewEntry()
	e.OnChanged = func(raw string) {
		bounded := boundDigits(raw, maxOf())
		if bounded == raw {
			if onChange != nil {
				onChange()
			}
			return
		}
		before := digitsBeforeCursor(raw, e.CursorColumn)
		e.SetText(bounded)
		e.CursorColumn = cursorAfterDigits(bounded, before)
		e.Refresh()
	}
	return e
}

func boundDigits(raw string, limit int) string {
	digits := onlyDigits(raw)
	if len(digits) == 0 {
		return ""
	}
	n, err := strconv.Atoi(string(digits))
	if err != nil {
		return strconv.Itoa(limit)
	}
	return strconv.Itoa(min(n, limit))
}
