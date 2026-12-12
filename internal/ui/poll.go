// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"fyne.io/fyne/v2"

	"dxclash/internal/status"
	"dxclash/internal/text"
)

func fmtBases(n int) string        { return fmt.Sprintf(text.UIBasesChecked, n) }
func fmtAttacks(n int) string      { return fmt.Sprintf(text.UIAttacks, n) }
func fmtWallUpgrades(n int) string { return fmt.Sprintf(text.UIWallUpgrades, n) }

func (w *window) pollStatus(every time.Duration) {
	for w.sleepOrDone(every) {
		fyne.Do(func() {
			if w.botCancel != nil {
				w.pollOnce()
			}
		})
	}
}

func (w *window) pollOnce() {
	data, err := status.Read()
	if err != nil {
		log.Printf(text.LogUIStatusReadFail, err)
		return
	}
	if data == nil {
		return
	}
	w.showPhase(data.String(text.KeyPhase))
	if w.showLifecycle(data) {
		return
	}
	w.showBase(data)
}

func (w *window) showLifecycle(data status.Data) bool {
	shown := true
	defer func() {
		if shown {
			w.showBaseRow(false)
		}
	}()
	switch data.String(text.KeyStatus) {
	case text.StatusMaxStorage:
		w.setStatus(text.UIStatusMaxStorage)
		w.attacksLabel.SetText(text.UIAttacksMaxStorage)
	case text.StatusCoCClosed:
		w.setStatus(text.UIStatusCoCClosed)
	case text.StatusWallProgress:
		w.setStatus(fmt.Sprintf(text.UIStatusWallProgress, data.Any(text.KeyCurrentUpgrade)))
		w.wallLabel.SetText(fmtWallUpgrades(data.Int(text.KeyTotalWallUpgrades)))
	case text.StatusWallDone:
		w.setStatus(fmt.Sprintf(text.UIStatusWallDone, data.Int(text.KeyWallThisSession)))
		w.attacksLabel.SetText(fmtAttacks(data.Int(text.KeyAttacks)))
		w.wallLabel.SetText(fmtWallUpgrades(data.Int(text.KeyTotalWallUpgrades)))
	case text.StatusErrorRecover:
		w.setStatus(text.UIStatusRecovering)
		w.attacksLabel.SetText(fmt.Sprintf(text.UIAttacksRecovering, data.Int(text.KeyAttacks)))
	default:
		shown = false
		return false
	}
	return true
}

func (w *window) showBase(data status.Data) {
	if id := data.String(text.KeyBaseID); id != "" && id != w.lastBaseID {
		w.baseCounter++
		w.lastBaseID = id
	}
	w.basesLabel.SetText(fmtBases(w.baseCounter))

	w.goldLabel.SetText(amount(data.Int(text.KeyGold)))
	w.elixirLabel.SetText(amount(data.Int(text.KeyElixir)))
	w.darkLabel.SetText(amount(data.Int(text.KeyDarkElixir)))
	w.showVerdict(data.Bool(text.KeySkipped))
	w.showBaseRow(true)
	w.attacksLabel.SetText(fmtAttacks(data.Int(text.KeyAttacks)))
	w.showSession(sessionTotals{
		gold:   data.Int(text.KeySessionGold),
		elixir: data.Int(text.KeySessionElixir),
		dark:   data.Int(text.KeySessionDark),
	})
	if w.wallEnabled.Checked {
		w.wallLabel.SetText(fmtWallUpgrades(status.WallCounter()))
	}
}

// showPhase writes the short line that says what the bot is doing right
// now. An empty phase means the bot has not said yet, so the line keeps
// what it had rather than blinking.
func (w *window) showPhase(phase string) {
	if phase == "" {
		return
	}
	w.phaseLabel.SetText(phase)
}

// setStatus writes the live status line and brings it back if the first-run
// checklist is standing in for it.
func (w *window) setStatus(s string) {
	w.statusLabel.SetText(s)
	w.statusLabel.Show()
}

func amount(n int) string { return formatThousands(strconv.Itoa(n)) }
