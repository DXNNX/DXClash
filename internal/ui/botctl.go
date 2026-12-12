// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"context"
	"fmt"
	"log"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"dxclash/internal/adb"
	"dxclash/internal/bot"
	"dxclash/internal/status"
	"dxclash/internal/text"
)

func (w *window) startBot() {
	if w.botCancel != nil {
		dialog.ShowInformation(text.DlgTitleBotRunning, text.DlgBotRunning, w.win)
		return
	}
	if time.Since(w.lastConnect) < reconnectCooldown {
		dialog.ShowInformation(text.DlgTitleCooldown,
			fmt.Sprintf(text.DlgCooldown, int(reconnectCooldown.Seconds())), w.win)
		return
	}
	if w.warnIfMaxNotSet() {
		return
	}
	w.lastConnect = time.Now()
	emuType := emulatorIDs[w.emu.Selected]
	cfg := w.botConfig()
	w.startBtn.Disable()
	w.setStatus(fmt.Sprintf(text.UIConnectingTo, emuType))

	go func() {
		ok := adb.Default.ConnectToEmulator(emuType) || adb.Default.EnsureDevice(true) != ""
		fyne.Do(func() {
			if !ok {
				w.startBtn.Enable()
				w.setStatus(text.UIIdleText)
				dialog.ShowError(fmt.Errorf(text.DlgCannotStart, emuType, emuType), w.win)
				return
			}
			log.Printf(text.LogUIDeviceSet, adb.Default.Device())
			w.launch(cfg)
		})
	}()
}

func (w *window) launch(cfg bot.Config) {
	status.Clear()
	w.resetCounters()
	w.setStatus(text.UIBotRunning)

	ctx, cancel := context.WithCancel(context.Background())
	w.botCancel = cancel
	w.setBotControls(false)
	go func() {
		err := bot.Run(ctx, cfg)
		fyne.Do(func() {
			if ctx.Err() != nil {
				return
			}
			w.pollOnce()
			w.botCancel = nil
			w.setBotControls(true)
			if err != nil {
				w.setStatus(fmt.Sprintf(text.UIBotStoppedErr, err))
			}
		})
	}()
}

func (w *window) killBot() {
	if w.botCancel != nil {
		log.Print(text.LogUIBotTerminating)
		w.botCancel()
		w.botCancel = nil
	}
}

func (w *window) stopBot() {
	w.killBot()
	status.Clear()
	w.setBotControls(true)
	w.resetCounters()
	w.setStatus(text.UIBotStopped)
	dialog.ShowInformation(text.DlgTitleBotStopped, text.DlgBotStopped, w.win)
}

func (w *window) resetCounters() {
	w.phaseLabel.SetText(text.UIPhaseIdle)
	w.baseCounter, w.lastBaseID = 0, ""
	w.basesLabel.SetText(fmtBases(0))
	w.attacksLabel.SetText(fmtAttacks(0))
	w.showSession(sessionTotals{})
}
