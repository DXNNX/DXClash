// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"
	"time"

	"dxclash/internal/adb"
	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/text"
)

func claimStarBonus(ctx context.Context) {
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

func tapContinue(ctx context.Context) {
	switch seen, err := game.ContinueVisible(); {
	case err != nil:
		log.Printf(text.LogStarBonusContFail, err)
	case seen:
		log.Print(text.LogStarBonusContinue)
	default:
		log.Printf(text.LogStarBonusNoCont, continueTap)
	}
	click(ctx, continueTap)
}
