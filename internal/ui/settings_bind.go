// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"log"
	"strconv"

	"fyne.io/fyne/v2/widget"

	"dxclash/internal/bot"
	"dxclash/internal/settings"
	"dxclash/internal/status"
	"dxclash/internal/text"
)

const (
	maxHeroes = 4
	maxTroops = 3

	// A battle runs 3 minutes; 3:30 covers it with the end screen.
	maxAttackMinutes  = 3
	maxAttackSeconds  = 59
	secondsPerMinute  = 60
	maxAttackDuration = 210
)

func (w *window) loadSettings() {
	w.loading = true
	defer func() { w.loading = false }()
	s := settings.Load()
	w.minGold.SetText(s.MinGold)
	w.minElixir.SetText(s.MinElixir)
	w.minDark.SetText(s.MinDarkElixir)
	w.maxGold.SetText(s.MaxGold)
	w.maxElixir.SetText(s.MaxElixir)
	w.maxDark.SetText(s.MaxDarkElixir)
	w.useGold.SetChecked(s.UseMaxGold)
	w.useElixir.SetChecked(s.UseMaxElixir)
	w.useDark.SetChecked(s.UseMaxDarkElixir)
	w.heroes.SetSelected(strconv.Itoa(min(max(s.HeroCount, 0), maxHeroes)))
	w.troops.SetSelected(strconv.Itoa(min(max(s.TroopCount, 1), maxTroops)))
	w.siege.SetChecked(s.UseSiegeMachine)
	w.troopTaps.SetText(strconv.Itoa(max(s.TapsPerTroop, 1)))
	w.wallEnabled.SetChecked(s.WallUpgradesEnabled)
	w.wallCost.SetText(s.WallTargetCost)
	mins, secs := splitDuration(attackSeconds(s.AttackMinutes, s.AttackSeconds))
	w.attackMin.SetText(strconv.Itoa(mins))
	w.attackSec.SetText(strconv.Itoa(secs))

	status.ResetWallCounter()
	w.toggleWallCounter()
}

func (w *window) saveSettings() {
	if w.loading {
		return
	}
	digits := func(e *widget.Entry, def string) string {
		return settings.DigitsOnly(e.Text, def)
	}
	mins, secs := splitDuration(int(w.attackDuration()))
	s := settings.Settings{
		MinGold:             digits(w.minGold, text.DefaultAmount),
		MinElixir:           digits(w.minElixir, text.DefaultAmount),
		MinDarkElixir:       digits(w.minDark, text.DefaultAmount),
		MaxGold:             digits(w.maxGold, text.DefaultAmount),
		MaxElixir:           digits(w.maxElixir, text.DefaultAmount),
		MaxDarkElixir:       digits(w.maxDark, text.DefaultAmount),
		UseMaxGold:          w.useGold.Checked,
		UseMaxElixir:        w.useElixir.Checked,
		UseMaxDarkElixir:    w.useDark.Checked,
		HeroCount:           w.heroCount(),
		TroopCount:          w.troopCount(),
		UseSiegeMachine:     w.siege.Checked,
		TapsPerTroop:        w.tapsPerTroop(),
		WallUpgradesEnabled: w.wallEnabled.Checked,
		WallTargetCost:      digits(w.wallCost, text.DefaultWallTargetCost),
		AttackMinutes:       mins,
		AttackSeconds:       secs,
	}
	if err := settings.Save(s); err != nil {
		log.Printf(text.LogUISettingsSaveFail, err)
	}
}

func (w *window) heroCount() int {
	n, _ := strconv.Atoi(w.heroes.Selected)
	return n
}

func (w *window) troopCount() int {
	n, _ := strconv.Atoi(w.troops.Selected)
	return min(max(n, 1), maxTroops)
}

func (w *window) tapsPerTroop() int {
	n, _ := strconv.Atoi(settings.DigitsOnly(w.troopTaps.Text, "0"))
	return max(n, 0)
}

func clamp(n, lo, hi int) int { return min(max(n, lo), hi) }

func (w *window) entryNumber(e *widget.Entry, hi int) int {
	n, _ := strconv.Atoi(settings.DigitsOnly(e.Text, "0"))
	return clamp(n, 0, hi)
}

// attackSeconds reads empty fields as the default, so an attack is never
// cut to zero.
func attackSeconds(mins, secs int) int {
	total := clamp(mins, 0, maxAttackMinutes)*secondsPerMinute + clamp(secs, 0, maxAttackSeconds)
	if total <= 0 {
		return text.DefaultAttackMinutes*secondsPerMinute + text.DefaultAttackSeconds
	}
	return min(total, maxAttackDuration)
}

func splitDuration(secs int) (mins, rem int) {
	return secs / secondsPerMinute, secs % secondsPerMinute
}

func (w *window) attackDuration() float64 {
	return float64(attackSeconds(
		w.entryNumber(w.attackMin, maxAttackMinutes),
		w.entryNumber(w.attackSec, maxAttackSeconds),
	))
}

func (w *window) botConfig() bot.Config {
	amount := func(e *widget.Entry) int {
		n, _ := strconv.Atoi(settings.DigitsOnly(e.Text, text.DefaultAmount))
		return n
	}
	maxOf := func(e *widget.Entry, use *widget.Check) int {
		if !use.Checked {
			return 0
		}
		return amount(e)
	}
	return bot.Config{
		HeroCount:       w.heroCount(),
		TroopCount:      w.troopCount(),
		UseSiegeMachine: w.siege.Checked,
		TapsPerTroop:    w.tapsPerTroop(),
		MinGold:         amount(w.minGold),
		MinElixir:       amount(w.minElixir),
		MinDarkElixir:   amount(w.minDark),
		MaxGold:         maxOf(w.maxGold, w.useGold),
		MaxElixir:       maxOf(w.maxElixir, w.useElixir),
		MaxDarkElixir:   maxOf(w.maxDark, w.useDark),
		AttackDuration:  w.attackDuration(),
	}
}

func (w *window) setBotControls(enabled bool) {
	for _, c := range w.botControls {
		if enabled {
			c.Enable()
		} else {
			c.Disable()
		}
	}
	running := w.botCancel != nil
	if enabled && !running {
		w.startBtn.Enable()
	} else {
		w.startBtn.Disable()
	}
	if running {
		w.stopBtn.Enable()
	} else {
		w.stopBtn.Disable()
	}
}

func (w *window) toggleWallCounter() {
	if w.wallLabel == nil {
		return
	}
	if w.wallEnabled.Checked {
		w.wallLabel.SetText(fmtWallUpgrades(status.WallCounter()))
		w.wallRow.Show()
	} else {
		w.wallRow.Hide()
	}
}
