// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import "testing"

// The bot checks the screen before it trusts a step, so each end-of-battle
// screen has to come back as itself and count as "over a battle".
func TestClassifyNamesTheEndOfBattleScreens(t *testing.T) {
	cases := map[string]Screen{
		"../../fixtures/pickreward.png":  ScreenPickReward,
		"../../fixtures/rewardclaim.png": ScreenRewardClaim,
		"../../fixtures/continue.png":    ScreenRewardClaim,
		"../../fixtures/starbonus.png":   ScreenStarBonus,
	}
	for name, want := range cases {
		img := loadPNG(t, name)
		got := Classify(img)
		if got != want {
			t.Errorf("%s: classified as %v, want %v", name, got, want)
		}
		if !got.OverBattle() {
			t.Errorf("%s: %v does not count as an end-of-battle screen", name, got)
		}
	}
}

// ScreenUnknown is the ordinary case - a village, a scouting screen, a
// battle - and the bot must not try to recover from it.
func TestUnknownIsNotOverABattle(t *testing.T) {
	if ScreenUnknown.OverBattle() {
		t.Error("an unnamed screen was reported as an end-of-battle screen")
	}
}
