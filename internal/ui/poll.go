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
		w.statusLabel.SetText(text.UIStatusMaxStorage)
		w.attacksLabel.SetText(text.UIAttacksMaxStorage)
	case text.StatusCoCClosed:
		w.statusLabel.SetText(text.UIStatusCoCClosed)
	case text.StatusWallProgress:
		w.statusLabel.SetText(fmt.Sprintf(text.UIStatusWallProgress, data.Any(text.KeyCurrentUpgrade)))
		w.wallLabel.SetText(fmtWallUpgrades(data.Int(text.KeyTotalWallUpgrades)))
	case text.StatusWallDone:
		w.statusLabel.SetText(fmt.Sprintf(text.UIStatusWallDone, data.Int(text.KeyWallThisSession)))
		w.attacksLabel.SetText(fmtAttacks(data.Int(text.KeyAttacks)))
		w.wallLabel.SetText(fmtWallUpgrades(data.Int(text.KeyTotalWallUpgrades)))
	case text.StatusErrorRecover:
		w.statusLabel.SetText(text.UIStatusRecovering)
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

func amount(n int) string { return formatThousands(strconv.Itoa(n)) }
