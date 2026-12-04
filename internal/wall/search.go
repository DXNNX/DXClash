// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package wall

import (
	"context"
	"fmt"
	"log"
	"strings"

	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/status"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

type SearchResult struct {
	Matches  []int
	Upgraded int
	Aborted  bool
}

type search struct {
	ctx          context.Context
	targetDigits string
	targetNorm   string
	resource     string
	maxUpgrades  int
	scrollCap    int
	upgraded     int
	matches      []int
}

func (s *search) limited() bool { return s.maxUpgrades > 0 }

func (s *search) quotaReached() bool { return s.limited() && s.upgraded >= s.maxUpgrades }

func FindValueInUpgrade(ctx context.Context, target string, maxScrolls, maxUpgrades int, resource string) SearchResult {
	s := &search{
		ctx:          ctx,
		targetDigits: digitsOnly(target),
		targetNorm:   strings.ToLower(strings.TrimSpace(target)),
		resource:     normalizeResource(resource),
		maxUpgrades:  maxUpgrades,
		scrollCap:    scrollCap(maxScrolls),
	}
	return s.run()
}

func scrollCap(requested int) int {
	if requested > 0 && requested < maxWallScrolls {
		return requested
	}
	return maxWallScrolls
}

func (s *search) run() SearchResult {
	openBuildMenu(s.ctx)
	if img, err := game.Screenshot(); err == nil {
		saveShot(text.FileWallInitial, img, text.LogWallSaveInitFail)
	}

	rows := scanAreaItems(targetRegion)
	if m := matchRows(rows, s.targetDigits, s.targetNorm); len(m) > 0 {
		log.Printf(text.LogWallInitMatches, m)
		s.upgradeRows(rows, m)
	}

	var prevKey string
	for counter := 1; !s.quotaReached() && counter <= s.scrollCap; counter++ {
		log.Printf(text.LogWallScanLoop, counter, s.upgraded)
		scrollList(s.ctx)
		runctl.Sleep(s.ctx, settlePause)
		s.saveSwipeShots(counter)

		rows = scanAreaItems(targetRegion)
		if len(rows) == 0 {
			log.Print(text.LogWallNoRows)
			continue
		}
		if !hasDigitRow(rows) {
			log.Print(text.LogWallNoDigitRows)
			continue
		}
		if key := rowKey(rows); key == prevKey {
			log.Print(text.LogWallRowsSame)
			if !s.limited() || s.quotaReached() {
				log.Print(text.LogWallRowsSameStop)
				break
			}
			prevKey = key
		} else {
			prevKey = key
		}

		m := matchRows(rows, s.targetDigits, s.targetNorm)
		if len(m) == 0 {
			log.Printf(text.LogWallNoMatches, counter)
			continue
		}
		log.Printf(text.LogWallSwipeMatches, counter, m)
		if s.upgradeRows(rows, m) {
			return s.result()
		}
	}
	if s.quotaReached() {
		log.Printf(text.LogWallSuccess, s.upgraded, s.maxUpgrades)
	} else {
		log.Printf(text.LogWallScrollLimit, s.scrollCap, s.upgraded)
	}

	log.Printf(text.LogWallScanDone, s.upgraded)
	if !s.quotaReached() {
		log.Print(text.LogWallNotFound)
		tap(s.ctx, exitMenuTap)
		runctl.Sleep(s.ctx, stepDelay)
	}
	return s.result()
}

func (s *search) result() SearchResult {
	return SearchResult{Matches: s.matches, Upgraded: s.upgraded, Aborted: s.upgraded == 0}
}

func (s *search) upgradeRows(rows [][]Item, matches []int) bool {
	for _, mi := range matches {
		if s.quotaReached() {
			log.Printf(text.LogWallMaxUpgrades, s.maxUpgrades)
			return true
		}
		item := pickPriceItem(rows[mi], s.targetDigits)
		log.Printf(text.LogWallTapping, item.XC, item.Y)
		tap(s.ctx, pointOf(item))
		runctl.Sleep(s.ctx, beforeUpgrade)
		performUpgradeSequence(s.ctx, s.resource)
		runctl.Sleep(s.ctx, afterUpgrade)
		s.upgraded++
		log.Printf(text.LogWallCounterTotal, status.AddWallUpgrades(1))
		s.matches = append(s.matches, mi)
	}
	return false
}

func (s *search) saveSwipeShots(counter int) {
	img, err := game.Screenshot()
	if err != nil {
		return
	}
	saveShot(fmt.Sprintf(text.FileWallSwipeFull, counter), img, text.LogWallSaveFail)
	saveShot(fmt.Sprintf(text.FileWallSwipeCrop, counter), vision.CropGray(img, targetRegion), text.LogWallSaveFail)
}
