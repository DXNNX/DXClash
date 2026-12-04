// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"

	"dxclash/assets"
	"dxclash/internal/adb"
	"dxclash/internal/attack"
	"dxclash/internal/paths"
	"dxclash/internal/runctl"
	"dxclash/internal/text"
)

func runAttack(ctx context.Context, cfg Config) {
	a, err := attack.Load(paths.ExeDir(), text.AttackDefault)
	if err != nil {
		log.Printf(text.LogHeroScriptError, err)
		return
	}
	log.Printf(text.LogAttackLoaded, a.Name, len(a.Army), a.Heroes(), cfg.HeroCount)

	actions := attack.Compile(a, attack.Army{
		Troops: cfg.TroopCount,
		Siege:  cfg.UseSiegeMachine,
		Heroes: cfg.HeroCount,
		Taps:   cfg.TapsPerTroop,
	})
	for i, act := range actions {
		runAction(ctx, act)
		if i%actionLogEvery == 0 {
			log.Printf(text.LogHeroProgress, i+1, len(actions))
		}
	}
	log.Printf(text.LogHeroScriptDone, cfg.HeroCount, len(actions))
}

func runAction(ctx context.Context, a assets.Action) {
	switch a.Type {
	case text.ActionSwipe:
		adb.Default.Swipe(a.X1, a.Y1, a.X2, a.Y2, a.Duration)
		runctl.Sleep(ctx, max(float64(a.Duration)/millisPerSecond, minSwipePause))
	case text.ActionTap:
		adb.Default.Tap(a.X, a.Y)
		runctl.Sleep(ctx, tapPause)
	}
}
