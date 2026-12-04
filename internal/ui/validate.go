// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dxclash/internal/settings"
	"dxclash/internal/text"
)

type maxField struct {
	label   string
	checked bool
	value   int
}

func checkedButZero(fields []maxField) []string {
	var bad []string
	for _, f := range fields {
		if f.checked && f.value <= 0 {
			bad = append(bad, f.label)
		}
	}
	return bad
}

func entryAmount(e *widget.Entry) int {
	n, _ := strconv.Atoi(settings.DigitsOnly(e.Text, text.DefaultAmount))
	return n
}

func (w *window) maxFields() []maxField {
	return []maxField{
		{text.LabelMaxGold, w.useGold.Checked, entryAmount(w.maxGold)},
		{text.LabelMaxElixir, w.useElixir.Checked, entryAmount(w.maxElixir)},
		{text.LabelMaxDark, w.useDark.Checked, entryAmount(w.maxDark)},
	}
}

func (w *window) warnIfMaxNotSet() bool {
	bad := checkedButZero(w.maxFields())
	if len(bad) == 0 {
		return false
	}
	dialog.ShowInformation(text.DlgTitleMaxNotSet,
		fmt.Sprintf(text.DlgMaxNotSet, strings.Join(bad, text.MaxNotSetSeparator)), w.win)
	return true
}
