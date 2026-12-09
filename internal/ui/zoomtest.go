// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dxclash/internal/adb"
	"dxclash/internal/bot"
	"dxclash/internal/text"
)

func (w *window) newZoomTestButton() *widget.Button {
	btn := widget.NewButton(text.UITestZoom, nil)
	btn.OnTapped = func() {
		btn.Disable()
		go w.runZoomTest(btn)
	}
	return btn
}

func (w *window) runZoomTest(btn *widget.Button) {
	if adb.Default.Device() == "" && adb.Default.EnsureDevice(true) == "" {
		w.finishZoomTest(btn, errors.New(text.ErrNoDeviceAvailable))
		return
	}
	w.finishZoomTest(btn, bot.ZoomOut())
}

func (w *window) finishZoomTest(btn *widget.Button, err error) {
	fyne.Do(func() {
		btn.Enable()
		if err != nil {
			dialog.ShowError(err, w.win)
			return
		}
		dialog.ShowInformation(text.DlgTitleZoomDone, text.DlgZoomDone, w.win)
	})
}
