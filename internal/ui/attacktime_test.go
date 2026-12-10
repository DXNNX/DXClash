// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"dxclash/internal/settings"
)

func newAttackTimeWindow(t *testing.T) *window {
	t.Helper()
	test.NewApp()
	w := &window{loading: true}
	w.buildAttackTimeFields()
	return w
}

func TestAttackTimeClampsMinutes(t *testing.T) {
	w := newAttackTimeWindow(t)
	w.attackMin.SetText("9")
	if got := w.attackMin.Text; got != "3" {
		t.Fatalf("minutes = %q, want \"3\"", got)
	}
}

func TestAttackTimeTrimsSecondsAtTheCap(t *testing.T) {
	w := newAttackTimeWindow(t)
	w.attackMin.SetText("3")
	w.attackSec.SetText("59")
	if got := w.attackSec.Text; got != "30" {
		t.Fatalf("seconds = %q, want \"30\"", got)
	}
	if got := int(w.attackDuration()); got != settings.MaxAttackDuration {
		t.Fatalf("duration = %d, want %d", got, settings.MaxAttackDuration)
	}
}

func TestAttackTimeKeepsSecondsBelowTheCap(t *testing.T) {
	w := newAttackTimeWindow(t)
	w.attackMin.SetText("2")
	w.attackSec.SetText("45")
	if got := int(w.attackDuration()); got != 165 {
		t.Fatalf("duration = %d, want 165", got)
	}
}

func TestAttackTimeEmptyFieldsReadAsDefault(t *testing.T) {
	w := newAttackTimeWindow(t)
	w.attackMin.SetText("")
	w.attackSec.SetText("")
	if got := int(w.attackDuration()); got != settings.DefaultAttackDuration() {
		t.Fatalf("duration = %d, want %d", got, settings.DefaultAttackDuration())
	}
	if !strings.Contains(w.attackHintText(), "3:05") {
		t.Fatalf("hint = %q, want it to state 3:05", w.attackHintText())
	}
}

func TestAttackHintFollowsTheFields(t *testing.T) {
	w := newAttackTimeWindow(t)
	w.attackMin.SetText("1")
	w.attackSec.SetText("7")
	if !strings.Contains(w.attackHint.Text, "1:07") {
		t.Fatalf("hint = %q, want it to state 1:07", w.attackHint.Text)
	}
}

func TestSetupStepTicks(t *testing.T) {
	test.NewApp()
	w := &window{}
	step := w.setupRow("connect the emulator")
	if step.done {
		t.Fatal("a step starts done")
	}
	step.set(true)
	if !step.done {
		t.Fatal("a step stays pending after it is satisfied")
	}
}
