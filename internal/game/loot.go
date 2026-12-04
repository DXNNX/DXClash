// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"log"
	"strconv"
	"strings"
	"unicode"

	"dxclash/internal/adb"
	"dxclash/internal/ocr"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

func Screenshot() (image.Image, error) { return adb.Default.Screenshot() }

func digitsOf(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) && r < unicode.MaxASCII {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func atoi(s string) int {
	if len(s) > maxDigits {
		s = s[:maxDigits]
	}
	n, _ := strconv.Atoi(s)
	return n
}

func tesseractNumber(crop *image.Gray, threshold uint8) int {
	proc := vision.DarkTextOnLight(vision.Threshold(vision.ScaleCubic(crop, amountScale), threshold))
	line, err := ocr.Line(proc, text.WhitelistAmount)
	if err != nil {
		log.Printf(text.LogOCRError, err)
		return 0
	}
	return atoi(digitsOf(line))
}

func lootValue(img image.Image, box image.Rectangle, label string) int {
	crop := vision.CropGray(img, box)
	if r, err := ocr.Digits(text.SetAttackDigits); err == nil {
		if v := atoi(r.Read(crop, false)); v > 0 {
			return v
		}
	} else {
		log.Printf(text.LogLootTemplateFail, label, err)
	}
	return tesseractNumber(crop, lootThreshold)
}

func ReadLoot() (gold, elixir, darkElixir int, err error) {
	img, err := Screenshot()
	if err != nil {
		return 0, 0, 0, err
	}
	return lootValue(img, GoldCropBox, text.LabelGold),
		lootValue(img, ElixirCropBox, text.LabelElixir),
		lootValue(img, DarkElixirCropBox, text.LabelDarkElixir), nil
}
