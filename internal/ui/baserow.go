// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dxclash/assets"
	"dxclash/internal/text"
)

const (
	resourceIconSize = 26
	verdictIconSize  = 28
)

func iconResource(name string) fyne.Resource {
	data, err := assets.Read(name)
	if err != nil {
		return nil
	}
	return fyne.NewStaticResource(name, data)
}

func iconImage(name string, size float32) *canvas.Image {
	res := iconResource(name)
	if res == nil {
		return nil
	}
	img := canvas.NewImageFromResource(res)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(size, size))
	return img
}

func amountCell(icon string, label *widget.Label) fyne.CanvasObject {
	if img := iconImage(icon, resourceIconSize); img != nil {
		return container.NewHBox(img, label)
	}
	return container.NewHBox(label)
}

func (w *window) buildBaseRow() fyne.CanvasObject {
	w.goldLabel = monoLabel()
	w.elixirLabel = monoLabel()
	w.darkLabel = monoLabel()

	w.attackIcon = iconImage(text.AssetIconAttacking, verdictIconSize)
	w.skipIcon = iconImage(text.AssetIconSkipped, verdictIconSize)

	verdict := container.NewHBox()
	if w.attackIcon != nil {
		verdict.Add(w.attackIcon)
	}
	if w.skipIcon != nil {
		verdict.Add(w.skipIcon)
	}

	w.baseRow = container.NewCenter(container.NewHBox(
		amountCell(text.AssetIconGold, w.goldLabel),
		amountCell(text.AssetIconElixir, w.elixirLabel),
		amountCell(text.AssetIconDarkElixir, w.darkLabel),
		verdict,
	))
	w.baseRow.Hide()
	return w.baseRow
}

func (w *window) buildSessionRow() fyne.CanvasObject {
	w.sessionGold = monoLabel()
	w.sessionElixir = monoLabel()
	w.sessionDark = monoLabel()
	w.sessionRow = container.NewCenter(container.NewHBox(
		bold(text.UISessionTotal),
		amountCell(text.AssetIconGold, w.sessionGold),
		amountCell(text.AssetIconElixir, w.sessionElixir),
		amountCell(text.AssetIconDarkElixir, w.sessionDark),
	))
	w.sessionRow.Hide()
	return w.sessionRow
}

func (w *window) showSession(l sessionTotals) {
	if l.empty() {
		w.sessionRow.Hide()
		return
	}
	w.sessionGold.SetText(amount(l.gold))
	w.sessionElixir.SetText(amount(l.elixir))
	w.sessionDark.SetText(amount(l.dark))
	w.sessionRow.Show()
}

type sessionTotals struct{ gold, elixir, dark int }

func (s sessionTotals) empty() bool { return s.gold == 0 && s.elixir == 0 && s.dark == 0 }

func monoLabel() *widget.Label {
	return widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
}

func (w *window) showVerdict(skipped bool) {
	if w.attackIcon != nil {
		if skipped {
			w.attackIcon.Hide()
		} else {
			w.attackIcon.Show()
		}
	}
	if w.skipIcon != nil {
		if skipped {
			w.skipIcon.Show()
		} else {
			w.skipIcon.Hide()
		}
	}
}

func (w *window) showBaseRow(show bool) {
	if show {
		w.baseRow.Show()
		w.statusLabel.Hide()
		return
	}
	w.baseRow.Hide()
	w.statusLabel.Show()
}
