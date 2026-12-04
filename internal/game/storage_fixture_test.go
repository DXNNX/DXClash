// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"testing"

	"dxclash/internal/ocr"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

func TestStoragesStillReadTheVillageScreen(t *testing.T) {
	img := loadPNG(t, "../../fixtures/village.png")
	r, err := ocr.Digits(text.SetStorageDigits)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"4870771", "4918465", "500000"}
	got := []string{
		r.Read(vision.CropGray(img, MyGoldCropBox), true),
		r.Read(vision.CropGray(img, MyElixirCropBox), false),
		r.Read(vision.CropGray(img, MyDarkElixirCropBox), false),
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("storage %d = %q, want %q", i, got[i], want[i])
		}
	}
}
