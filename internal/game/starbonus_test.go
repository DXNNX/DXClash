// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import "testing"

func TestClaimIsSeenOnTheStarBonusScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/starbonus.png")
	if !ClaimIn(img) {
		t.Error("the Claim button was not found on the Star Bonus screen")
	}
}

func TestClaimIsNotSeenOnTheContinueScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/continue.png")
	if ClaimIn(img) {
		t.Error("the Claim button was found on the Continue screen")
	}
}

func TestContinueIsSeenOnTheRewardScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/continue.png")
	if !ContinueIn(img) {
		t.Error("the Continue button was not found on the reward screen")
	}
}

func TestContinueIsNotSeenOnTheStarBonusScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/starbonus.png")
	if ContinueIn(img) {
		t.Error("the Continue button was found on the Star Bonus screen")
	}
}
