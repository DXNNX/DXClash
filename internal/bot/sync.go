// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"

	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/text"
)

// entry is where a loop joins the attack cycle. The bot is started by a
// person, at whatever moment they press the button, so the cycle has no
// fixed first step: it reads the screen and picks the step that matches.
type entry int

const (
	// entryVillage is the ordinary start: the village, or anything the bot
	// cannot name, which the village steps are safe to run on.
	entryVillage entry = iota
	entryScouting
	entryBattle
)

// syncEntry clears whatever is on screen when the loop starts and says
// where to join the cycle. Reward screens are dismissed, a finished battle
// is sent home, and a battle or a scouting screen already up is joined
// where it stands instead of being tapped through.
func syncEntry(ctx context.Context) entry {
	for i := 1; i <= syncTries; i++ {
		screen, err := game.CurrentScreen()
		if err != nil {
			log.Printf(text.LogSyncLookFail, err)
			runctl.Sleep(ctx, syncPoll)
			continue
		}
		log.Printf(text.LogSyncSeen, i, syncTries, screen)
		switch screen {
		case game.ScreenBattle:
			return entryBattle
		case game.ScreenScouting:
			return entryScouting
		case game.ScreenPickReward:
			// The game picks for the player once the timer runs out.
			runctl.Sleep(ctx, battleSettlePause)
		case game.ScreenRewardClaim:
			clearRewardClaim(ctx)
		case game.ScreenStarBonus:
			claimStarBonus(ctx)
		case game.ScreenBattleEnd:
			returnHome(ctx)
			runctl.Sleep(ctx, villageSettlePause)
		default:
			return entryVillage
		}
	}
	log.Printf(text.LogSyncGiveUp, syncTries)
	return entryVillage
}
