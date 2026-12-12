// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import "dxclash/internal/vision"

const (
	lootThreshold uint8 = 225

	fallbackThreshold uint8 = 150

	percentThreshold uint8 = 150

	amountScale  = 2
	percentScale = 3

	maxDigits = 12

	gainedThreshold uint8 = 150

	returnHomeThreshold uint8 = 200

	buttonLabelThreshold uint8 = 230
	returnHomeMinGreen         = 0.18

	buttonGreenMinR = 80
	buttonGreenMaxR = 190
	buttonGreenMinG = 140
	buttonGreenMaxG = 235
	buttonGreenMaxB = 110

	// A scouting screen is told apart from a village by the loot on offer.
	// A village with a panel open - Buildings & Heroes, the shop - puts
	// small numbers where the loot panel sits, and a handful of gold is
	// not a base: real loot runs to thousands.
	minScoutGold   = 1000
	minScoutElixir = 1000
	minScoutDark   = 100

	// The reward banner is a saturated red; the gate keeps the reader off
	// every screen that has no banner on it.
	pickRewardMinRed = 0.25
	bannerRedMinR    = 110
	bannerRedMaxGB   = 110
	bannerRedRatio   = 2
)

var (
	GoldCropBox       = vision.Rect(94, 132, 268, 171)
	ElixirCropBox     = vision.Rect(94, 194, 268, 232)
	DarkElixirCropBox = vision.Rect(94, 256, 214, 294)
)

var (
	MyGoldCropBox       = vision.Rect(1616, 40, 1830, 75)
	MyElixirCropBox     = vision.Rect(1616, 115, 1830, 150)
	MyDarkElixirCropBox = vision.Rect(1678, 181, 1836, 228)
)

var (
	ClaimBox    = vision.Rect(930, 805, 1075, 885)
	ContinueBox = vision.Rect(815, 885, 1070, 950)
)

var PercentageCropBox = vision.Rect(1768, 787, 1895, 837)

var (
	GainedGoldBox   = vision.Rect(780, 470, 1010, 525)
	GainedElixirBox = vision.Rect(780, 550, 1010, 605)
	GainedDarkBox   = vision.Rect(780, 625, 1010, 675)
)
