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
}

func Defaults() Settings {
	return Settings{
		MinGold: text.DefaultAmount, MinElixir: text.DefaultAmount, MinDarkElixir: text.DefaultAmount,
		MaxGold: text.DefaultAmount, MaxElixir: text.DefaultAmount, MaxDarkElixir: text.DefaultAmount,
		UseMaxGold: true, UseMaxElixir: true, UseMaxDarkElixir: true,
		WallTargetCost: text.DefaultWallTargetCost,
		TroopCount:     1, UseSiegeMachine: true, TapsPerTroop: text.DefaultTapsPerTroop,
		AttackMinutes: text.DefaultAttackMinutes, AttackSeconds: text.DefaultAttackSeconds,
	}
}

func Load() Settings {
	s := Defaults()
	if b, err := os.ReadFile(paths.SettingsFile()); err == nil {
		_ = json.Unmarshal(b, &s)
	}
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
