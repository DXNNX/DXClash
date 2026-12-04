// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package wall

import (
	"context"
	"log"
	"strconv"

	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/text"
)

type Result struct {
	Success         bool
	Reason          string
	GoldCompleted   int
	ElixirCompleted int
	TotalUpgrades   int
	Aborted         bool
}

func commas(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + text.ThousandsSeparator + s[i:]
	}
	return s
}

type Spend struct {
	Gold   bool
	Elixir bool
}

var SpendBoth = Spend{Gold: true, Elixir: true}

func (s Spend) None() bool { return !s.Gold && !s.Elixir }

func PerformWallUpgrades(ctx context.Context, targetCost string, pay Spend) Result {
	log.Printf(text.LogWallIntStart, targetCost)
	log.Printf(text.LogWallIntPlan, pay.Gold, pay.Elixir)
	if pay.None() {
		return Result{Reason: text.ReasonNoPayment}
	}

	gold, elixir, _, err := game.CurrentStorages(false)
	if err != nil {
		log.Printf(text.LogWallIntResErr, err)
	}
	if gold == 0 && elixir == 0 {
		log.Print(text.LogWallIntNoRes)
		return Result{Reason: text.ReasonNoResources}
	}

	cost := digitsInt(targetCost)
	goldUp, elixirUp := 0, 0
	if cost > 0 {
		goldUp, elixirUp = gold/cost, elixir/cost
	}
	if !pay.Gold {
		log.Printf(text.LogWallIntSkipRes, text.ResourceGold)
		goldUp = 0
	}
	if !pay.Elixir {
		log.Printf(text.LogWallIntSkipRes, text.ResourceElixir)
		elixirUp = 0
	}
	log.Printf(text.LogWallIntBudget, commas(gold), goldUp, commas(elixir), elixirUp, commas(cost))
	if goldUp+elixirUp == 0 {
		log.Print(text.LogWallIntNoBudget)
		return Result{Reason: text.ReasonInsufficientResources}
	}

	res := Result{Success: true}
	target := strconv.Itoa(cost)
	res.GoldCompleted, res.Aborted = spend(ctx, target, goldUp, text.ResourceGold)
	res.TotalUpgrades += res.GoldCompleted
	if !res.Aborted {
		var aborted bool
		res.ElixirCompleted, aborted = spend(ctx, target, elixirUp, text.ResourceElixir)
		res.TotalUpgrades += res.ElixirCompleted
		res.Aborted = aborted
	}

	tap(ctx, centerTap)
	log.Printf(text.LogWallIntComplete, res.TotalUpgrades)
	return res
}

func spend(ctx context.Context, target string, budget int, resource string) (completed int, aborted bool) {
	if budget <= 0 {
		return 0, false
	}
	log.Printf(text.LogWallIntAttempting, budget, resource)
	return performMultiple(ctx, target, budget, resource)
}

func performMultiple(ctx context.Context, target string, maxUpgrades int, resource string) (completed int, aborted bool) {
	for attempt := 1; attempt <= maxUpgrades; attempt++ {
		log.Printf(text.LogWallIntAttempt, resource, attempt, maxUpgrades)
		res := searchWithRetries(ctx, target, resource)
		if len(res.Matches) == 0 {
			log.Printf(text.LogWallIntNoneFound, resource, attempt)
			return completed, res.Aborted
		}
		completed++
		log.Printf(text.LogWallIntOK, resource, attempt, completed, maxUpgrades)
	}
	log.Printf(text.LogWallIntSeqDone, resource, completed, maxUpgrades)
	return completed, false
}

func searchWithRetries(ctx context.Context, target, resource string) SearchResult {
	var res SearchResult
	for try := 1; try <= maxSearchRestarts; try++ {
		res = FindValueInUpgrade(ctx, target, searchScrolls, 1, resource)
		if len(res.Matches) > 0 || !res.Aborted {
			return res
		}
		log.Printf(text.LogWallIntRestart, try, maxSearchRestarts)
		runctl.Sleep(ctx, retryPause)
	}
	return res
}
