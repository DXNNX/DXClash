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

// checkForUpdate asks GitHub for the latest release and, when it is newer than
// this build, offers to open the release page. It runs off the UI thread and
// says nothing when the check fails or the build is current, so a machine with
// no network just starts the bot as usual.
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

// releaseSummary trims the release notes down to something that fits in a
// dialog. Releases with no notes still get a line telling the user what to do.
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
