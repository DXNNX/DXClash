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

func findBase(ctx context.Context, cfg Config, attacks int) (gold, elixir, darkElixir int) {
	for {
		gold, elixir, darkElixir = readLootWithRetries(ctx)
		if meetsMinimums(cfg, gold, elixir, darkElixir) {
			log.Print(text.LogLootMeets)
			status.SaveAttack(gold, elixir, darkElixir, false, attacks, status.NewBaseID())
			return gold, elixir, darkElixir
		}
		log.Print(text.LogLootBelow)
		status.SaveAttack(gold, elixir, darkElixir, true, attacks, status.NewBaseID())
		adb.Default.Tap(skipTap.X, skipTap.Y)
		log.Printf(text.LogLootSkipTapped, skipTap, skipWait)
		runctl.Sleep(ctx, skipWait)
	}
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
