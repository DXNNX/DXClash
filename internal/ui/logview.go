// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dxclash/internal/paths"
	"dxclash/internal/text"
)

const (
	// The log grows for as long as the bot runs, so the window shows its
	// tail: the part that explains what the status line is saying now.
	logTailBytes = 512 * 1024
	logTailLines = 2000

	logViewWidth  = 520
	logViewHeight = 320

	logViewRefresh = time.Second
)

// showLog opens the full bot log beside the status line, and keeps it
// following the log while it is open.
func (w *window) showLog() {
	body := widget.NewLabelWithStyle(logTail(), fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	body.Wrapping = fyne.TextWrapWord

	scroll := container.NewVScroll(body)
	scroll.SetMinSize(fyne.NewSize(logViewWidth, logViewHeight))
	scroll.ScrollToBottom()

	follow := widget.NewCheck(text.UILogFollow, nil)
	follow.SetChecked(true)

	refresh := func() {
		body.SetText(logTail())
		if follow.Checked {
			scroll.ScrollToBottom()
		}
	}
	copyBtn := widget.NewButton(text.UILogCopy, func() {
		w.win.Clipboard().SetContent(body.Text)
	})

	d := dialog.NewCustom(text.DlgTitleBotLog, text.DlgClose,
		container.NewBorder(nil, container.NewHBox(follow, copyBtn), nil, nil, scroll), w.win)

	stop := make(chan struct{})
	d.SetOnClosed(func() { close(stop) })
	go w.followLog(stop, refresh)

	d.Resize(fyne.NewSize(logViewWidth, logViewHeight+bottomPadHeight*4))
	d.Show()
}

// followLog re-reads the log on a timer until the window is closed, or the
// app is.
func (w *window) followLog(stop <-chan struct{}, refresh func()) {
	t := time.NewTicker(logViewRefresh)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-w.done:
			return
		case <-t.C:
			fyne.Do(refresh)
		}
	}
}

// logTail reads the end of the bot log. A log too big to show whole is cut
// at a line break, so the window never opens on half a line.
func logTail() string {
	f, err := os.Open(paths.BotLogFile())
	if err != nil {
		if os.IsNotExist(err) {
			return text.UILogEmpty
		}
		return fmt.Sprintf(text.UILogReadFail, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return fmt.Sprintf(text.UILogReadFail, err)
	}
	size := info.Size()
	at := int64(0)
	if size > logTailBytes {
		at = size - logTailBytes
	}
	buf := make([]byte, size-at)
	if _, err := f.ReadAt(buf, at); err != nil {
		return fmt.Sprintf(text.UILogReadFail, err)
	}

	return tailLines(string(buf), at > 0)
}

// tailLines keeps the last logTailLines whole lines of what was read. A
// read that started mid-file drops its first line, which is the half line
// the offset cut through.
func tailLines(s string, partial bool) string {
	if partial {
		if cut := strings.IndexByte(s, '\n'); cut >= 0 {
			s = s[cut+1:]
		}
	}
	s = strings.TrimRight(s, "\n")
	if strings.TrimSpace(s) == "" {
		return text.UILogEmpty
	}
	lines := strings.Split(s, "\n")
	if len(lines) > logTailLines {
		lines = lines[len(lines)-logTailLines:]
	}
	return strings.Join(lines, "\n")
}
