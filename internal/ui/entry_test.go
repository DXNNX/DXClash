// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import "testing"

func TestFormatThousands(t *testing.T) {
	cases := map[string]string{
		"0":        "0",
		"999":      "999",
		"1000":     "1,000",
		"1500000":  "1,500,000",
		"26000000": "26,000,000",
		"abc":      "abc",
	}
	for in, want := range cases {
		if got := formatThousands(in); got != want {
			t.Errorf("formatThousands(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCursorAfterDigits(t *testing.T) {

	if got := cursorAfterDigits("1,500,000", 4); got != 5 {
		t.Fatalf("cursorAfterDigits = %d, want 5", got)
	}
}

func TestDigitsBeforeCursor(t *testing.T) {
	if got := digitsBeforeCursor("1,500,000", 5); got != 4 {
		t.Fatalf("digitsBeforeCursor = %d, want 4", got)
	}
}
