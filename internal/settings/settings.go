// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package settings

import (
	"encoding/json"
	"os"
	"strings"
	"unicode"

	"dxclash/internal/paths"
	"dxclash/internal/text"
)

type Settings struct {
	MinGold             string `json:"min_gold"`
	MinElixir           string `json:"min_elixir"`
	MinDarkElixir       string `json:"min_dark_elixir"`
	MaxGold             string `json:"max_gold"`
	MaxElixir           string `json:"max_elixir"`
	MaxDarkElixir       string `json:"max_dark_elixir"`
	UseMaxGold          bool   `json:"use_max_gold"`
	UseMaxElixir        bool   `json:"use_max_elixir"`
	UseMaxDarkElixir    bool   `json:"use_max_dark_elixir"`
	HeroCount           int    `json:"hero_count"`
	TroopCount          int    `json:"troop_count"`
	TapsPerTroop        int    `json:"taps_per_troop"`
	UseSiegeMachine     bool   `json:"use_siege_machine"`
	WallUpgradesEnabled bool   `json:"wall_upgrades_enabled"`
	WallTargetCost      string `json:"wall_target_cost"`
	AttackMinutes       int    `json:"attack_minutes"`
	AttackSeconds       int    `json:"attack_seconds"`
	FirstAttackDone     bool   `json:"first_attack_done"`
}

// Defaults are what a fresh install runs on: loot minimums a dead-base farm
// would use, and the storage ceilings left off. A new user can press Start
// before touching anything, instead of meeting the "not set" dialog.
func Defaults() Settings {
	return Settings{
		MinGold: text.DefaultMinGold, MinElixir: text.DefaultMinElixir,
		MinDarkElixir: text.DefaultAmount,
		MaxGold:       text.DefaultAmount, MaxElixir: text.DefaultAmount,
		MaxDarkElixir:  text.DefaultAmount,
		WallTargetCost: text.DefaultWallTargetCost,
		TroopCount:     1, UseSiegeMachine: true, TapsPerTroop: text.DefaultTapsPerTroop,
		AttackMinutes: text.DefaultAttackMinutes, AttackSeconds: text.DefaultAttackSeconds,
	}
}

// Configured reports whether the user has ever saved their own settings.
// Until they have, the window is showing defaults nobody chose.
func Configured() bool {
	_, err := os.Stat(paths.SettingsFile())
	return err == nil
}

func Load() Settings {
	s := Defaults()
	if b, err := os.ReadFile(paths.SettingsFile()); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s.Normalized()
}

// Normalized pulls a hand-edited or older settings file back inside the
// bounds the UI enforces, so the bot never reads a value the window could
// not have produced.
func (s Settings) Normalized() Settings {
	mins, secs := SplitAttackTime(AttackSeconds(s.AttackMinutes, s.AttackSeconds))
	s.AttackMinutes, s.AttackSeconds = mins, secs
	return s
}

func Save(s Settings) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	file := paths.SettingsFile()
	tmp := file + text.SuffixTemp
	if err := os.WriteFile(tmp, b, paths.FileMode); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

func DigitsOnly(v, def string) string {
	var b strings.Builder
	for _, r := range v {
		if unicode.IsDigit(r) && r < unicode.MaxASCII {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return def
	}
	return b.String()
}

// The battle itself runs 3 minutes; the extra half minute covers the end
// screen the bot taps through before it heads home. Both the Attack tab and
// the bot read these, so the ceiling has one home.
const (
	SecondsPerMinute  = 60
	MaxAttackMinutes  = 3
	MaxAttackSeconds  = 59
	MaxAttackDuration = 210
)

// DefaultAttackDuration is what an empty pair of fields means, in seconds.
func DefaultAttackDuration() int {
	return text.DefaultAttackMinutes*SecondsPerMinute + text.DefaultAttackSeconds
}

// AttackSeconds folds a minutes and seconds pair into seconds, inside the
// cap. A pair that adds up to nothing reads as the default, so an attack is
// never cut to zero.
func AttackSeconds(mins, secs int) int {
	total := clamp(mins, 0, MaxAttackMinutes)*SecondsPerMinute + clamp(secs, 0, MaxAttackSeconds)
	if total <= 0 {
		return DefaultAttackDuration()
	}
	return min(total, MaxAttackDuration)
}

// SplitAttackTime is AttackSeconds read back as the two fields hold it.
func SplitAttackTime(total int) (mins, secs int) {
	return total / SecondsPerMinute, total % SecondsPerMinute
}

// MaxSecondsFor is what the seconds field accepts at the given minute, so
// 3 minutes leaves room for 30 seconds and no more.
func MaxSecondsFor(mins int) int {
	left := MaxAttackDuration - clamp(mins, 0, MaxAttackMinutes)*SecondsPerMinute
	return clamp(left, 0, MaxAttackSeconds)
}

func clamp(n, lo, hi int) int { return min(max(n, lo), hi) }
