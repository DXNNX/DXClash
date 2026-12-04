// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"path/filepath"
	"testing"
)

const gainedCorpus = "../../fixtures/gained"

func TestLootAddSumsEveryResource(t *testing.T) {
	got := Loot{Gold: 10, Elixir: 20, DarkElixir: 30}.Add(Loot{Gold: 1, Elixir: 2, DarkElixir: 3})
	if got != (Loot{Gold: 11, Elixir: 22, DarkElixir: 33}) {
		t.Errorf("Add = %+v, want 11/22/33", got)
	}
}

func TestLootEmptyOnlyWhenNothingWasTaken(t *testing.T) {
	if !(Loot{}).Empty() {
		t.Error("a zero Loot should be empty")
	}
	for _, l := range []Loot{{Gold: 1}, {Elixir: 1}, {DarkElixir: 1}} {
		if l.Empty() {
			t.Errorf("%+v should not be empty", l)
		}
	}
}

func TestGainedIsReadFromTheEndScreen(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(gainedCorpus, "*.png"))
	if err != nil || len(files) == 0 {
		t.Skipf("no end screen corpus at %s", gainedCorpus)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			want, err := amountsOf(filepath.Base(file))
			if err != nil {
				t.Skipf("%v", err)
			}
			got := GainedIn(loadPNG(t, file))
			if [3]int{got.Gold, got.Elixir, got.DarkElixir} != want {
				t.Errorf("read %d/%d/%d, the file name says %v",
					got.Gold, got.Elixir, got.DarkElixir, want)
			}
		})
	}
}
