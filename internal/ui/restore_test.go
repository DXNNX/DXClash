// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"dxclash/internal/settings"
)

// isolate points every settings path at a temp directory, so the test never
// touches the machine's own DXClash data.
func isolate(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
}

func TestRestoreDefaultsResetsFieldsAndKeepsFirstRun(t *testing.T) {
	isolate(t)
	test.NewApp()

	mine := settings.Defaults()
	mine.MinGold = "7777777"
	mine.TapsPerTroop = 42
	mine.FirstAttackDone = true
	if err := settings.Save(mine); err != nil {
		t.Fatalf("save: %v", err)
	}

	w := &window{}
	w.attackTab()
	w.loadSettings()
	if w.minGold.Text != "7,777,777" {
		t.Fatalf("loaded min gold = %q, want 7,777,777", w.minGold.Text)
	}

	w.restoreDefaults()

	if w.minGold.Text != "500,000" {
		t.Errorf("min gold after restore = %q, want 500,000", w.minGold.Text)
	}
	got := settings.Load()
	if got.TapsPerTroop != settings.Defaults().TapsPerTroop {
		t.Errorf("taps after restore = %d, want default", got.TapsPerTroop)
	}
	if !got.FirstAttackDone {
		t.Error("restore forgot the first attack and would show the checklist again")
	}
}

func TestRestoreButtonIsOnTheTab(t *testing.T) {
	isolate(t)
	test.NewApp()
	w := &window{}
	w.attackTab()
	if w.restoreBtn == nil {
		t.Fatal("the Attack tab ships without a restore button")
	}
	if w.restoreBtn.Text == "" {
		t.Error("the restore button has no label")
	}
}
