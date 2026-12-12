// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"

	"dxclash/internal/game"
	"dxclash/internal/settings"
	"dxclash/internal/status"
	"dxclash/internal/text"
	"dxclash/internal/wall"
)

func checkStorages(ctx context.Context, cfg Config, attacks int) (stop bool, err error) {
	status.SetPhase(text.PhaseStorages)
	gold, elixir, darkElixir, err := game.CurrentStorages(false)
	if err != nil {
		return false, err
	}
	log.Printf(text.LogStorageCurrent, gold, elixir, darkElixir)
	log.Printf(text.LogStorageMax, cfg.MaxGold, cfg.MaxElixir, cfg.MaxDarkElixir)

	if !allStoragesFull(cfg, gold, elixir, darkElixir) {
		log.Print(text.LogStorageBelowMax)
		return false, nil
	}

	log.Print(text.LogStorageAtMax)
	if done, keepGoing := spendOnWalls(ctx, attacks, spendPlan(cfg, gold, elixir)); done {
		return !keepGoing, nil
	}
	log.Print(text.LogBotStopping)
	_ = status.WriteStatus(text.StatusMaxStorage, nil)
	return true, nil
}

func allStoragesFull(cfg Config, gold, elixir, darkElixir int) bool {
	checked, full := 0, 0
	for _, s := range []struct{ max, have int }{
		{cfg.MaxGold, gold},
		{cfg.MaxElixir, elixir},
		{cfg.MaxDarkElixir, darkElixir},
	} {
		if s.max <= 0 {
			continue
		}
		checked++
		if s.have >= s.max {
			full++
		}
	}
	return checked > 0 && full == checked
}

func spendPlan(cfg Config, gold, elixir int) wall.Spend {
	plan := wall.Spend{
		Gold:   cfg.MaxGold > 0 && gold >= cfg.MaxGold,
		Elixir: cfg.MaxElixir > 0 && elixir >= cfg.MaxElixir,
	}
	if plan.None() {
		return wall.SpendBoth
	}
	return plan
}

func spendOnWalls(ctx context.Context, attacks int, pay wall.Spend) (handled, keepGoing bool) {
	status.SetPhase(text.PhaseWalls)
	s := settings.Load()
	if !s.WallUpgradesEnabled {
		log.Print(text.LogWallDisabled)
		return false, false
	}
	cost := settings.DigitsOnly(s.WallTargetCost, text.DefaultWallTargetCost)
	log.Printf(text.LogWallEnabled, cost)
	res := wall.PerformWallUpgrades(ctx, cost, pay)
	if res.Aborted {
		log.Print(text.LogWallExhausted)
		_ = status.WriteStatus(text.StatusMaxStorage, nil)
		return true, false
	}
	if res.Success && res.TotalUpgrades > 0 {
		log.Printf(text.LogWallDone, res.TotalUpgrades)
		_ = status.WriteStatus(text.StatusWallDone, status.Data{
			text.KeyWallThisSession:   res.TotalUpgrades,
			text.KeyTotalWallUpgrades: status.WallCounter(),
			text.KeyAttacks:           attacks,
		})
		log.Print(text.LogWallContinue)
		return true, true
	}
	log.Print(text.LogWallNonePerormed)
	return false, false
}
