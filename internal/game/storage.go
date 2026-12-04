// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"image"
	"log"

	"dxclash/internal/ocr"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

func CurrentStorages(debug bool) (gold, elixir, darkElixir int, err error) {
	img, err := Screenshot()
	if err != nil {
		return 0, 0, 0, err
	}
	reader, terr := ocr.Digits(text.SetStorageDigits)
	if terr != nil {
		if debug {
			log.Printf(text.LogStorageTmplFail, terr)
		}
		return storagesOCR(img, debug)
	}
	read := func(box image.Rectangle, label string) int {

		v := reader.Read(vision.CropGray(img, box), label == text.LabelMyGold)
		if debug {
			log.Printf(text.LogStorageRawValue, label, v)
		}
		return atoi(v)
	}
	gold = read(MyGoldCropBox, text.LabelMyGold)
	elixir = read(MyElixirCropBox, text.LabelMyElixir)
	darkElixir = read(MyDarkElixirCropBox, text.LabelMyDarkElixir)

	if elixir == 0 || darkElixir == 0 {
		if debug {
			log.Printf(text.LogStorageFallback, gold, elixir, darkElixir)
		}
		_, e2, d2, _ := storagesOCR(img, debug)
		if elixir == 0 {
			elixir = e2
		}
		if darkElixir == 0 {
			darkElixir = d2
		}
	}
	return gold, elixir, darkElixir, nil
}

func storagesOCR(img image.Image, debug bool) (int, int, int, error) {
	read := func(box image.Rectangle, label string) int {
		v := tesseractNumber(vision.CropGray(img, box), fallbackThreshold)
		if debug {
			log.Printf(text.LogStorageOCRValue, label, v)
		}
		return v
	}
	return read(MyGoldCropBox, text.LabelGold),
		read(MyElixirCropBox, text.LabelElixir),
		read(MyDarkElixirCropBox, text.LabelDarkElixir), nil
}
