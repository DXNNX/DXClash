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
	base := w.currentBaseBlock()
	// Scrolled, not clipped: the rows that appear during a run - the base
	// loot, the session totals, the wall counter - can outgrow a window the
	// user cannot resize.
	return container.NewVScroll(container.NewVBox(
		w.connectionBlock(),
		widget.NewSeparator(),
		base,
		widget.NewSeparator(),
		w.sessionBlock(),
	))
}

func (w *window) connectionBlock() fyne.CanvasObject {
	w.emuBG = canvas.NewRectangle(red)
	w.emuText = canvas.NewText(text.UINotConnected, textColor)
	w.emuText.TextStyle = fyne.TextStyle{Bold: true}
	badge := container.NewStack(w.emuBG, container.NewPadded(w.emuText))

	w.emu = widget.NewRadioGroup(emulatorOptions, nil)
	w.emu.Horizontal = true
	w.emu.SetSelected(text.EmulatorNameMuMu)
	w.emu.OnChanged = func(string) { w.onEmulatorChange() }
	w.botControls = append(w.botControls, w.emu)

	w.startBtn = widget.NewButton(text.UIStartBot, w.startBot)
	w.stopBtn = widget.NewButton(text.UIStopBot, w.stopBot)
	w.stopBtn.Disable()

	return container.NewVBox(
		container.NewHBox(bold(text.UIEmulatorStatus), badge),
		container.NewHBox(bold(text.UIEmulatorLabel), w.emu),
		container.NewCenter(container.NewHBox(w.startBtn, w.stopBtn)),
	)
}

func (w *window) currentBaseBlock() fyne.CanvasObject {
	w.statusLabel = widget.NewLabelWithStyle(
		text.UIIdleText, fyne.TextAlignCenter, fyne.TextStyle{Monospace: true})
	w.statusLabel.Wrapping = fyne.TextWrapWord
	w.basesLabel = widget.NewLabelWithStyle(
		fmtBases(0), fyne.TextAlignCenter, fyne.TextStyle{})

	return container.NewVBox(
		heading(text.UICurrentBase),
		w.buildBaseRow(),
		w.statusLabel,
		w.basesLabel,
	)
}

func (w *window) sessionBlock() fyne.CanvasObject {
	w.attacksLabel = bold(fmtAttacks(0))
	w.wallLabel = bold(fmtWallUpgrades(0))
	w.wallRow = container.NewHBox(amountCell(text.AssetIconWalls, w.wallLabel))
	w.wallRow.Hide()

	return container.NewVBox(
		heading(text.UIThisSession),
		container.NewCenter(container.NewHBox(
			amountCell(text.AssetIconAttacks, w.attacksLabel),
			w.wallRow,
		)),
		w.buildSessionRow(),
	)
}

func heading(s string) fyne.CanvasObject {
	return widget.NewLabelWithStyle(s, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
}
