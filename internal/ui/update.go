// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"dxclash/internal/text"
	"dxclash/internal/update"
	"dxclash/internal/version"
)

func (w *window) checkForUpdate(ctx context.Context) {
	r, ok := update.Check(ctx)
	if !ok {
		return
	}
	fyne.Do(func() { w.showUpdateDialog(r) })
}

func (w *window) showUpdateDialog(r update.Release) {
	body := fmt.Sprintf(text.DlgUpdateBody, r.Tag, version.Current, releaseSummary(r))
	d := dialog.NewConfirm(text.DlgTitleUpdate, body, func(open bool) {
		if open {
			w.openURL(r.URL)
		}
	}, w.win)
	d.SetConfirmText(text.DlgUpdateOpen)
	d.SetDismissText(text.DlgUpdateLater)
	d.Show()
}

func (w *window) openURL(raw string) {
	u, err := url.Parse(raw)
	if err != nil {
		log.Printf(text.LogUpdateBadURL, raw, err)
		return
	}
	if err := w.app.OpenURL(u); err != nil {
		log.Printf(text.LogUpdateOpenFailed, err)
	}
}

const notesLines = 6

func releaseSummary(r update.Release) string {
	notes := strings.TrimSpace(r.Notes)
	if notes == "" {
		return text.UpdateNoNotes
	}
	lines := strings.Split(strings.ReplaceAll(notes, text.CRLF, text.LF), text.LF)
	if len(lines) > notesLines {
		lines = append(lines[:notesLines], text.UpdateNotesCut)
	}
	return strings.Join(lines, text.LF)
}
