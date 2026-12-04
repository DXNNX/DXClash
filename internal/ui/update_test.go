// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"strings"
	"testing"

	"dxclash/internal/text"
	"dxclash/internal/update"
)

func TestReleaseSummaryTellsTheUserWhatToDoWhenThereAreNoNotes(t *testing.T) {
	for _, notes := range []string{"", "   ", "\n\n"} {
		if got := releaseSummary(update.Release{Notes: notes}); got != text.UpdateNoNotes {
			t.Errorf("releaseSummary(%q) = %q, want the fallback line", notes, got)
		}
	}
}

func TestReleaseSummaryKeepsShortNotesWhole(t *testing.T) {
	notes := "Fixed the wall scan.\nFaster base search."
	if got := releaseSummary(update.Release{Notes: notes}); got != notes {
		t.Errorf("releaseSummary = %q, want the notes unchanged", got)
	}
}

func TestReleaseSummaryCutsLongNotesSoTheyFitTheDialog(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 40; i++ {
		b.WriteString("line\n")
	}
	got := releaseSummary(update.Release{Notes: b.String()})
	lines := strings.Split(got, "\n")
	if len(lines) != notesLines+1 {
		t.Fatalf("got %d lines, want %d plus the cut marker", len(lines), notesLines)
	}
	if lines[len(lines)-1] != text.UpdateNotesCut {
		t.Errorf("last line = %q, want the cut marker", lines[len(lines)-1])
	}
}

func TestReleaseSummaryNormalisesWindowsLineEndings(t *testing.T) {
	got := releaseSummary(update.Release{Notes: "one\r\ntwo"})
	if strings.Contains(got, "\r") {
		t.Errorf("releaseSummary = %q, want no carriage returns", got)
	}
}
