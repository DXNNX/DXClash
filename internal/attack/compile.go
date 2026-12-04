// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package attack

import (
	"log"
	"sort"

	"dxclash/assets"
	"dxclash/internal/text"
)

type Army struct {
	Troops int
	Siege  bool
	Heroes int

	Taps int
}

func Compile(a Attack, army Army) []assets.Action {
	army.Troops = max(army.Troops, 1)
	enabled := enabledHeroes(a, army.Heroes)
	slots, troopSlots := layout(a, army)
	out := append([]assets.Action(nil), a.Camera...)

	lastHero, haveHero := assets.Action{}, false
	for _, s := range a.Steps {
		u, known := a.unit(s.Slot)
		if known && u.Kind == Hero && !enabled[s.Slot] {
			continue
		}
		if known && u.Kind == Siege && !army.Siege {
			log.Printf(text.LogAttackNoSiege, u.Name)
			continue
		}
		if known && u.Kind == Troop {
			out = append(out, troopActions(a, troopSlots, splitDrops(s.Deploy, len(troopSlots), army.Taps))...)
			continue
		}
		x, ok := a.Bar.SlotX(slots[s.Slot])
		if !ok {
			log.Printf(text.LogAttackBadSlot, u.Name, slots[s.Slot], len(a.Bar.Slots))
			continue
		}
		deploy := s.Deploy
		if s.Follow == text.FollowLastHero {
			deploy = movedTo(deploy, lastHero, haveHero, u.Name)
		}
		out = append(out, assets.Action{Type: text.ActionTap, X: x, Y: a.Bar.Y})
		out = append(out, deploy...)
		if s.Ability {
			log.Printf(text.LogAttackAbility, u.Name, s.Slot)
		}
		if known && u.Kind == Hero && !s.Ability && len(s.Deploy) > 0 {
			lastHero, haveHero = s.Deploy[0], true
		}
	}
	log.Printf(text.LogAttackCompiled, len(out))
	return out
}

func layout(a Attack, army Army) (slots map[int]int, troopSlots []int) {
	recTroops, recSiege := kindSlots(a, Troop), kindSlots(a, Siege)
	slots = make(map[int]int, len(a.Army))
	if len(recTroops) == 0 {
		for _, u := range a.Army {
			slots[u.Slot] = u.Slot
		}
		return slots, nil
	}

	first, last := recTroops[0], recTroops[len(recTroops)-1]
	for i := range army.Troops {
		troopSlots = append(troopSlots, first+i)
	}
	shift := army.Troops - len(recTroops)

	for _, u := range a.Army {
		if u.Kind == Troop {
			slots[u.Slot] = troopSlots[0]
			continue
		}
		n := u.Slot
		if u.Slot > last {
			n += shift
		}
		if !army.Siege && len(recSiege) > 0 && u.Slot > recSiege[0] {
			n--
		}
		slots[u.Slot] = n
	}
	return slots, troopSlots
}

func kindSlots(a Attack, k Kind) []int {
	var out []int
	for _, u := range a.Army {
		if u.Kind == k {
			out = append(out, u.Slot)
		}
	}
	sort.Ints(out)
	return out
}

func splitDrops(drops []assets.Action, n, taps int) [][]assets.Action {
	if taps <= 0 {
		taps = len(drops)
	}
	groups := make([][]assets.Action, n)
	size, extra := len(drops)/n, len(drops)%n
	at := 0
	for i := range groups {
		take := size
		if i < extra {
			take++
		}
		groups[i] = stretched(drops[at:at+take], taps)
		at += take
	}
	return groups
}

func stretched(group []assets.Action, total int) []assets.Action {
	if len(group) == 0 {
		return group
	}
	if len(group) > total {
		return group[:total]
	}
	if len(group) == total {
		return group
	}
	out := make([]assets.Action, 0, total)
	for i := range total {
		out = append(out, group[i%len(group)])
	}
	return out
}

func troopActions(a Attack, troopSlots []int, drops [][]assets.Action) []assets.Action {
	var out []assets.Action
	for i, slot := range troopSlots {
		if i > 0 && len(drops[i]) == 0 {
			continue
		}
		x, ok := a.Bar.SlotX(slot)
		if !ok {
			log.Printf(text.LogAttackBadSlot, text.NameTroopCard, slot, len(a.Bar.Slots))
			continue
		}
		out = append(out, assets.Action{Type: text.ActionTap, X: x, Y: a.Bar.Y})
		out = append(out, drops[i]...)
		log.Printf(text.LogAttackTroopShare, i+1, slot, len(drops[i]))
	}
	return out
}

func enabledHeroes(a Attack, heroCount int) map[int]bool {
	slots := a.HeroSlots()
	if heroCount > len(slots) {
		log.Printf(text.LogAttackFewHeroes, heroCount, len(slots))
		heroCount = len(slots)
	}
	if heroCount < 0 {
		heroCount = 0
	}
	enabled := make(map[int]bool, heroCount)
	for _, slot := range slots[:heroCount] {
		enabled[slot] = true
	}
	return enabled
}

func movedTo(deploy []assets.Action, target assets.Action, have bool, name string) []assets.Action {
	if len(deploy) == 0 {
		return deploy
	}
	tx, ty := dropPoint(target)
	if !have {
		dx, dy := dropPoint(deploy[0])
		log.Printf(text.LogAttackNoHeroToFollow, name, dx, dy)
		return deploy
	}
	moved := append([]assets.Action(nil), deploy...)
	moved[0] = assets.Action{Type: text.ActionTap, X: tx, Y: ty}
	log.Printf(text.LogAttackFollowing, name, tx, ty)
	return moved
}

func dropPoint(a assets.Action) (x, y int) {
	if a.Type == text.ActionTap {
		return a.X, a.Y
	}
	return a.X1, a.Y1
}
