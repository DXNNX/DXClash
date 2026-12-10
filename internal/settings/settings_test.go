// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package settings

import "testing"

func TestDigitsOnly(t *testing.T) {
	cases := []struct{ in, def, want string }{
		{"26,000,000", "0", "26000000"},
		{"", "0", "0"},
		{"abc", "1500000", "1500000"},
		{"1 500 000", "0", "1500000"},
		{"١٢٣", "0", "0"},
	}
	for _, c := range cases {
		if got := DigitsOnly(c.in, c.def); got != c.want {
			t.Errorf("DigitsOnly(%q, %q) = %q, want %q", c.in, c.def, got, c.want)
		}
	}
}

func TestAttackSeconds(t *testing.T) {
	cases := []struct {
		mins, secs, want int
	}{
		{3, 5, 185},
		{0, 0, DefaultAttackDuration()},
		{3, 59, MaxAttackDuration},
		{9, 99, MaxAttackDuration},
		{-4, -8, DefaultAttackDuration()},
		{0, 45, 45},
		{2, 0, 120},
	}
	for _, c := range cases {
		if got := AttackSeconds(c.mins, c.secs); got != c.want {
			t.Errorf("AttackSeconds(%d, %d) = %d, want %d", c.mins, c.secs, got, c.want)
		}
	}
}

func TestMaxSecondsFor(t *testing.T) {
	cases := map[int]int{0: 59, 1: 59, 2: 59, 3: 30, 7: 30, -1: 59}
	for mins, want := range cases {
		if got := MaxSecondsFor(mins); got != want {
			t.Errorf("MaxSecondsFor(%d) = %d, want %d", mins, got, want)
		}
	}
}

func TestNormalizedClampsHandEditedFile(t *testing.T) {
	s := Settings{AttackMinutes: 17, AttackSeconds: 400}
	got := s.Normalized()
	if got.AttackMinutes != 3 || got.AttackSeconds != 30 {
		t.Fatalf("Normalized = %d:%02d, want 3:30", got.AttackMinutes, got.AttackSeconds)
	}
}

func TestDefaultsStartRunnable(t *testing.T) {
	d := Defaults()
	if d.UseMaxGold || d.UseMaxElixir || d.UseMaxDarkElixir {
		t.Error("a fresh install checks a storage ceiling it has no value for")
	}
	if d.MinGold == "0" || d.MinElixir == "0" {
		t.Errorf("fresh loot minimums are %s/%s, want hunting values", d.MinGold, d.MinElixir)
	}
	if d.FirstAttackDone {
		t.Error("a fresh install claims an attack it never ran")
	}
	if got := AttackSeconds(d.AttackMinutes, d.AttackSeconds); got != DefaultAttackDuration() {
		t.Errorf("default attack = %ds, want %ds", got, DefaultAttackDuration())
	}
}
