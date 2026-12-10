// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"path/filepath"
	"testing"
)

func TestPickRewardIsSeenOverABattle(t *testing.T) {
	img := loadPNG(t, "../../fixtures/pickreward.png")
	if !PickRewardIn(img) {
		t.Error("the Pick a Reward banner was not found on a battle that shows it")
	}
}

func TestPickRewardIsNotSeenOnOtherScreens(t *testing.T) {
	names, err := filepath.Glob("../../fixtures/*.png")
	if err != nil {
		t.Fatal(err)
	}
	gained, _ := filepath.Glob("../../fixtures/gained/*.png")
	names = append(names, gained...)
	checked := 0
	for _, name := range names {
		if filepath.Base(name) == "pickreward.png" {
			continue
		}
		img, err := readPNG(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		checked++
		if PickRewardIn(img) {
			t.Errorf("%s: the Pick a Reward banner was found where there is none", name)
		}
	}
	if checked == 0 {
		t.Skip("no other screenshots to check against")
	}
}

// The banner covers the Return Home button, so the bot must not read the
// reward screen as a finished battle.
func TestReturnHomeIsNotSeenUnderThePickBanner(t *testing.T) {
	img := loadPNG(t, "../../fixtures/pickreward.png")
	if ReturnHomeIn(img) {
		t.Error("Return Home was reported while the reward pick is up")
	}
}

// The wait loop reads these two apart: the reward pick ends the attack and
// sends the bot to the next base, Return Home does not.
func TestBattleEndingSplitsPickFromReturnHome(t *testing.T) {
	img := loadPNG(t, "../../fixtures/pickreward.png")
	if home, pick := ReturnHomeIn(img), PickRewardIn(img); home || !pick {
		t.Errorf("reward screen read as home=%v pick=%v, want home=false pick=true", home, pick)
	}
}
