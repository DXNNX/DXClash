// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import "testing"

func TestReturnHomeIsSeenOnTheEndScreen(t *testing.T) {
	img := loadPNG(t, "../../screen5.png")
	if !ReturnHomeIn(img) {
		t.Error("the Return Home button was not found on the end screen")
	}
}

func TestReturnHomeIsNotSeenMidAttack(t *testing.T) {
	img := loadPNG(t, "../../screen4.png")
	if ReturnHomeIn(img) {
		t.Error("the Return Home button was found on a scouting screen")
	}
}
