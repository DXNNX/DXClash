// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"strings"
	"time"

	"dxclash/internal/adb"
	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/settings"
	"dxclash/internal/status"
	"dxclash/internal/text"
)

const pidofTimeout = 5 * time.Second

type Config struct {
	HeroCount                         int
	TroopCount                        int
	TapsPerTroop                      int
	UseSiegeMachine                   bool
	MinGold, MinElixir, MinDarkElixir int
	MaxGold, MaxElixir, MaxDarkElixir int
	AttackDuration                    float64
}

// attackDuration is the battle length the Attack tab set, in seconds. A
// settings file edited by hand cannot stretch an attack past the ceiling,
// and a missing value falls back to the default rather than to zero.
func (c Config) attackDuration() float64 {
	if c.AttackDuration <= 0 {
		return float64(settings.DefaultAttackDuration())
	}
	return min(c.AttackDuration, float64(settings.MaxAttackDuration))
}

func Run(ctx context.Context, cfg Config) error {
	defer runctl.Recover()
	log.Printf(text.LogBotStart, cfg)

	if adb.Default.Device() == "" && adb.Default.EnsureDevice(false) == "" {
		return errors.New(text.ErrNoDeviceAvailable)
	}
	log.Printf(text.LogBotDevice, adb.Default.Device(), adb.Default.IsBlueStacks())

	if stop := checkStoragesOnStart(ctx, cfg); stop {
		return nil
	}

	attacks := 0
	var session game.Loot
	status.SetSessionLoot(0, 0, 0)
	for {
		stop, err := iteration(ctx, cfg, &attacks, &session)
		if stop {
			return nil
		}
		if err != nil {
			log.Printf(text.LogBotLoopError, err)
			_ = status.WriteStatus(text.StatusErrorRecover, status.Data{
				text.KeyError: err.Error(), text.KeyAttacks: attacks,
			})
			log.Printf(text.LogBotRecovering, attacks)
			runctl.Sleep(ctx, recoverPause)
		}
	}
}

func checkStoragesOnStart(ctx context.Context, cfg Config) (stop bool) {
	if !settings.Load().WallUpgradesEnabled {
		log.Print(text.LogBotFirstCheckNo)
		return false
	}
	log.Print(text.LogBotFirstCheck)
	stop, err := checkStorages(ctx, cfg, 0)
	if err != nil {
		log.Printf(text.LogBotFirstCheckEr, err)
		return false
	}
	return stop
}

func iteration(ctx context.Context, cfg Config, attacks *int, session *game.Loot) (stop bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(runctl.Stopped); ok {
				panic(r)
			}
			log.Printf(text.LogBotPanic, r, debug.Stack())
			err = fmt.Errorf(text.ErrPanic, r)
		}
	}()

	if !isCocRunning() {
		gameClosed(text.MsgCoCNotRunning)
		return true, nil
	}
	log.Print(text.LogBotLoopStart)
	status.SetPhase(text.PhaseStarting)
	start := time.Now()

	// The loop joins the cycle wherever the screen says it is, so the bot
	// can be started mid-battle, on a reward screen or on a scouting
	// screen just as well as on the village.
	var gold, elixir, darkElixir int
	switch where := syncEntry(ctx); where {
	case entryBattle:
		log.Print(text.LogBotJoinBattle)
		status.SetPhase(text.PhaseBattleWait)
		*attacks++
	default:
		if where == entryVillage {
			claimStarBonus(ctx)
			clearVillagePanel(ctx)

			// Zoom out on the village, before the search starts: the
			// camera the search leaves behind is the one the scouting
			// screens inherit.
			zoomOut(ctx)
			openAttackScreen(ctx)
		} else {
			log.Print(text.LogBotJoinScouting)
		}

		var onBase bool
		gold, elixir, darkElixir, onBase = findBase(ctx, cfg, *attacks)
		if !onBase {
			// The search was not looking at scouting screens at all. Clear
			// whatever is up and start the loop over rather than sending an
			// army into a screen that is not a base.
			recoverToVillage(ctx)
			return false, nil
		}

		log.Print(text.LogBotHeroEvent)
		status.SetPhase(text.PhaseAttacking)
		runAttack(ctx, cfg)
		*attacks++
	}

	skipped, closed := waitForAttack(ctx, cfg)
	if closed {
		return true, nil
	}
	settleBattleEnd(ctx)
	*session = session.Add(collectGained())
	status.SetSessionLoot(session.Gold, session.Elixir, session.DarkElixir)
	status.SaveAttack(gold, elixir, darkElixir, skipped, *attacks, "")
	log.Printf(text.LogBotAttackSaved, *attacks, attackOutcome(skipped))

	returnHome(ctx)
	log.Printf(text.LogBotLoopDone, time.Since(start).Seconds())
	runctl.Sleep(ctx, loopStartPause)

	return checkStorages(ctx, cfg, *attacks)
}

// clearVillagePanel closes whatever the village has open - Buildings &
// Heroes, the shop, a building's menu - with a tap on the middle of the
// screen, which lands outside those panels. The attack button underneath
// them is what the next step needs.
func clearVillagePanel(ctx context.Context) {
	status.SetPhase(text.PhaseVillage)
	log.Print(text.LogBotClearPanel)
	adb.Default.Tap(centerTap.X, centerTap.Y)
	runctl.Sleep(ctx, afterPanelTap)
}

func openAttackScreen(ctx context.Context) {
	runctl.Sleep(ctx, loopStartPause)
	for _, p := range attackMenuTaps {
		click(ctx, p)
	}
	runctl.Sleep(ctx, afterMenuPause)
}

func waitForAttack(ctx context.Context, cfg Config) (skipped, closed bool) {
	mon := startMonitor(ctx, cfg.attackDuration())
	defer mon.stop()

	log.Print(text.LogBotAttackWait)
	status.SetPhase(text.PhaseBattleWait)
	start := time.Now()
	lastLook := time.Now()
	for {
		elapsed := time.Since(start).Seconds()
		if elapsed >= cfg.attackDuration() {
			return mon.shouldSkip.Load(), false
		}
		if time.Since(lastLook).Seconds() >= returnHomePoll {
			lastLook = time.Now()
			switch home, pick, claim, err := game.BattleEnding(); {
			case err != nil:
				log.Printf(text.LogBotReturnHomeLookFail, err)
			case claim:
				status.SetPhase(text.PhaseRewardTap)
				// The reward the pick handed over sits on its own screen
				// with a Continue button, and nothing underneath it moves
				// until that button is tapped.
				log.Printf(text.LogBotClaimSeen, elapsed)
				click(ctx, continueTap)
				lastLook = time.Now()
			case pick:
				// An event's reward pick sits over the battle and covers
				// Return Home. The bot waits it out rather than tapping
				// through it, then goes on looking for the end screen.
				log.Printf(text.LogBotPickSeen, elapsed, battleSettlePause)
				runctl.Sleep(ctx, battleSettlePause)
				lastLook = time.Now()
			case home:
				log.Printf(text.LogBotReturnHomeSeen, elapsed)
				return mon.shouldSkip.Load(), false
			}
		}
		if !isCocRunning() {
			gameClosed(text.MsgCoCClosedMidAtk)
			return false, true
		}
		if int(elapsed)%attackLogEvery == 0 {
			log.Printf(text.LogBotAttackTime, elapsed, mon.monitoring.Load(), mon.shouldSkip.Load())
		}
		if mon.shouldSkip.Load() {
			log.Print(text.LogBotSkipTrigger)
			return true, false
		}
		runctl.Sleep(ctx, attackPollInterval)
	}
}

// settleBattleEnd waits out whatever the game is showing over the finished
// battle. The reward pick an event puts up covers the loot the bot is about
// to read, and the Return Home button it is about to tap, so the extra
// wait buys the screen time to resolve rather than tapping blind. The
// reward hand-off screen that follows the pick never resolves on its own:
// its Continue button is tapped until it is gone.
func settleBattleEnd(ctx context.Context) {
	home, pick, claim, err := game.BattleEnding()
	if err != nil {
		log.Printf(text.LogBotSettleLookFail, err)
		return
	}
	if claim {
		clearRewardClaim(ctx)
		return
	}
	if !home && !pick {
		return
	}
	log.Printf(text.LogBotSettleWait, battleSettlePause)
	runctl.Sleep(ctx, battleSettlePause)
	clearRewardClaim(ctx)
}

// clearRewardClaim taps the Continue button on the reward hand-off screen
// until the screen is gone. The reveal animation swallows a tap that lands
// early, so a tap that changes nothing is simply tried again.
func clearRewardClaim(ctx context.Context) {
	status.SetPhase(text.PhaseRewardTap)
	for i := 1; i <= claimTries; i++ {
		seen, err := game.ContinueVisible()
		switch {
		case err != nil:
			log.Printf(text.LogBotClaimLookFail, err)
		case !seen:
			return
		default:
			log.Printf(text.LogBotClaimContinue, i, claimTries)
			click(ctx, continueTap)
		}
		runctl.Sleep(ctx, claimPoll)
	}
	log.Printf(text.LogBotClaimStuck, claimTries)
}

// recoverToVillage gets the bot off whatever end-of-battle screen it
// found itself on and back to the village, so the next loop starts from a
// screen it understands.
func recoverToVillage(ctx context.Context) {
	status.SetPhase(text.PhaseRecovering)
	screen, err := game.CurrentScreen()
	if err != nil {
		log.Printf(text.LogBotRecoverLookFail, err)
	} else {
		log.Printf(text.LogBotRecover, screen)
	}
	settleBattleEnd(ctx)
	returnHome(ctx)
}

func collectGained() game.Loot {
	status.SetPhase(text.PhaseReadingLoot)
	got, err := game.ReadGained()
	if err != nil {
		log.Printf(text.LogBotGainedFail, err)
		return game.Loot{}
	}
	if got.Empty() {
		log.Print(text.LogBotGainedNone)
		return got
	}
	log.Printf(text.LogBotGained, got.Gold, got.Elixir, got.DarkElixir)
	return got
}

func attackOutcome(skipped bool) string {
	if skipped {
		return text.AttackSkipped
	}
	return text.AttackCompleted
}

func returnHome(ctx context.Context) {
	status.SetPhase(text.PhaseReturning)
	log.Print(text.LogBotReturnHome)
	runctl.Sleep(ctx, beforeHomePause)
	for i, t := range homeTaps {
		adb.Default.Tap(t.X, t.Y)
		log.Printf(text.LogBotTapped, t.X, t.Y)
		if i < len(homeTaps)-1 {
			runctl.Sleep(ctx, betweenHomeTaps)
		}
	}
}

func gameClosed(msg string) {
	log.Print(msg)
	status.LogADB([]string{text.TagAutoStop}, text.TagGameClosed, msg, "")
	_ = status.WriteStatus(text.StatusCoCClosed, nil)
}

func isCocRunning() bool {
	res := adb.Default.Shell(pidofTimeout, text.ADBCmdPidof, text.CoCPackage)
	if res == nil || res.ReturnCode != 0 {
		return false
	}
	fields := strings.Fields(string(res.Stdout))
	if len(fields) == 0 {
		return false
	}
	for _, f := range fields {
		if !isDigits(f) {
			return false
		}
	}
	return true
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
