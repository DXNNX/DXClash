// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"testing"

	"dxclash/assets"
	"dxclash/internal/ocr"
	"dxclash/internal/vision"
)

func TestParsePercentage(t *testing.T) {
	cases := map[string]int{
		"47%":  47,
		"479":  47,
		"100%": 100,
		"8%":   8,
		"":     -1,
		"abc":  -1,
	}
	for in, want := range cases {
		if got := ParsePercentage(in); got != want {
			t.Errorf("ParsePercentage(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestDigitReaderOnTemplates(t *testing.T) {
	r, err := ocr.Digits("storage_digits")
	if err != nil {
		t.Fatal(err)
	}
	want := "2580"
	var glyphs []*image.Gray
	width, height := 4, 0
	for _, c := range want {
		img, err := assets.DigitTemplate("storage_digits", int(c-'0'))
		if err != nil {
			t.Fatal(err)
		}
		g := vision.ToGray(img)
		glyphs = append(glyphs, g)
		width += g.Rect.Dx() + 6
		height = max(height, g.Rect.Dy())
	}
	canvas := image.NewGray(image.Rect(0, 0, width, height+4))
	x := 2
	for _, g := range glyphs {

		inv := vision.Invert(vision.Threshold(g, 180))
		for y := 0; y < g.Rect.Dy(); y++ {
			for xx := 0; xx < g.Rect.Dx(); xx++ {
				if inv.GrayAt(xx, y).Y == 255 {
					canvas.SetGray(x+xx, y+2, inv.GrayAt(xx, y))
				}
			}
		}
		x += g.Rect.Dx() + 6
	}
	if got := r.Read(canvas, false); got != want {
		t.Fatalf("Read = %q, want %q", got, want)
	}
}
