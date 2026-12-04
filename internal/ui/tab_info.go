// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dxclash/internal/text"
	"dxclash/internal/update"
	"dxclash/internal/version"
)

func (w *window) infoTab() fyne.CanvasObject {
	heading := widget.NewLabelWithStyle(
		text.UIWindowTitle, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	ver := widget.NewLabelWithStyle(
		fmt.Sprintf(text.UIInfoVersion, version.Current),
		fyne.TextAlignCenter, fyne.TextStyle{Monospace: true})
	tagline := widget.NewLabelWithStyle(
		text.UIInfoTagline, fyne.TextAlignCenter, fyne.TextStyle{})
	tagline.Wrapping = fyne.TextWrapWord

	github := widget.NewButton(text.UIInfoGitHubButton, func() {
		w.openURL(text.UIInfoGitHubURL)
	})
	githubRow := container.NewVBox(
		bold(text.UIInfoGitHubLabel), container.NewCenter(github))

	// A Discord username is not a link: nothing opens a profile from a handle,
	// so it is shown as plain text.
	discordRow := widget.NewLabelWithStyle(
		fmt.Sprintf(text.UIInfoDiscord, text.UIInfoDiscordHandle),
		fyne.TextAlignCenter, fyne.TextStyle{Monospace: true})

	w.checkBtn = widget.NewButton(text.UIInfoCheckButton, nil)
	w.checkBtn.OnTapped = func() { w.manualUpdateCheck() }

	copyright := widget.NewLabelWithStyle(
		text.UIInfoCopyright, fyne.TextAlignCenter, fyne.TextStyle{Italic: true})

	return container.NewVBox(
		heading, ver, tagline,
		widget.NewSeparator(),
		githubRow,
		discordRow,
		widget.NewSeparator(),
		container.NewCenter(w.checkBtn),
		copyright,
	)
}

// manualUpdateCheck answers either way, unlike the silent check at startup:
// someone who pressed the button is owed a result.
func (w *window) manualUpdateCheck() {
	w.checkBtn.SetText(text.UIInfoChecking)
	w.checkBtn.Disable()
	go func() {
		r, err := update.Latest(context.Background())
		fyne.Do(func() {
			w.checkBtn.SetText(text.UIInfoCheckButton)
			w.checkBtn.Enable()
			switch {
			case err != nil:
				dialog.ShowInformation(
					text.DlgTitleCheckError, text.UIInfoCheckFailed, w.win)
			case update.Newer(version.Current, r.Tag):
				w.showUpdateDialog(r)
			default:
				dialog.ShowInformation(text.DlgTitleUpToDate,
					fmt.Sprintf(text.UIInfoUpToDate, version.Current), w.win)
			}
		})
	}()
}
