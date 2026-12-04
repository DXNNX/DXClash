// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ocr

import (
	"fmt"
	"image"
	"sync"

	"dxclash/assets"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

type DigitReader struct {
	height int

	glyph     uint8
	templates [digitCount]*image.Gray
}

func glyphThresholdOf(set string) uint8 {
	if set == text.SetAttackDigits {
		return lootGlyphThreshold
	}
	return glyphThreshold
}

var (
	readersMu sync.Mutex
	readers   = map[string]*DigitReader{}
)

func Digits(set string) (*DigitReader, error) {
	readersMu.Lock()
	defer readersMu.Unlock()
	if r, ok := readers[set]; ok {
		return r, nil
	}
	sample, err := assets.DigitTemplate(set, 0)
	if err != nil {
		return nil, fmt.Errorf(text.ErrTemplateNotFound, set, err)
	}
	r := &DigitReader{height: sample.Bounds().Dy(), glyph: glyphThresholdOf(set)}
	for d := 0; d < digitCount; d++ {
		img, err := assets.DigitTemplate(set, d)
		if err != nil {
			continue
		}
		r.templates[d] = vision.Threshold(r.toReaderHeight(vision.ToGray(img)), templateThreshold)
	}
	readers[set] = r
	return r, nil
}

func (r *DigitReader) toReaderHeight(g *image.Gray) *image.Gray {
	h := g.Rect.Dy()
	if h == r.height || h == 0 {
		return g
	}
	return vision.ResizeNearest(g, g.Rect.Dx()*r.height/h, r.height)
}

func (r *DigitReader) preprocess(crop *image.Gray) *image.Gray {
	big := crop
	if h := crop.Rect.Dy(); h > 0 && h != r.height {
		big = vision.ResizeSmooth(crop, crop.Rect.Dx()*r.height/h, r.height)
	}
	return vision.Invert(vision.Threshold(big, r.glyph))
}

func (r *DigitReader) recognize(glyph *image.Gray) (byte, bool) {
	best, bestDigit := -2.0, -1
	for d, tmpl := range r.templates {
		if tmpl == nil {
			continue
		}
		g := glyph
		if g.Rect.Dy() != tmpl.Rect.Dy() || g.Rect.Dx() != tmpl.Rect.Dx() {
			g = vision.ResizeSmooth(g, tmpl.Rect.Dx(), tmpl.Rect.Dy())
		}
		if s := vision.CorrCoeff(g, tmpl); s > best {
			best, bestDigit = s, d
		}
	}
	if bestDigit >= 0 && best > minCorrelation {
		return byte('0' + bestDigit), true
	}
	return 0, false
}

func (r *DigitReader) Read(crop *image.Gray, skipLeftEdge bool) string {
	bin := r.preprocess(crop)
	var out []byte
	right := 0
	for _, b := range vision.Blobs(vision.Invert(bin)) {
		if skipLeftEdge && b.Min.X < leftEdgeMargin {
			continue
		}
		if b.Dx() < minGlyphWidth || b.Dy() < minGlyphHeight {
			continue
		}
		if len(out) > 0 && b.Min.X-right > maxGlyphGap {
			break
		}
		if d, ok := r.recognize(vision.Sub(bin, b)); ok {
			out = append(out, d)
			right = b.Max.X
		}
	}
	return string(out)
}
