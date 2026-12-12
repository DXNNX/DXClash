// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fmt"
	"strings"
	"testing"

	"dxclash/internal/text"
)

// A log read from an offset starts mid-line, and that half line must not
// reach the window.
func TestTailLinesDropsTheHalfLineAtTheCut(t *testing.T) {
	got := tailLines("f a line\nsecond\nthird\n", true)
	if want := "second\nthird"; got != want {
		t.Errorf("tailLines = %q, want %q", got, want)
	}
}

func TestTailLinesKeepsAWholeFile(t *testing.T) {
	got := tailLines("one\ntwo\n", false)
	if want := "one\ntwo"; got != want {
		t.Errorf("tailLines = %q, want %q", got, want)
	}
}

func TestTailLinesCapsTheLineCount(t *testing.T) {
	var b strings.Builder
	for i := 0; i < logTailLines+50; i++ {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	lines := strings.Split(tailLines(b.String(), false), "\n")
	if len(lines) != logTailLines {
		t.Fatalf("kept %d lines, want %d", len(lines), logTailLines)
	}
	if want := fmt.Sprintf("line %d", logTailLines+49); lines[len(lines)-1] != want {
		t.Errorf("last line = %q, want %q", lines[len(lines)-1], want)
	}
}

func TestTailLinesSaysWhenThereIsNothing(t *testing.T) {
	if got := tailLines("\n\n", false); got != text.UILogEmpty {
		t.Errorf("tailLines = %q, want %q", got, text.UILogEmpty)
	}
}
