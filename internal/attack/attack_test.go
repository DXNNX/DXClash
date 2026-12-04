// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package attack

import (
	"testing"

	"dxclash/assets"
	"dxclash/internal/text"
)

const barTop = 900

func recordedArmy(a Attack) Army { return withHeroes(a, a.Heroes()) }

func withHeroes(a Attack, heroes int) Army {
	siege := false
	for _, u := range a.Army {
		if u.Kind == Siege {
			siege = true
		}
	}
	return Army{Troops: 1, Siege: siege, Heroes: heroes}
}

func isBar(a assets.Action) bool {
	if a.Type == text.ActionTap {
		return a.Y > barTop
	}
	return a.Y1 > barTop
}

func TestHeroCountDropsTheRightmostHeroes(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	if got := a.Heroes(); got != 4 {
		t.Fatalf("army carries %d heroes, want 4", got)
	}
	slots := a.HeroSlots()

	for count := 0; count <= 4; count++ {
		used := map[int]bool{}
		for _, x := range Compile(a, withHeroes(a, count)) {
			if x.Type == text.ActionTap && x.Y > barTop {
				for i, sx := range a.Bar.Slots {
					if x.X == sx {
						used[i+1] = true
					}
				}
			}
		}
		for i, slot := range slots {
			want := i < count
			if used[slot] != want {
				t.Errorf("heroCount=%d: hero slot %d deployed=%v, want %v",
					count, slot, used[slot], want)
			}
		}
	}
}

func TestMoreHeroesThanTheArmyHas(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	if len(Compile(a, withHeroes(a, 99))) != len(Compile(a, withHeroes(a, 4))) {
		t.Fatal("asking for more heroes than the army has changed the attack")
	}
}

func TestUnknownSlotIsSkipped(t *testing.T) {
	a := Attack{
		Bar:   Bar{Y: 955, Slots: []int{100, 200}},
		Army:  []Unit{{Slot: 1, Kind: Troop}},
		Steps: []Step{{Slot: 1}, {Slot: 7}},
	}
	if got := len(Compile(a, withHeroes(a, 0))); got != 1 {
		t.Fatalf("compiled %d actions, want 1 (the out-of-range slot dropped)", got)
	}
}

func TestSiegeIsDeployedAtEveryHeroCount(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	var siege int
	for _, u := range a.Army {
		if u.Kind == Siege {
			siege = u.Slot
		}
	}
	if siege == 0 {
		t.Fatal("the default attack declares no siege machine")
	}
	x, _ := a.Bar.SlotX(siege)

	for count := 0; count <= a.Heroes(); count++ {
		taps := 0
		for _, act := range Compile(a, withHeroes(a, count)) {
			if act.Type == text.ActionTap && act.Y > barTop && act.X == x {
				taps++
			}
		}
		if taps != 1 {
			t.Errorf("heroCount=%d: siege tapped %d times, want 1", count, taps)
		}
	}
}

func TestSiegeFollowsTheLastHeroImmediately(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	slotOf := func(x int) int {
		for i, sx := range a.Bar.Slots {
			if sx == x {
				return i + 1
			}
		}
		return 0
	}
	kindOf := func(slot int) Kind {
		for _, u := range a.Army {
			if u.Slot == slot {
				return u.Kind
			}
		}
		return ""
	}

	acts := Compile(a, recordedArmy(a))
	siege := -1
	for i, act := range acts {
		if act.Type == text.ActionTap && act.Y > barTop && kindOf(slotOf(act.X)) == Siege {
			siege = i
			break
		}
	}
	if siege < 0 {
		t.Fatal("the siege machine is never tapped")
	}

	prevBar := -1
	for i := siege - 1; i >= 0; i-- {
		if acts[i].Type == text.ActionTap && acts[i].Y > barTop {
			prevBar = i
			break
		}
	}
	if prevBar < 0 || kindOf(slotOf(acts[prevBar].X)) != Hero {
		t.Fatalf("the card before the siege is %q, want a hero", kindOf(slotOf(acts[prevBar].X)))
	}
	if n := siege - prevBar - 1; n != 1 {
		t.Errorf("%d actions between the last hero's card and the siege, want 1 (its drop)", n)
	}
	for _, act := range acts[:siege] {
		if act.Type == text.ActionTap && act.Y > barTop && kindOf(slotOf(act.X)) == Spell {
			t.Error("a spell is cast before the siege machine is deployed")
		}
	}
}

func TestSiegeLandsWithTheLastHero(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	slotOf := func(x int) int {
		for i, sx := range a.Bar.Slots {
			if sx == x {
				return i + 1
			}
		}
		return 0
	}
	kindOf := func(s int) Kind {
		for _, u := range a.Army {
			if u.Slot == s {
				return u.Kind
			}
		}
		return ""
	}

	drops := func(heroCount int) (hero, siege [2]int, sawHero bool) {
		card := 0
		for _, act := range Compile(a, withHeroes(a, heroCount)) {
			if act.Type == text.ActionTap && act.Y > barTop {
				card = slotOf(act.X)
				continue
			}
			p := [2]int{act.X, act.Y}
			if act.Type != text.ActionTap {
				p = [2]int{act.X1, act.Y1}
			}
			switch kindOf(card) {
			case Hero:
				hero, sawHero = p, true
			case Siege:
				if siege == [2]int{} {
					siege = p
				}
			}
			card = 0
		}
		return hero, siege, sawHero
	}

	for count := 1; count <= a.Heroes(); count++ {
		hero, siege, sawHero := drops(count)
		if !sawHero {
			t.Fatalf("heroCount=%d deployed no hero", count)
		}
		if hero != siege {
			t.Errorf("heroCount=%d: siege at %v, last hero at %v", count, siege, hero)
		}
	}

	_, siege, sawHero := drops(0)
	if sawHero {
		t.Fatal("heroCount=0 deployed a hero")
	}
	if siege == ([2]int{}) {
		t.Error("heroCount=0 did not deploy the siege machine at all")
	}
}

func barTaps(a Attack, acts []assets.Action) []int {
	var slots []int
	for _, act := range acts {
		if act.Type != text.ActionTap || act.Y <= barTop {
			continue
		}
		for i, sx := range a.Bar.Slots {
			if act.X == sx {
				slots = append(slots, i+1)
			}
		}
	}
	return slots
}

func mapActions(acts []assets.Action) []assets.Action {
	var out []assets.Action
	for _, act := range acts {
		if !isBar(act) {
			out = append(out, act)
		}
	}
	return out
}

func TestTroopCountMultipliesTheDeployment(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}

	armies := map[int]Army{
		2: {Troops: 2, Siege: true, Heroes: a.Heroes()},
		3: {Troops: 3, Siege: false, Heroes: a.Heroes()},
	}
	for _, troops := range []int{2, 3} {
		base := armies[troops]
		base.Troops = 1
		one := troopDropCount(a, Compile(a, base), 1)
		acts := Compile(a, armies[troops])
		got := troopDropCount(a, acts, troops)
		if want := one * troops; got != want {
			t.Errorf("troops=%d: %d troop drops, want %d (%d each)", troops, got, want, one)
		}
		used := map[int]bool{}
		for _, slot := range barTaps(a, acts) {
			if slot <= troops {
				used[slot] = true
			}
		}
		for slot := 1; slot <= troops; slot++ {
			if !used[slot] {
				t.Errorf("troops=%d: troop card %d is never tapped", troops, slot)
			}
		}
	}
}

func troopDropCount(a Attack, acts []assets.Action, n int) int {
	card, drops := 0, 0
	for _, act := range acts {
		if isBar(act) {
			card = 0
			for i, sx := range a.Bar.Slots {
				if act.X == sx {
					card = i + 1
				}
			}
			continue
		}
		if card > 0 && card <= n {
			drops++
		}
	}
	return drops
}

func TestEachTroopKeepsToItsStretch(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	var recorded []assets.Action
	for _, s := range a.Steps {
		if u, ok := a.unit(s.Slot); ok && u.Kind == Troop {
			recorded = append(recorded, s.Deploy...)
			break
		}
	}
	if len(recorded) != 19 {
		t.Fatalf("the recorded troop visit has %d drops, the split below assumes 19", len(recorded))
	}

	stretch := map[int]map[assets.Action]bool{
		1: pointSet(recorded[0:7]), 2: pointSet(recorded[7:13]), 3: pointSet(recorded[13:19]),
	}

	card := 0
	for _, act := range Compile(a, Army{Troops: 3, Siege: false, Heroes: 0}) {
		if isBar(act) {
			card = 0
			for i, sx := range a.Bar.Slots {
				if act.X == sx {
					card = i + 1
				}
			}
			continue
		}
		if card < 1 || card > 3 {
			continue
		}
		if !stretch[card][act] {
			t.Fatalf("troop card %d dropped at %+v, outside its stretch of the base", card, act)
		}
	}
}

func pointSet(acts []assets.Action) map[assets.Action]bool {
	set := make(map[assets.Action]bool, len(acts))
	for _, a := range acts {
		set[a] = true
	}
	return set
}

func TestTroopsPushTheOtherCardsRight(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	one := barTaps(a, Compile(a, Army{Troops: 1, Siege: true, Heroes: a.Heroes()}))
	two := barTaps(a, Compile(a, Army{Troops: 2, Siege: true, Heroes: a.Heroes()}))

	for i, slot := range one {
		if slot == 1 {
			continue
		}
		j := i + 1
		if j >= len(two) {
			t.Fatalf("troops=2 compiled %d card taps, want %d", len(two), len(one)+1)
		}
		if two[j] != slot+1 {
			t.Errorf("card tap %d: slot %d with two troops, want %d", j, two[j], slot+1)
		}
	}
}

func TestNoSiegeMachineSkipsItAndClosesTheGap(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	siege := kindSlots(a, Siege)
	if len(siege) == 0 {
		t.Fatal("the default attack declares no siege machine")
	}
	with := barTaps(a, Compile(a, Army{Troops: 1, Siege: true, Heroes: a.Heroes()}))
	without := barTaps(a, Compile(a, Army{Troops: 1, Siege: false, Heroes: a.Heroes()}))

	var want []int
	for _, slot := range with {
		switch {
		case slot == siege[0]:

		case slot > siege[0]:
			want = append(want, slot-1)
		default:
			want = append(want, slot)
		}
	}
	if len(without) != len(want) {
		t.Fatalf("%d card taps without the siege machine, want %d", len(without), len(want))
	}
	for i := range want {
		if without[i] != want[i] {
			t.Errorf("card tap %d = slot %d, want %d", i, without[i], want[i])
		}
	}
}

func TestCardsPastTheBarAreSkipped(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	full := Compile(a, Army{Troops: 3, Siege: true, Heroes: a.Heroes()})
	cards := map[int]bool{}
	for _, slot := range barTaps(a, full) {
		cards[slot] = true
		if slot > len(a.Bar.Slots) {
			t.Errorf("card tap on slot %d, but the bar has %d slots", slot, len(a.Bar.Slots))
		}
	}

	want := 3 + 1 + a.Heroes() + len(kindSlots(a, Spell)) - 1
	if len(cards) != want {
		t.Errorf("%d different cards tapped, want %d (the tenth is off the bar)", len(cards), want)
	}
}

func TestTapsPerTroopSetsTheDeploymentLength(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	for _, taps := range []int{1, 5, 19, 40} {
		for _, troops := range []int{1, 2} {
			army := Army{Troops: troops, Siege: true, Heroes: 0, Taps: taps}
			got := troopDropCount(a, Compile(a, army), troops)
			if want := taps * troops; got != want {
				t.Errorf("taps=%d troops=%d: %d troop drops, want %d", taps, troops, got, want)
			}
		}
	}
}

func TestZeroTapsKeepsTheRecordedLength(t *testing.T) {
	a, err := Load("", text.AttackDefault)
	if err != nil {
		t.Fatal(err)
	}
	zero := Compile(a, Army{Troops: 2, Siege: true, Heroes: 2, Taps: 0})
	recorded := Compile(a, Army{Troops: 2, Siege: true, Heroes: 2, Taps: 19})
	if len(zero) != len(recorded) {
		t.Fatalf("taps=0 compiled %d actions, the recorded 19 taps compiled %d",
			len(zero), len(recorded))
	}
	for i := range zero {
		if zero[i] != recorded[i] {
			t.Fatalf("action %d = %+v, want %+v", i, zero[i], recorded[i])
		}
	}
}
