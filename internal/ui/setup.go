// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dxclash/internal/settings"
	"dxclash/internal/text"
)

// setupStep is one line of the first-run checklist: an icon that reports
// whether the step is done, and the instruction itself.
type setupStep struct {
	icon *widget.Icon
	done bool
}

func (s *setupStep) set(done bool) {
	if s.done == done {
		return
	}
	s.done = done
	s.icon.SetResource(stepIcon(done))
}

func stepIcon(done bool) fyne.Resource {
	if done {
		return theme.ConfirmIcon()
	}
	return theme.RadioButtonIcon()
}

// setupBlock is the Main tab's first-run state: the three things that stand
// between a new install and its first attack. Each line ticks itself as the
// window learns the step is done, and the whole block retires for good once
// an attack lands.
func (w *window) setupBlock() fyne.CanvasObject {
	w.stepConnect = w.setupRow(text.UISetupConnect)
	w.stepConfigure = w.setupRow(text.UISetupConfigure)
	w.stepStart = w.setupRow(text.UISetupStart)

	w.setupRows = container.NewVBox(
		centered(bold(text.UISetupHeading)),
		w.stepConnect.row, w.stepConfigure.row, w.stepStart.row,
		widget.NewSeparator(),
	)
	if settings.Load().FirstAttackDone {
		w.setupRows.Hide()
	}
	return w.setupRows
}

type stepRow struct {
	*setupStep
	row fyne.CanvasObject
}

func (w *window) setupRow(label string) *stepRow {
	icon := widget.NewIcon(stepIcon(false))
	l := widget.NewLabel(label)
	l.Wrapping = fyne.TextWrapWord
	return &stepRow{
		setupStep: &setupStep{icon: icon},
		row:       container.NewBorder(nil, nil, icon, nil, l),
	}
}

// refreshSetup re-reads the three steps. The emulator poll and the settings
// save both land here, so the checklist never states something the window
// cannot see.
func (w *window) refreshSetup(connected bool) {
	if w.setupRows == nil || w.setupRows.Hidden {
		return
	}
	w.stepConnect.set(connected)
	w.stepConfigure.set(settings.Configured())
	w.stepStart.set(w.botCancel != nil)
}

// setupShowing reports whether the window is still in its first-run state.
func (w *window) setupShowing() bool {
	return w.setupRows != nil && !w.setupRows.Hidden
}

// retireSetup puts the checklist away once the first attack has landed, and
// remembers it, so a returning user never meets the first-run state again.
func (w *window) retireSetup(attacks int) {
	if attacks <= 0 || !w.setupShowing() {
		return
	}
	w.setupRows.Hide()
	w.statusLabel.Show()
	s := settings.Load()
	if s.FirstAttackDone {
		return
	}
	s.FirstAttackDone = true
	_ = settings.Save(s)
}
