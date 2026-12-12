// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"
	"time"

	"dxclash/internal/adb"
	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/status"
	"dxclash/internal/text"
)

// claimStarBonus clears the Star Bonus screen the game puts up when the
// bot lands back on the village. Every step waits out an animation, so
// the pauses are deliberate rather than defensive.
func claimStarBonus(ctx context.Context) {
	log.Printf(text.LogStarBonusSettle, villageSettlePause)
	runctl.Sleep(ctx, villageSettlePause)

	seen, err := game.StarBonusVisible()
	if err != nil {
		log.Printf(text.LogStarBonusLookFail, err)
		return
	}
	if !seen {
		log.Print(text.LogStarBonusNone)
		return
	}

	log.Print(text.LogStarBonusFound)
	status.SetPhase(text.PhaseStarBonus)
	start := time.Now()

	click(ctx, claimTap)
	log.Printf(text.LogStarBonusClaimed, afterClaimPause)
	runctl.Sleep(ctx, afterClaimPause)

	for i := 1; i <= rewardTaps; i++ {
		adb.Default.Tap(centerTap.X, centerTap.Y)
		log.Printf(text.LogStarBonusReveal, i, rewardTaps, centerTap.X, centerTap.Y)
		runctl.Sleep(ctx, betweenRewardTaps)
	}

	tapContinue(ctx)
	log.Printf(text.LogStarBonusDone, time.Since(start).Seconds())
}

// tapContinue waits for the Continue button instead of tapping where it
// ought to be: the reveal animation decides when it shows up. It keeps
// looking until the button is gone, so a tap the game swallows is simply
// tried again on the next pass.
func tapContinue(ctx context.Context) {
	tapped := false
	for i := 1; i <= continueTries; i++ {
		seen, err := game.ContinueVisible()
		switch {
		case err != nil:
			log.Printf(text.LogStarBonusContFail, err)
		case seen:
			log.Printf(text.LogStarBonusContinue, i, continueTries)
			click(ctx, continueTap)
			tapped = true
		case tapped:
			log.Print(text.LogStarBonusContGone)
			return
		default:
			log.Printf(text.LogStarBonusContWait, i, continueTries, continuePoll)
		}
		runctl.Sleep(ctx, continuePoll)
	}

	if tapped {
		log.Printf(text.LogStarBonusContStuck, continueTries)
		return
	}
	log.Printf(text.LogStarBonusContMissing, continueTries)
}
