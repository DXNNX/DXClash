// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dxclash/internal/settings"
	"dxclash/internal/text"
)

func (w *window) attackTab() fyne.CanvasObject {
	save := func() { w.saveSettings() }
	w.minGold, w.minElixir, w.minDark = newCommaEntry(save), newCommaEntry(save), newCommaEntry(save)
	w.maxGold, w.maxElixir, w.maxDark = newCommaEntry(save), newCommaEntry(save), newCommaEntry(save)
	onCheck := func(bool) { w.saveSettings() }
	w.useGold = widget.NewCheck("", onCheck)
	w.useElixir = widget.NewCheck("", onCheck)
	w.useDark = widget.NewCheck("", onCheck)

	w.troops = widget.NewRadioGroup(text.UITroopOptions, func(string) { w.saveSettings() })
	w.troops.Horizontal = true
	w.troops.Required = true
	w.siege = widget.NewCheck(text.UISiege, onCheck)
	w.troopTaps = newCommaEntry(save)

	w.buildAttackTimeFields()

	w.heroes = widget.NewRadioGroup(text.UIHeroOptions, func(string) { w.saveSettings() })
	w.heroes.Horizontal = true
	w.heroes.Required = true

	w.wallEnabled = widget.NewCheck(text.UIWallEnable, func(bool) {
		w.saveSettings()
		w.toggleWallCounter()
	})
	w.wallCost = newCommaEntry(save)

	w.botControls = append(w.botControls,
		w.minGold, w.minElixir, w.minDark,
		w.maxGold, w.maxElixir, w.maxDark,
		w.useGold, w.useElixir, w.useDark,
		w.troops, w.siege, w.troopTaps, w.heroes, w.wallEnabled, w.wallCost,
		w.attackMin, w.attackSec)

	hint := centeredHint(text.UIStorageHint)

	return container.NewVScroll(container.NewVBox(
		centered(bold(text.UILootHeading)), w.lootGrid(),
		centered(bold(text.UIArmyHeading)),
		container.NewHBox(bold(text.UITroopCount), w.troops, w.siege),
		container.NewHBox(
			bold(text.UITapsPerTroop),
			sized(w.troopTaps, tapsWidth, fieldHeight),
		),
		container.NewHBox(bold(text.UIHeroCount), w.heroes),
		container.NewHBox(
			bold(text.UIAttackLength),
			sized(w.attackMin, timeWidth, fieldHeight),
			widget.NewLabel(text.UIAttackMinutes),
			sized(w.attackSec, timeWidth, fieldHeight),
			widget.NewLabel(text.UIAttackSeconds),
		),
		w.attackHint,
		centered(bold(text.UIStorageHeading)), w.storageGrid(), hint,
		centered(bold(text.UIWallHeading)), w.wallEnabled,
		container.NewHBox(
			widget.NewLabel(text.UIWallCost),
			sized(w.wallCost, wallCostWidth, fieldHeight),
		),
		bottomPad(),
	))
}

func centeredHint(s string) *widget.Label {
	l := widget.NewLabelWithStyle(s, fyne.TextAlignCenter, fyne.TextStyle{Italic: true})
	l.Wrapping = fyne.TextWrapWord
	return l
}

// buildAttackTimeFields wires the minutes and seconds pair. The seconds
// limit follows the minutes, so the two fields can never add up to a length
// the bot would quietly shorten.
func (w *window) buildAttackTimeFields() {
	w.attackMin = newBoundedEntry(
		func() int { return settings.MaxAttackMinutes }, w.onAttackTimeChange)
	w.attackSec = newBoundedEntry(
		func() int { return settings.MaxSecondsFor(w.attackMinutes()) }, w.onAttackTimeChange)
	w.attackMin.PlaceHolder = strconv.Itoa(text.DefaultAttackMinutes)
	w.attackSec.PlaceHolder = strconv.Itoa(text.DefaultAttackSeconds)
	w.attackHint = centeredHint("")
	w.attackHint.SetText(w.attackHintText())
}

// onAttackTimeChange keeps the pair inside the cap: raising the minutes
// trims the seconds rather than letting the two fields add up to a length
// the bot would silently shorten. The hint then states what will run.
func (w *window) onAttackTimeChange() {
	mins, secs := w.attackMinutes(), w.attackSeconds()
	if limit := settings.MaxSecondsFor(mins); secs > limit {
		w.attackSec.SetText(strconv.Itoa(limit))
		return
	}
	if w.attackHint != nil {
		w.attackHint.SetText(w.attackHintText())
	}
	w.saveSettings()
}

func (w *window) attackHintText() string {
	mins, secs := settings.SplitAttackTime(int(w.attackDuration()))
	maxMins, maxSecs := settings.SplitAttackTime(settings.MaxAttackDuration)
	return fmt.Sprintf(text.UIAttackHint, mins, secs, maxMins, maxSecs)
}

func bottomPad() fyne.CanvasObject {
	return sized(widget.NewLabel(""), 0, bottomPadHeight)
}

func (w *window) lootGrid() fyne.CanvasObject {
	return container.NewGridWithColumns(lootColumns,
		field(text.UIMinGold, w.minGold, nil),
		field(text.UIMinElixir, w.minElixir, nil),
		field(text.UIMinDark, w.minDark, nil))
}

func (w *window) storageGrid() fyne.CanvasObject {
	return container.NewGridWithColumns(lootColumns,
		field(text.UIMaxGold, w.maxGold, w.useGold),
		field(text.UIMaxElixir, w.maxElixir, w.useElixir),
		field(text.UIMaxDark, w.maxDark, w.useDark))
}

func field(label string, e *widget.Entry, check *widget.Check) fyne.CanvasObject {
	e.TextStyle = fyne.TextStyle{Monospace: true}
	row := fyne.CanvasObject(e)
	if check != nil {
		row = container.NewBorder(nil, nil, nil, check, e)
	}
	return container.NewVBox(widget.NewLabel(label), row)
}
