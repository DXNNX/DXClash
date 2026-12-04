// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"log"

	"dxclash/internal/ocr"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

type Loot struct {
	Gold       int
	Elixir     int
	DarkElixir int
}

func (l Loot) Add(o Loot) Loot {
	return Loot{l.Gold + o.Gold, l.Elixir + o.Elixir, l.DarkElixir + o.DarkElixir}
}

func (l Loot) Empty() bool { return l.Gold == 0 && l.Elixir == 0 && l.DarkElixir == 0 }

func gainedValue(img image.Image, box image.Rectangle, label string) int {
	crop := vision.CropGray(img, box)
	if r, err := ocr.Digits(text.SetStorageDigits); err == nil {
		if v := atoi(r.Read(crop, false)); v > 0 {
			return v
		}
	} else {
		log.Printf(text.LogGainedTemplateFail, label, err)
	}
	return tesseractNumber(crop, gainedThreshold)
}

func GainedIn(img image.Image) Loot {
	return Loot{
		Gold:       gainedValue(img, GainedGoldBox, text.LabelGold),
		Elixir:     gainedValue(img, GainedElixirBox, text.LabelElixir),
		DarkElixir: gainedValue(img, GainedDarkBox, text.LabelDarkElixir),
	}
}

func ReadGained() (Loot, error) {
	img, err := Screenshot()
	if err != nil {
		return Loot{}, err
	}
	return GainedIn(img), nil
}
