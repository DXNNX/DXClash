// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package wall

import (
	"image"
	"reflect"
	"testing"
)

func TestCleanNumericWords(t *testing.T) {
	cases := map[string]string{
		"1O5,OOO":        "105,000",
		"Wall 1,5OO,OOO": "Wall 1,500,000",
		"Wall x3":        "Wall x3",
	}
	for in, want := range cases {
		if got := cleanNumericWords(in); got != want {
			t.Errorf("cleanNumericWords(%q) = %q, want %q", in, got, want)
		}
	}
}

func row(texts ...string) []Item {
	var r []Item
	for i, s := range texts {
		r = append(r, Item{X: i * 10, XC: i*10 + 5, Y: 100, Text: s})
	}
	return r
}

func TestMatchRows(t *testing.T) {
	rows := [][]Item{
		row("Cannon", "1,200,000"),
		row("Wall", "x3", "1,500,000"),
		row("Wa11", "1,600,000"),
		row("Archer Tower", "1,500,000"),
	}

	got := matchRows(rows, "1500000", "1500000")
	if want := []int{1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("matchRows = %v, want %v", got, want)
	}
}

func TestPriceOnlyFallback(t *testing.T) {
	rows := [][]Item{
		row("Cannon", "1,200,000"),
		row("W@11", "1,500,000"),
	}
	got := matchRows(rows, "1500000", "1500000")
	if want := []int{1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("matchRows = %v, want %v", got, want)
	}
}

func TestWallWinsOverAnotherBuilding(t *testing.T) {
	rows := [][]Item{
		row("Hero Hall", "8,500,000"),
		row("Wall x 63", "8,500,000"),
		row("Gold Mine x 7", "8,500,000"),
	}
	got := matchRows(rows, "8500000", "8500000")
	if want := []int{1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("matchRows = %v, want %v (only the wall)", got, want)
	}
}

func TestQuantityNotMistakenForPrice(t *testing.T) {

	rows := [][]Item{row("Wall x15000", "2,000,000")}
	if got := matchRows(rows, "15000", "15000"); len(got) != 0 {
		t.Fatalf("quantity matched as price: %v", got)
	}
}

func TestPickPriceItem(t *testing.T) {
	r := row("Wall", "x 3", "1,500,000")
	if got := pickPriceItem(r, "1500000"); got.Text != "1,500,000" {
		t.Fatalf("pickPriceItem = %q", got.Text)
	}
}

func TestUpgradeSequenceEndsAtTheVillageCentre(t *testing.T) {
	if centerTap.X != 960 || centerTap.Y != 540 {
		t.Errorf("centerTap = %v, want the middle of a 1920x1080 screen", centerTap)
	}
	if centerTap == exitMenuTap {
		t.Error("the centre tap and the panel's close button are the same point")
	}
}

func TestThreeSearchAttempts(t *testing.T) {
	if maxSearchRestarts != 3 {
		t.Errorf("maxSearchRestarts = %d, want 3", maxSearchRestarts)
	}
}

func TestMangledNameDoesNotEatThePrice(t *testing.T) {
	rows := [][]Item{row("W@11", "8,500,000")}
	got := matchRows(rows, "8500000", "8500000")
	if want := []int{0}; !reflect.DeepEqual(got, want) {
		t.Fatalf("matchRows = %v, want %v", got, want)
	}
}

func TestRealRowsFromTheGame(t *testing.T) {
	rows := [][]Item{
		row("Dark Elixir Drill x 3", "10 625 000"),
		row("Gold Mine x 7", "7 225 000"),
		row("Crafting Station", "5 950 000"),
		row("Wall x 63", "8 500 000"),
		row("Hero Hall", "25 925 000"),
	}
	got := matchRows(rows, "8500000", "8500000")
	if want := []int{3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("matchRows = %v, want %v (the Wall row)", got, want)
	}
	if n := matchRows(rows, "7225000", "7225000"); len(n) != 1 || n[0] != 1 {
		t.Errorf("a non-wall price matched %v; the fallback should still find the row", n)
	}
}

func TestTapsLandInsideTheirButtons(t *testing.T) {
	type box struct {
		name           string
		p              image.Point
		x0, y0, x1, y1 int
	}
	for _, b := range []box{
		{"upgrade with gold", goldUpgradeTap, 405, 867, 580, 1035},
		{"upgrade with elixir", elixirUpgradeTap, 615, 867, 790, 1035},
		{"confirm", confirmTap, 1187, 870, 1500, 1000},
		{"open the build panel", buildMenuTap, 1698, 862, 1892, 1057},
	} {
		if b.p.X < b.x0 || b.p.X > b.x1 || b.p.Y < b.y0 || b.p.Y > b.y1 {
			t.Errorf("%s: %v is outside x %d..%d y %d..%d", b.name, b.p, b.x0, b.x1, b.y0, b.y1)
		}
	}

	for _, p := range []image.Point{goldUpgradeTap, elixirUpgradeTap, confirmTap, buildMenuTap, centerTap} {
		if p.X >= 825 && p.X <= 995 && p.Y >= 867 && p.Y <= 1035 {
			t.Errorf("%v lands on the gem upgrade button", p)
		}
	}
}
