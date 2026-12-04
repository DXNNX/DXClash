// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dxclash/internal/text"
)

func (w *window) mainTab() fyne.CanvasObject {
	w.emuBG = canvas.NewRectangle(red)
	w.emuText = canvas.NewText(text.UINotConnected, textColor)
	w.emuText.TextStyle = fyne.TextStyle{Bold: true}
	badge := container.NewStack(w.emuBG, container.NewPadded(w.emuText))
	statusRow := container.NewHBox(bold(text.UIEmulatorStatus), badge)

	w.emu = widget.NewRadioGroup(emulatorOptions, nil)
	w.emu.Horizontal = true
	w.emu.SetSelected(text.EmulatorNameMuMu)
	w.emu.OnChanged = func(string) { w.onEmulatorChange() }
	emuRow := container.NewHBox(bold(text.UIEmulatorLabel), w.emu)

	w.startBtn = widget.NewButton(text.UIStartBot, w.startBot)
	w.stopBtn = widget.NewButton(text.UIStopBot, w.stopBot)
	w.stopBtn.Disable()
	buttons := container.NewCenter(container.NewHBox(w.startBtn, w.stopBtn))

	w.basesLabel = widget.NewLabelWithStyle(
		fmtBases(0), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	w.statusLabel = widget.NewLabelWithStyle(
		text.UIIdleText, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true})
	w.statusLabel.Wrapping = fyne.TextWrapWord
	w.attacksLabel = bold(fmtAttacks(0))
	w.wallLabel = bold(fmtWallUpgrades(0))
	w.wallLabel.Hide()

	w.botControls = append(w.botControls, w.emu)

	body := container.NewVBox(statusRow, emuRow, buttons,
		w.basesLabel, w.buildBaseRow(), w.statusLabel,
		w.attacksLabel, w.wallLabel, w.buildSessionRow())
	return body
}
