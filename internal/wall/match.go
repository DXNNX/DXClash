// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package wall

import (
	"image"
	"log"
	"regexp"
	"strconv"
	"strings"

	"dxclash/internal/text"
)

var (
	reQuantityOnly = regexp.MustCompile(text.QuantityOnlyRegex)
	reNonDigit     = regexp.MustCompile(text.NonDigitRegex)
	reQuantity     = regexp.MustCompile(text.QuantityRegex)
	reWallName     = regexp.MustCompile(text.WallNameRegex)
	reNumber       = regexp.MustCompile(text.NumberRegex)
	reSpaceSep     = regexp.MustCompile(text.SpaceSepRegex)
)

func digitsOnly(s string) string { return reNonDigit.ReplaceAllString(s, "") }

func digitsInt(s string) int {
	n, _ := strconv.Atoi(digitsOnly(s))
	return n
}

func rowText(row []Item) string {
	parts := make([]string, len(row))
	for i, it := range row {
		parts[i] = it.Text
	}
	return strings.TrimSpace(strings.Join(parts, text.Space))
}

func pickPriceItem(row []Item, targetDigits string) Item {
	var best *Item
	for i := range row {
		it := &row[i]
		if reQuantityOnly.MatchString(it.Text) {
			continue
		}
		digits := digitsOnly(it.Text)
		if len(digits) < minPriceDigits {
			continue
		}
		if targetDigits != "" && strings.HasSuffix(digits, targetDigits) {
			return *it
		}
		if best == nil {
			best = it
		}
	}
	if best != nil {
		return *best
	}
	return row[0]
}

func priceCandidates(row string, items []Item) []string {
	noQty := reQuantity.ReplaceAllString(row, text.QuantityReplacement)
	var candidates []string
	for i, part := range reWallName.Split(noQty, -1) {
		if i == 0 {
			continue
		}
		if c := firstPrice(part); c != "" {
			candidates = append(candidates, c)
		}
	}
	for _, seq := range reNumber.FindAllString(noQty, -1) {
		if clean := reSpaceSep.ReplaceAllString(seq, ""); len(clean) >= minPriceDigits {
			candidates = append(candidates, clean)
		}
	}
	for _, it := range items {

		word := reQuantity.ReplaceAllString(it.Text, text.QuantityReplacement)
		if clean := digitsOnly(word); len(clean) >= minPriceDigits {
			candidates = append(candidates, clean)
		}
	}
	return dedupe(candidates)
}

func dedupe(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := in[:0]
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func firstPrice(s string) string {
	for _, seq := range reNumber.FindAllString(strings.TrimSpace(s), -1) {
		if clean := reSpaceSep.ReplaceAllString(seq, ""); len(clean) >= minPriceDigits {
			return clean
		}
	}
	return ""
}

func matchRows(rows [][]Item, targetDigits, targetNorm string) []int {
	var named, pricedOnly []int
	for idx, row := range rows {
		combined := rowText(row)
		lower := strings.ToLower(combined)
		candidates := priceCandidates(combined, row)
		log.Printf(text.LogWallRowScan, idx, combined, candidates, targetDigits)

		matched := strings.Contains(lower, targetNorm)
		if targetDigits != "" {
			matched = containsPrice(candidates, targetDigits)
		}
		if !matched {
			continue
		}
		if mentionsWall(lower) {
			log.Printf(text.LogWallMatchFound, idx, combined)
			named = append(named, idx)
		} else {
			pricedOnly = append(pricedOnly, idx)
		}
	}
	if len(named) > 0 {
		return named
	}
	for _, idx := range pricedOnly {
		log.Printf(text.LogWallMatchPriceOnly, idx, rowText(rows[idx]))
	}
	return pricedOnly
}

func containsPrice(candidates []string, targetDigits string) bool {
	for _, c := range candidates {
		if c == targetDigits {
			log.Printf(text.LogWallExactMatch, targetDigits, c)
			return true
		}
	}
	return false
}

func mentionsWall(lower string) bool {
	return strings.Contains(lower, text.WallWord) || strings.Contains(lower, text.WallWordOCR)
}

func normalizeResource(r string) string {
	if strings.ToLower(strings.TrimSpace(r)) == text.ResourceElixir {
		return text.ResourceElixir
	}
	return text.ResourceGold
}

func pointOf(it Item) image.Point { return image.Pt(it.XC, it.Y) }
