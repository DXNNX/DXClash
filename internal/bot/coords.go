// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import "image"

const (
	loopStartPause = 2.0
	afterMenuPause = 5.0
	skipWait       = 4.0

	baseRetryDelay     = 0.7
	maxLoadRetries     = 6
	recoverPause       = 5.0
	beforeHomePause    = 3.0
	betweenHomeTaps    = 4.0
	attackPollInterval = 1.0

	// An event can hang a "Pick a Reward!" banner over the end of a battle,
	// and the reward cards cover both the loot numbers and Return Home. The
	// bot gives the screen this long whenever that banner or the Return Home
	// button is up, before it reads anything off it.
	battleSettlePause = 15.0
	returnHomePoll    = 10.0

	// The reward an event hands over after the pick lands on its own screen
	// with a Continue button; nothing underneath it moves until that button
	// is tapped, so the bot taps it until the screen is gone.
	claimPoll  = 2.0
	claimTries = 6

	// A base that reads empty is checked against the screen the game is
	// actually showing, and an end-of-battle screen is confirmed on a
	// second look before the search gives up. maxEmptyBases caps a search
	// that reads nothing on any screen the bot can name.
	strayConfirmPause = 2.0
	maxEmptyBases     = 8

	// The bot can be started on any screen. syncTries bounds the screens it
	// will clear before it gives up and runs the village steps anyway; each
	// pass dismisses one screen, so the cycle is a handful at most.
	syncTries = 8
	syncPoll  = 2.0

	// A tap on the middle of the village closes a panel left open, and the
	// panel slides away before the attack button is tapped.
	afterPanelTap = 2.0

	afterZoomPause = 1.0

	// Star Bonus: every step waits at least starBonusAction, since the
	// reward screens animate and a tap that lands early is swallowed. The
	// village gets villageSettlePause to finish loading after a battle
	// before the bot even looks for the Claim button.
	villageSettlePause = 6.0
	starBonusAction    = 3.0
	afterClaimPause    = 5.0
	betweenRewardTaps  = starBonusAction
	rewardTaps         = 4

	// Continue is polled rather than tapped blind: it appears whenever the
	// reveal animation ends, and the poll keeps going until it is gone.
	continuePoll  = starBonusAction
	continueTries = 20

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
