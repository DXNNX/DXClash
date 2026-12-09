// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import "image"

const (
	attackDuration = 185.0
	loopStartPause = 2.0
	afterMenuPause = 5.0
	skipWait       = 4.0

	baseRetryDelay     = 0.7
	maxLoadRetries     = 6
	recoverPause       = 5.0
	beforeHomePause    = 3.0
	betweenHomeTaps    = 4.0
	attackPollInterval = 1.0
	returnHomePoll     = 10.0

	afterZoomPause = 1.0

	afterClaimPause   = 5.0
	betweenRewardTaps = 3.0
	rewardTaps        = 4

	clickPause      = 1.0
	tapPause        = 0.2
	minSwipePause   = 0.2
	monitorInterval = 10.0
	endBattlePause  = 3.0
)

// Pinch gap, as a fraction of the screen's long side. The fingers start
// together and spread apart, which is the direction that widens the view
// on this emulator. One pinch per attack; raise pinchRepeats to reach the
// widest view in a single pass from a close-in camera.
const (
	pinchFrom    = 0.02
	pinchTo      = 0.30
	pinchSteps   = 24
	pinchRepeats = 1
)

const (
	attackLogEvery  = 10
	actionLogEvery  = 10
	millisPerSecond = 1000
)

var (
	attackMenuTaps = []image.Point{
		image.Pt(125, 956),
		image.Pt(315, 796),
		image.Pt(1704, 959),
	}
	skipTap  = image.Pt(1765, 772)
	homeTaps = []image.Point{
		image.Pt(960, 934),
		image.Pt(961, 934),
	}

	claimTap    = image.Pt(957, 845)
	centerTap   = image.Pt(960, 540)
	continueTap = image.Pt(942, 917)

	endBattleTap  = image.Pt(151, 806)
	confirmEndTap = image.Pt(1135, 709)
)
