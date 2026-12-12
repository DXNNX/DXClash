// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"

	"dxclash/internal/text"
)

// Screen names what the game is showing right now, as far as one
// screenshot can tell. The bot uses it to check that the step it is about
// to take matches the screen it is on, rather than tapping a script
// through whatever happens to be up.
type Screen int

const (
	// ScreenUnknown is every screen with none of the markers below on it:
	// the village, a scouting screen, a battle in progress, a loading
	// screen. It is not an error, only "nothing to recover from here".
	ScreenUnknown Screen = iota
	ScreenPickReward
	ScreenRewardClaim
	ScreenStarBonus
	ScreenBattleEnd
	ScreenBattle
	ScreenScouting
)

func (s Screen) String() string {
	switch s {
	case ScreenPickReward:
		return text.ScreenPickReward
	case ScreenRewardClaim:
		return text.ScreenRewardClaim
	case ScreenStarBonus:
		return text.ScreenStarBonus
	case ScreenBattleEnd:
		return text.ScreenBattleEnd
	case ScreenBattle:
		return text.ScreenBattle
	case ScreenScouting:
		return text.ScreenScouting
	default:
		return text.ScreenUnknown
	}
}

// OverBattle reports whether the screen is one of the end-of-battle
// screens: the bot is somewhere after an attack, not out scouting.
func (s Screen) OverBattle() bool {
	switch s {
	case ScreenPickReward, ScreenRewardClaim, ScreenStarBonus, ScreenBattleEnd:
		return true
	}
	return false
}

// Classify reads the markers in the order they stack: the reward pick sits
// over everything, the hand-off screen over the end screen, and Return
// Home is the last one left once they are gone. Underneath them, a battle
// in progress is told from a scouting screen by the damage counter, since
// both show the loot panel.
func Classify(img image.Image) Screen {
	switch {
	case PickRewardIn(img):
		return ScreenPickReward
	case ContinueIn(img):
		return ScreenRewardClaim
	case ClaimIn(img):
		return ScreenStarBonus
	case ReturnHomeIn(img):
		return ScreenBattleEnd
	case BattleIn(img):
		return ScreenBattle
	case LootPanelIn(img):
		return ScreenScouting
	}
	return ScreenUnknown
}

// BattleIn reports a battle in progress: the damage counter only reads
// while an attack is running.
func BattleIn(img image.Image) bool {
	return ReadPercentage(img, PercentageCropBox) >= minPercent
}

// LootPanelIn reports the loot panel a scouting screen shows for the base
// under it. A battle shows the same panel, so the caller checks for a
// battle first. The numbers have to be base-sized: a village with a panel
// open shows small numbers in the same corner, and reading those as a base
// is what sends the search hunting on the village.
func LootPanelIn(img image.Image) bool {
	return lootValue(img, GoldCropBox, text.LabelGold) >= minScoutGold ||
		lootValue(img, ElixirCropBox, text.LabelElixir) >= minScoutElixir ||
		lootValue(img, DarkElixirCropBox, text.LabelDarkElixir) >= minScoutDark
}

func CurrentScreen() (Screen, error) {
	img, err := Screenshot()
	if err != nil {
		return ScreenUnknown, err
	}
	return Classify(img), nil
}
