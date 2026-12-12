// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"

	"dxclash/internal/adb"
	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/status"
	"dxclash/internal/text"
)

// findBase walks the scouting screens until one holds enough loot. It is
// not a blind loop: a base that reads empty is as much a sign of a screen
// that is not the scouting screen as of a base with nothing on it, so
// every empty read is checked against what the game is actually showing.
// onBase is false when the bot is somewhere else entirely, and the caller
// has to get back to the village before it searches again.
func findBase(ctx context.Context, cfg Config, attacks int) (gold, elixir, darkElixir int, onBase bool) {
	status.SetPhase(text.PhaseSearching)
	empties := 0
	for {
		gold, elixir, darkElixir = readLootWithRetries(ctx)
		if gold == 0 && elixir == 0 && darkElixir == 0 {
			empties++
			if screen, stray := strayScreen(ctx); stray {
				log.Printf(text.LogFindBaseStray, screen)
				return 0, 0, 0, false
			}
			if empties >= maxEmptyBases {
				log.Printf(text.LogFindBaseEmptyGiveUp, empties)
				return 0, 0, 0, false
			}
		} else {
			empties = 0
		}
		if meetsMinimums(cfg, gold, elixir, darkElixir) {
			log.Print(text.LogLootMeets)
			status.SaveAttack(gold, elixir, darkElixir, false, attacks, status.NewBaseID())
			return gold, elixir, darkElixir, true
		}
		log.Print(text.LogLootBelow)
		status.SaveAttack(gold, elixir, darkElixir, true, attacks, status.NewBaseID())
		adb.Default.Tap(skipTap.X, skipTap.Y)
		log.Printf(text.LogLootSkipTapped, skipTap, skipWait)
		runctl.Sleep(ctx, skipWait)
	}
}

// strayScreen asks what the game is showing when a base reads empty. It
// only reports an end-of-battle screen after seeing it twice: one bad
// screenshot, or a scouting screen caught mid-animation, must not send the
// search home. A look that fails is not a stray screen either.
func strayScreen(ctx context.Context) (game.Screen, bool) {
	first, err := game.CurrentScreen()
	if err != nil {
		log.Printf(text.LogFindBaseLookFail, err)
		return game.ScreenUnknown, false
	}
	if !first.OverBattle() {
		return first, false
	}
	log.Printf(text.LogFindBaseStraySeen, first, strayConfirmPause)
	runctl.Sleep(ctx, strayConfirmPause)
	second, err := game.CurrentScreen()
	if err != nil {
		log.Printf(text.LogFindBaseLookFail, err)
		return game.ScreenUnknown, false
	}
	return second, second.OverBattle()
}

func readLootWithRetries(ctx context.Context) (gold, elixir, darkElixir int) {
	for retry := 0; ; retry++ {
		var err error
		gold, elixir, darkElixir, err = game.ReadLoot()
		if err != nil {
			log.Printf(text.LogLootReadError, err)
			gold, elixir, darkElixir = 0, 0, 0
		}
		log.Printf(text.LogLootScanned, gold, elixir, darkElixir)
		if gold != 0 || elixir != 0 || darkElixir != 0 {
			return gold, elixir, darkElixir
		}
		if retry >= maxLoadRetries {
			log.Print(text.LogLootNoneFound)
			return 0, 0, 0
		}
		wait := baseRetryDelay * float64(retry+1)
		log.Printf(text.LogLootLoading, retry+1, maxLoadRetries, wait)
		runctl.Sleep(ctx, wait)
	}
}

func meetsMinimums(cfg Config, gold, elixir, darkElixir int) bool {
	return gold >= cfg.MinGold && elixir >= cfg.MinElixir && darkElixir >= cfg.MinDarkElixir
}
