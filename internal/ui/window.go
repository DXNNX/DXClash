// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dxclash/assets"
	"dxclash/internal/status"
	"dxclash/internal/text"
)

const (
	windowWidth  = 600
	windowHeight = 460

	adbRefreshInterval = 15 * time.Second

	statusPollInterval = time.Second

	reconnectCooldown = 5 * time.Second

	wallCostWidth = 140
	tapsWidth     = 70
	timeWidth     = 56
	labelColWidth = 140

	sectionGap = 10

	bottomPadHeight = 24
	fieldHeight     = 36

	lootColumns = 3
)

var emulatorIDs = map[string]string{
	text.EmulatorNameMuMu:       text.EmulatorMuMu,
	text.EmulatorNameBlueStacks: text.EmulatorBlueStacks,
}

var emulatorOptions = []string{text.EmulatorNameMuMu, text.EmulatorNameBlueStacks}

type window struct {
	app fyne.App
	win fyne.Window

	emuBG   *canvas.Rectangle
	emuText *canvas.Text
	emu     *widget.RadioGroup

	startBtn, stopBtn *widget.Button
	restoreBtn        *widget.Button
	checkBtn          *widget.Button

	baseRow                           *fyne.Container
	goldLabel, elixirLabel, darkLabel *widget.Label
	attackIcon, skipIcon              *canvas.Image

	wallRow                                 *fyne.Container
	sessionRow                              *fyne.Container
	sessionGold, sessionElixir, sessionDark *widget.Label
	basesLabel                              *widget.Label
	statusLabel                             *widget.Label
	attacksLabel                            *widget.Label
	wallLabel                               *widget.Label

	minGold, minElixir, minDark *widget.Entry
	maxGold, maxElixir, maxDark *widget.Entry
	useGold, useElixir, useDark *widget.Check
	heroes, troops              *widget.RadioGroup
	siege                       *widget.Check
	wallEnabled                 *widget.Check
	wallCost, troopTaps         *widget.Entry
	attackMin, attackSec        *widget.Entry
	attackHint                  *widget.Label

	setupRows                             *fyne.Container
	stepConnect, stepConfigure, stepStart *stepRow

	botControls []fyne.Disableable
	loading     bool

	botCancel   context.CancelFunc
	baseCounter int
	lastBaseID  string
	lastConnect time.Time

	done chan struct{}
}

func Run() {
	a := app.NewWithID(text.UIAppID)
	a.Settings().SetTheme(dxTheme{})
	if png, err := assets.Read(text.AssetIcon); err == nil {
		a.SetIcon(fyne.NewStaticResource(text.AssetIcon, png))
	}
	w := &window{app: a, win: a.NewWindow(text.UIWindowTitle), done: make(chan struct{})}
	w.win.Resize(fyne.NewSize(windowWidth, windowHeight))
	w.win.SetFixedSize(true)

	w.win.SetContent(container.NewAppTabs(
		container.NewTabItem(text.UITabMain, w.mainTab()),
		container.NewTabItem(text.UITabAttack, w.attackTab()),
		container.NewTabItem(text.UITabInfo, w.infoTab()),
	))
	w.loadSettings()
	if w.setupShowing() {
		w.statusLabel.Hide()
	}
	status.Clear()
	w.setBotControls(true)
	w.win.SetCloseIntercept(func() {
		close(w.done)
		w.killBot()
		status.Clear()
		w.win.Close()
	})
	go w.refreshADBStatus(adbRefreshInterval)
	go w.pollStatus(statusPollInterval)
	go w.checkForUpdate(context.Background())
	w.win.ShowAndRun()
}

func bold(label string) *widget.Label {
	return widget.NewLabelWithStyle(label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func centered(o fyne.CanvasObject) fyne.CanvasObject { return container.NewCenter(o) }

func sized(o fyne.CanvasObject, w, h float32) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(w, h), o)
}

func (w *window) sleepOrDone(d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-w.done:
		return false
	}
}
