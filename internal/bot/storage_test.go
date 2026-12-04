// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"testing"

	"dxclash/internal/wall"
)

func TestSpendPlanFollowsFullStorages(t *testing.T) {
	cases := []struct {
		name         string
		cfg          Config
		gold, elixir int
		want         wall.Spend
	}{
		{"only elixir full", Config{MaxGold: 1000, MaxElixir: 1000}, 500, 1000, wall.Spend{Elixir: true}},
		{"only gold full", Config{MaxGold: 1000, MaxElixir: 1000}, 1000, 500, wall.Spend{Gold: true}},
		{"both full", Config{MaxGold: 1000, MaxElixir: 1000}, 1000, 1200, wall.SpendBoth},
		{"neither checked", Config{}, 1000, 1000, wall.SpendBoth},
		{"neither full", Config{MaxGold: 1000, MaxElixir: 1000}, 10, 10, wall.SpendBoth},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := spendPlan(c.cfg, c.gold, c.elixir); got != c.want {
				t.Fatalf("spendPlan = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestAllStoragesFullTreatsTheMaximumAsInclusive(t *testing.T) {
	cases := []struct {
		name                     string
		cfg                      Config
		gold, elixir, darkElixir int
		want                     bool
	}{
		{"exactly at the maximum counts as full",
			Config{MaxGold: 1000}, 1000, 0, 0, true},
		{"one below the maximum is not full",
			Config{MaxGold: 1000}, 999, 0, 0, false},
		{"above the maximum is full",
			Config{MaxGold: 1000}, 1001, 0, 0, true},
		{"every checked storage has to be full",
			Config{MaxGold: 1000, MaxElixir: 1000}, 1000, 999, 0, false},
		{"all three checked and all three full",
			Config{MaxGold: 1000, MaxElixir: 1000, MaxDarkElixir: 100}, 1000, 1000, 100, true},
		{"a storage left at zero is ignored, not required",
			Config{MaxGold: 1000, MaxElixir: 0}, 1000, 0, 0, true},
		{"with nothing checked the bot never stops",
			Config{}, 999999, 999999, 999999, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := allStoragesFull(c.cfg, c.gold, c.elixir, c.darkElixir)
			if got != c.want {
				t.Errorf("allStoragesFull = %v, want %v", got, c.want)
			}
		})
	}
}
