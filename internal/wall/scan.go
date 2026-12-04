// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package wall

import (
	"image"
	"log"
	"sort"
	"strings"
	"unicode"

	"dxclash/internal/game"
	"dxclash/internal/ocr"
	"dxclash/internal/text"
)

type Item struct {
	X, XC, Y int
	Text     string
}

var digitFixer = strings.NewReplacer(text.DigitLookAlikes...)

func cleanNumericWords(raw string) string {
	words := strings.Fields(raw)
	for i, w := range words {
		if isMostlyDigits(w) {
			words[i] = digitFixer.Replace(w)
		}
	}
	return strings.Join(words, text.Space)
}

func isMostlyDigits(w string) bool {
	total, digitish := 0, 0
	for _, c := range w {
		total++
		if unicode.IsDigit(c) || strings.ContainsRune(text.DigitLookAlikeSet, c) {
			digitish++
		}
	}
	return total > 0 && float64(digitish)/float64(total) > digitishRatio
}

func scanAreaItems(region image.Rectangle) [][]Item {
	img, err := game.Screenshot()
	if err != nil {
		log.Printf(text.LogWallScreenshotErr, err)
		return nil
	}
	proc := preprocess(img, region)
	saveShot(text.FileWallProcessed, proc, text.LogWallSaveOCRFail)
	words, err := ocr.Words(proc)
	if err != nil {
		log.Printf(text.LogWallOCRFail, err)
		return nil
	}
	log.Printf(text.LogWallOCRRaw, len(words))

	items := toItems(words, region)
	log.Printf(text.LogWallOCRFiltered, len(items), minConfidence)
	if len(items) == 0 {
		return nil
	}
	return groupRows(items)
}

func toItems(words []ocr.Word, region image.Rectangle) []Item {
	var items []Item
	for _, w := range words {
		if w.Conf < minConfidence {
			continue
		}
		cleaned := cleanNumericWords(w.Text)
		if cleaned != w.Text {
			log.Printf(text.LogWallOCRCleaned, w.Text, cleaned, w.Box)
		} else {
			log.Printf(text.LogWallOCRDetected, cleaned, w.Box)
		}
		items = append(items, Item{
			X:    w.Box.Min.X/listScale + region.Min.X,
			XC:   (w.Box.Min.X+w.Box.Max.X)/2/listScale + region.Min.X,
			Y:    (w.Box.Min.Y+w.Box.Max.Y)/2/listScale + region.Min.Y,
			Text: cleaned,
		})
	}
	return items
}

func groupRows(items []Item) [][]Item {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Y < items[j].Y })
	var rows [][]Item
	for _, it := range items {
		if len(rows) > 0 && belongsToRow(it, rows[len(rows)-1]) {
			rows[len(rows)-1] = append(rows[len(rows)-1], it)
			continue
		}
		rows = append(rows, []Item{it})
	}
	for _, row := range rows {
		sort.SliceStable(row, func(i, j int) bool { return row[i].X < row[j].X })
	}
	return rows
}

func belongsToRow(it Item, row []Item) bool {
	sum := 0
	for _, r := range row {
		sum += r.Y
	}
	d := float64(it.Y) - float64(sum)/float64(len(row))
	return d <= rowThreshold && d >= -rowThreshold
}

func rowKey(rows [][]Item) string {
	var b strings.Builder
	for _, row := range rows {
		b.WriteString(rowText(row))
		b.WriteByte('\n')
	}
	return b.String()
}

func hasDigitRow(rows [][]Item) bool {
	for _, row := range rows {
		for _, it := range row {
			if strings.ContainsFunc(it.Text, unicode.IsDigit) {
				return true
			}
		}
	}
	return false
}
