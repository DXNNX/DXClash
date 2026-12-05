// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package status

import (
	"testing"

	"dxclash/internal/text"
)

func TestEveryWriteCarriesTheSessionLoot(t *testing.T) {
	SetSessionLoot(100, 200, 300)
	t.Cleanup(func() { SetSessionLoot(0, 0, 0) })

	for _, c := range []struct {
		name string
		data Data
	}{
		{"an attack", addSessionLoot(Data{text.KeyGold: 1})},
		{"a base skipped while searching", addSessionLoot(Data{text.KeySkipped: true})},
		{"a lifecycle message", addSessionLoot(Data{text.KeyStatus: text.StatusWallDone})},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := c.data.Int(text.KeySessionGold); got != 100 {
				t.Errorf("session gold = %d, want 100", got)
			}
			if got := c.data.Int(text.KeySessionElixir); got != 200 {
				t.Errorf("session elixir = %d, want 200", got)
			}
			if got := c.data.Int(text.KeySessionDark); got != 300 {
				t.Errorf("session dark elixir = %d, want 300", got)
			}
		})
	}
}

func TestSessionLootResetsToZero(t *testing.T) {
	SetSessionLoot(5, 5, 5)
	SetSessionLoot(0, 0, 0)
	d := addSessionLoot(Data{})
	if d.Int(text.KeySessionGold) != 0 || d.Int(text.KeySessionElixir) != 0 || d.Int(text.KeySessionDark) != 0 {
		t.Errorf("session loot = %v, want every total back at zero", d)
	}
}
