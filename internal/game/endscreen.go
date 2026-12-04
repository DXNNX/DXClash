// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"strings"

	"dxclash/internal/ocr"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

var ReturnHomeBox = vision.Rect(830, 876, 1092, 992)

func ReturnHomeVisible() (bool, error) {
	img, err := Screenshot()
	if err != nil {
		return false, err
	}
	return ReturnHomeIn(img), nil
}

func ReturnHomeIn(img image.Image) bool {
	if greenShare(img, ReturnHomeBox) < returnHomeMinGreen {
		return false
	}
	crop := vision.CropGray(img, ReturnHomeBox)
	proc := vision.Threshold(vision.ScaleCubic(crop, amountScale), returnHomeThreshold)
	line, err := ocr.Line(vision.DarkTextOnLight(proc), text.WhitelistLetters)
	if err != nil || strings.TrimSpace(line) == "" {
		return true
	}
	return strings.Contains(strings.ToUpper(line), text.WordReturnHome)
}

func greenShare(img image.Image, box image.Rectangle) float64 {
	box = box.Intersect(img.Bounds())
	if box.Empty() {
		return 0
	}
	hits := 0
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
			if g8 > buttonGreenMinG && g8 < buttonGreenMaxG &&
				r8 > buttonGreenMinR && r8 < buttonGreenMaxR && b8 < buttonGreenMaxB {
				hits++
			}
		}
	}
	return float64(hits) / float64(box.Dx()*box.Dy())
}
