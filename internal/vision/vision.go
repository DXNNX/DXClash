// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package vision

import (
	"image"
	"image/png"
	"math"
	"os"
	"sort"

	"golang.org/x/image/draw"
)

func Rect(l, t, r, b int) image.Rectangle { return image.Rect(l, t, r, b) }

func CropGray(img image.Image, box image.Rectangle) *image.Gray {
	box = box.Intersect(img.Bounds())
	out := image.NewGray(image.Rect(0, 0, box.Dx(), box.Dy()))
	for y := 0; y < box.Dy(); y++ {
		for x := 0; x < box.Dx(); x++ {
			r, g, b, _ := img.At(box.Min.X+x, box.Min.Y+y).RGBA()
			l := (19595*(r>>8) + 38470*(g>>8) + 7471*(b>>8) + 1<<15) >> 16
			out.Pix[y*out.Stride+x] = uint8(l)
		}
	}
	return out
}

func ToGray(img image.Image) *image.Gray {
	if g, ok := img.(*image.Gray); ok && g.Rect.Min == (image.Point{}) {
		return g
	}
	return CropGray(img, img.Bounds())
}

func ScaleCubic(g *image.Gray, f float64) *image.Gray {
	w := int(math.Round(float64(g.Rect.Dx()) * f))
	h := int(math.Round(float64(g.Rect.Dy()) * f))
	dst := image.NewGray(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Rect, g, g.Rect, draw.Src, nil)
	return dst
}

func ResizeSmooth(g *image.Gray, w, h int) *image.Gray {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewGray(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Rect, g, g.Rect, draw.Src, nil)
	return dst
}

func ResizeNearest(g *image.Gray, w, h int) *image.Gray {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	dst := image.NewGray(image.Rect(0, 0, w, h))
	sw, sh := g.Rect.Dx(), g.Rect.Dy()
	for y := 0; y < h; y++ {
		sy := y * sh / h
		for x := 0; x < w; x++ {
			sx := x * sw / w
			dst.Pix[y*dst.Stride+x] = g.GrayAt(g.Rect.Min.X+sx, g.Rect.Min.Y+sy).Y
		}
	}
	return dst
}

func Threshold(g *image.Gray, t uint8) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, g.Rect.Dx(), g.Rect.Dy()))
	for y := 0; y < g.Rect.Dy(); y++ {
		for x := 0; x < g.Rect.Dx(); x++ {
			if g.GrayAt(g.Rect.Min.X+x, g.Rect.Min.Y+y).Y > t {
				dst.Pix[y*dst.Stride+x] = 255
			}
		}
	}
	return dst
}

func Invert(g *image.Gray) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, g.Rect.Dx(), g.Rect.Dy()))
	for y := 0; y < g.Rect.Dy(); y++ {
		for x := 0; x < g.Rect.Dx(); x++ {
			dst.Pix[y*dst.Stride+x] = 255 - g.GrayAt(g.Rect.Min.X+x, g.Rect.Min.Y+y).Y
		}
	}
	return dst
}

func DarkTextOnLight(bin *image.Gray) *image.Gray {
	black := 0
	for _, v := range bin.Pix {
		if v == 0 {
			black++
		}
	}
	if black > len(bin.Pix)-black {
		return Invert(bin)
	}
	return bin
}

func Sub(g *image.Gray, r image.Rectangle) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := 0; y < r.Dy(); y++ {
		for x := 0; x < r.Dx(); x++ {
			dst.Pix[y*dst.Stride+x] = g.GrayAt(g.Rect.Min.X+r.Min.X+x, g.Rect.Min.Y+r.Min.Y+y).Y
		}
	}
	return dst
}

func Blobs(bin *image.Gray) []image.Rectangle {
	w, h := bin.Rect.Dx(), bin.Rect.Dy()
	seen := make([]bool, w*h)
	var boxes []image.Rectangle
	stack := make([]int, 0, 256)
	for start := 0; start < w*h; start++ {
		if seen[start] || bin.Pix[(start/w)*bin.Stride+start%w] == 0 {
			continue
		}
		box := image.Rect(start%w, start/w, start%w+1, start/w+1)
		seen[start] = true
		stack = append(stack[:0], start)
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			px, py := p%w, p/w
			box = box.Union(image.Rect(px, py, px+1, py+1))
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := px+dx, py+dy
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						continue
					}
					n := ny*w + nx
					if !seen[n] && bin.Pix[ny*bin.Stride+nx] != 0 {
						seen[n] = true
						stack = append(stack, n)
					}
				}
			}
		}
		boxes = append(boxes, box)
	}
	sort.SliceStable(boxes, func(i, j int) bool { return boxes[i].Min.X < boxes[j].Min.X })
	return boxes
}

func CorrCoeff(a, b *image.Gray) float64 {
	n := float64(len(a.Pix))
	var sa, sb float64
	for i := range a.Pix {
		sa += float64(a.Pix[i])
		sb += float64(b.Pix[i])
	}
	ma, mb := sa/n, sb/n
	var num, da, db float64
	for i := range a.Pix {
		x, y := float64(a.Pix[i])-ma, float64(b.Pix[i])-mb
		num += x * y
		da += x * x
		db += y * y
	}
	if da == 0 || db == 0 {
		return 0
	}
	return num / math.Sqrt(da*db)
}

func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
