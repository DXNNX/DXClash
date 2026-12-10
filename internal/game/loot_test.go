// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const lootCorpus = "../../loot-corpus"

func loadPNG(t *testing.T, name string) image.Image {
	t.Helper()
	img, err := readPNG(name)
	if err != nil {
		t.Skipf("no screenshot at %s: %v", name, err)
	}
	return img
}

func readPNG(name string) (image.Image, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func readLootFrom(img image.Image) (gold, elixir, darkElixir int) {
	return lootValue(img, GoldCropBox, "gold"),
		lootValue(img, ElixirCropBox, "elixir"),
		lootValue(img, DarkElixirCropBox, "dark_elixir")
}

func TestLootIsReadFromTheAttackScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/scouting.png")
	gold, elixir, dark := readLootFrom(img)
	if gold != 852098 || elixir != 412985 || dark != 5067 {
		t.Errorf("read %d/%d/%d, want 852098/412985/5067", gold, elixir, dark)
	}
}

func TestLootCorpus(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(lootCorpus, "*.png"))
	if err != nil || len(files) == 0 {
		t.Skipf("no loot corpus at %s", lootCorpus)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			want, err := amountsOf(filepath.Base(file))
			if err != nil {
				t.Skipf("%v", err)
			}
			gold, elixir, dark := readLootFrom(loadPNG(t, file))
			if got := [3]int{gold, elixir, dark}; got != want {
				t.Errorf("read %v, the file name says %v", got, want)
			}
		})
	}
}

func amountsOf(name string) ([3]int, error) {
	var out [3]int
	parts := strings.Split(strings.TrimSuffix(name, ".png"), "-")
	if len(parts) != 3 {
		return out, strconv.ErrSyntax
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, err
		}
		out[i] = n
	}
	return out, nil
}
