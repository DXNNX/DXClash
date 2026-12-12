// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import "testing"

// The reward an event hands over after the pick lands on its own screen.
// Nothing underneath it moves until Continue is tapped, so the bot has to
// see that button to get back to the end of the battle.
func TestContinueIsSeenOnTheRewardHandoffScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/rewardclaim.png")
	if !ContinueIn(img) {
		t.Error("the Continue button was not found on the reward hand-off screen")
	}
}

// The hand-off screen covers Return Home and carries no reward banner:
// read as either one, the bot would tap through a screen that is still up.
func TestRewardHandoffIsNotReadAsHomeOrPick(t *testing.T) {
	img := loadPNG(t, "../../fixtures/rewardclaim.png")
	if ReturnHomeIn(img) {
		t.Error("Return Home was reported on the reward hand-off screen")
	}
	if PickRewardIn(img) {
		t.Error("the Pick a Reward banner was reported on the reward hand-off screen")
	}
}
