// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package assets

import (
	"embed"
	"fmt"
	"image"
	"image/png"

	"dxclash/internal/text"
)

//go:embed attacks/*.json storage_digits/*.png attack_digits/*.png icon/dxclash.png icons/*.svg
var files embed.FS

func Read(name string) ([]byte, error) { return files.ReadFile(name) }

type Action struct {
	Type     string `json:"type"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	X1       int    `json:"x1"`
	Y1       int    `json:"y1"`
	X2       int    `json:"x2"`
	Y2       int    `json:"y2"`
	Duration int    `json:"duration"`
}

func DigitTemplate(set string, d int) (image.Image, error) {
	f, err := files.Open(fmt.Sprintf(text.AssetDigitTemplate, set, d))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}
