// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import "testing"

func TestReturnHomeIsSeenOnTheEndScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/endscreen.png")
	if !ReturnHomeIn(img) {
		t.Error("the Return Home button was not found on the end screen")
	}
}

func TestReturnHomeIsNotSeenMidAttack(t *testing.T) {
	img := loadPNG(t, "../../fixtures/scouting.png")
	if ReturnHomeIn(img) {
		t.Error("the Return Home button was found on a scouting screen")
	}
}
