// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"strings"

	"dxclash/internal/ocr"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

// PickRewardBox covers the red "Pick a Reward!" banner an event hangs over
// the battle. It sits above the reward cards, which cover the loot numbers
// and the Return Home button underneath them.
var PickRewardBox = vision.Rect(620, 148, 1300, 216)

func PickRewardVisible() (bool, error) {
	img, err := Screenshot()
	if err != nil {
		return false, err
	}
	return PickRewardIn(img), nil
}

func PickRewardIn(img image.Image) bool {
	if redShare(img, PickRewardBox) < pickRewardMinRed {
		return false
	}
	return labelReads(img, PickRewardBox, text.WordPick)
}

// BattleEnding reports what the game is showing over the battle: the Return
// Home button that follows a finished attack, the reward pick an event hangs
// over one, and the reward hand-off screen that follows the pick, whose
// Continue button has to be tapped before Return Home is reachable. One
// screenshot answers all three.
func BattleEnding() (home, pick, claim bool, err error) {
	img, err := Screenshot()
	if err != nil {
		return false, false, false, err
	}
	return ReturnHomeIn(img), PickRewardIn(img), ContinueIn(img), nil
}

// BattleEndingVisible is BattleEnding for callers that only need to know
// whether any of them is up.
func BattleEndingVisible() (bool, error) {
	home, pick, claim, err := BattleEnding()
	return home || pick || claim, err
}

// labelReads OCRs a button or banner caption: light lettering on a colored
// field, which thresholds to white text the reader wants inverted.
func labelReads(img image.Image, box image.Rectangle, word string) bool {
	crop := vision.CropGray(img, box)
	proc := vision.Invert(vision.Threshold(vision.ScaleCubic(crop, amountScale), buttonLabelThreshold))
	line, err := ocr.Line(proc, text.WhitelistLetters)
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToUpper(strings.TrimSpace(line)), word)
}

func redShare(img image.Image, box image.Rectangle) float64 {
	box = box.Intersect(img.Bounds())
	if box.Empty() {
		return 0
	}
	hits := 0
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
			if r8 > bannerRedMinR && g8 < bannerRedMaxGB && b8 < bannerRedMaxGB &&
				r8 > g8*bannerRedRatio && r8 > b8*bannerRedRatio {
				hits++
			}
		}
	}
	return float64(hits) / float64(box.Dx()*box.Dy())
}
