// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package attack

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"dxclash/assets"
	"dxclash/internal/text"
)

type Kind string

const (
	Troop Kind = text.KindTroop
	Siege Kind = text.KindSiege
	Hero  Kind = text.KindHero
	Spell Kind = text.KindSpell
)

type Bar struct {
	Y     int   `json:"y"`
	Slots []int `json:"slots"`
}

func (b Bar) SlotX(n int) (x int, ok bool) {
	if n < 1 || n > len(b.Slots) {
		return 0, false
	}
	return b.Slots[n-1], true
}

type Unit struct {
	Kind Kind   `json:"kind"`
	Slot int    `json:"slot"`
	Name string `json:"name,omitempty"`
}

type Step struct {
	Slot    int  `json:"slot"`
	Ability bool `json:"ability,omitempty"`

	Follow string `json:"follow,omitempty"`

	Deploy []assets.Action `json:"deploy,omitempty"`
}

type Attack struct {
	Name   string          `json:"name"`
	Bar    Bar             `json:"bar"`
	Army   []Unit          `json:"army"`
	Camera []assets.Action `json:"camera,omitempty"`
	Steps  []Step          `json:"steps"`
}

func (a Attack) unit(slot int) (Unit, bool) {
	for _, u := range a.Army {
		if u.Slot == slot {
			return u, true
		}
	}
	return Unit{}, false
}

func (a Attack) HeroSlots() []int {
	var slots []int
	for _, u := range a.Army {
		if u.Kind == Hero {
			slots = append(slots, u.Slot)
		}
	}
	sort.Ints(slots)
	return slots
}

func (a Attack) Heroes() int { return len(a.HeroSlots()) }

func Load(exeDir, name string) (Attack, error) {
	rel := fmt.Sprintf(text.AssetAttack, name)
	data, err := os.ReadFile(filepath.Join(exeDir, text.DirAssets, filepath.FromSlash(rel)))
	if err != nil {
		data, err = assets.Read(rel)
		if err != nil {
			return Attack{}, fmt.Errorf(text.ErrNoAttack, name, err)
		}
	}
	var a Attack
	if err := json.Unmarshal(data, &a); err != nil {
		return Attack{}, fmt.Errorf(text.ErrParseAsset, rel, err)
	}
	if len(a.Bar.Slots) == 0 {
		return Attack{}, fmt.Errorf(text.ErrAttackNoBar, name)
	}
	return a, nil
}
