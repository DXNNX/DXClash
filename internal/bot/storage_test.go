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
