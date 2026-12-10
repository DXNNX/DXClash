// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fmt"
	"log"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"dxclash/internal/adb"
	"dxclash/internal/text"
)

func (w *window) showEmu(label string, connected bool) {
	w.emuText.Text = label
	if connected {
		w.emuBG.FillColor = green
	} else {
		w.emuBG.FillColor = red
	}
	w.emuText.Refresh()
	w.emuBG.Refresh()
}

func (w *window) refreshADBStatus(every time.Duration) {
	for {
		connected := adb.Default.IsConnected()
		fyne.Do(func() {
			if connected {
				w.showEmu(text.UIConnected, true)
			} else {
				w.showEmu(text.UINotConnected, false)
			}
			w.refreshSetup(connected)
		})
		if !w.sleepOrDone(every) {
			return
		}
	}
}

func (w *window) onEmulatorChange() {
	emuType := emulatorIDs[w.emu.Selected]
	if emuType == "" {
		return
	}
	log.Printf(text.LogUIEmulatorChanged, emuType)
	w.emuText.Text = text.UIConnecting
	w.emuBG.FillColor = orange
	w.emuText.Refresh()
	w.emuBG.Refresh()
	adb.Default.SetDevice("")
	go func() {
		ok := adb.Default.ConnectToEmulator(emuType)
		dev := adb.Default.Device()
		fyne.Do(func() {
			if ok {
				w.showEmu(fmt.Sprintf(text.UIConnectedTo, emuType, dev), true)
				w.refreshSetup(true)
				return
			}
			w.showEmu(fmt.Sprintf(text.UIConnectFailed, emuType), false)
			dialog.ShowInformation(text.DlgTitleConnectFailed, connectFailedMessage(emuType), w.win)
		})
	}()
}

func connectFailedMessage(emuType string) string {
	if emuType == text.EmulatorBlueStacks {
		return text.DlgConnectFailedBlueStacks
	}
	return fmt.Sprintf(text.DlgConnectFailed, emuType, emuType)
}
