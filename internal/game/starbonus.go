// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"strings"

	"dxclash/internal/ocr"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

func StarBonusVisible() (bool, error) {
	img, err := Screenshot()
	if err != nil {
		return false, err
	}
	return ClaimIn(img), nil
}

func ContinueVisible() (bool, error) {
	img, err := Screenshot()
	if err != nil {
		return false, err
	}
	return ContinueIn(img), nil
}

func ClaimIn(img image.Image) bool { return greenLabel(img, ClaimBox, text.WordClaim) }

func ContinueIn(img image.Image) bool { return greenLabel(img, ContinueBox, text.WordContinue) }

func greenLabel(img image.Image, box image.Rectangle, word string) bool {
	if greenShare(img, box) < returnHomeMinGreen {
		return false
	}
	crop := vision.CropGray(img, box)
	proc := vision.Invert(vision.Threshold(vision.ScaleCubic(crop, amountScale), buttonLabelThreshold))
	line, err := ocr.Line(proc, text.WhitelistLetters)
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToUpper(strings.TrimSpace(line)), word)
}
