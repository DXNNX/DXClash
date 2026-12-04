// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package wall

import (
	"image"

	"dxclash/internal/vision"
)

const (
	tapDelay      = 0.2
	stepDelay     = 1.0
	swipePause    = 0.45
	settlePause   = 0.35
	menuOpenPause = 0.8
	beforeUpgrade = 0.18
	afterUpgrade  = 0.28
	retryPause    = 1.0
)

const (
	maxWallScrolls = 8

	maxSearchRestarts = 3

	searchScrolls = 20
)

const (
	listThreshold uint8 = 180
	listScale           = 2

	rowThreshold  = 30
	minConfidence = 0.3

	minPriceDigits = 4

	digitishRatio = 0.5
)

var scrollSwipe = swipeSpec{X1: 1666, Y1: 802, X2: 1685, Y2: 324, DurationMs: 724}

type swipeSpec struct {
	X1, Y1, X2, Y2 int
	DurationMs     int
}

var (
	buildMenuTap     = image.Pt(1795, 960)
	goldUpgradeTap   = image.Pt(492, 951)
	elixirUpgradeTap = image.Pt(702, 951)
	confirmTap       = image.Pt(1343, 935)
	exitMenuTap      = image.Pt(1888, 32)

	centerTap = image.Pt(960, 540)
)

var targetRegion = vision.Rect(1485, 70, 1890, 955)
