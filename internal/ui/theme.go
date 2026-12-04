// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var (
	darkBG     = rgb(0x18, 0x1A, 0x1B)
	lighterBtn = rgb(0x2E, 0x32, 0x36)
	hoverBtn   = rgb(0x2B, 0x6F, 0xE2)
	// Fyne paints the hover colour over the widget, so an opaque one hides the
	// label underneath. This tints instead.
	hoverTint = rgba(0x2B, 0x6F, 0xE2, 0x55)
	textColor = rgb(0xF5, 0xF7, 0xFA)
	inputBG   = rgb(0x23, 0x26, 0x29)
	green     = rgb(0x16, 0xA3, 0x4A)
	red       = rgb(0xDC, 0x26, 0x26)
	orange    = rgb(0xF5, 0x9E, 0x0B)
)

func rgb(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 0xFF} }

func rgba(r, g, b, a uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: a} }

type dxTheme struct{}

func (dxTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return darkBG
	case theme.ColorNameButton:
		return lighterBtn
	case theme.ColorNamePrimary, theme.ColorNameFocus:
		return hoverBtn
	case theme.ColorNameHover:
		return hoverTint
	case theme.ColorNameForeground:
		return textColor
	case theme.ColorNameInputBackground:
		return inputBG
	}
	return theme.DefaultTheme().Color(n, theme.VariantDark)
}

func (dxTheme) Font(s fyne.TextStyle) fyne.Resource     { return theme.DefaultTheme().Font(s) }
func (dxTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }
func (dxTheme) Size(n fyne.ThemeSizeName) float32       { return theme.DefaultTheme().Size(n) }
