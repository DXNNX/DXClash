// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package game

import (
	"context"
	"fmt"
	"image"
	"log"
	"regexp"
	"strconv"
	"time"

	"dxclash/internal/ocr"
	"dxclash/internal/runctl"
	"dxclash/internal/status"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

const (
	minPercent = 0
	maxPercent = 100

	highPercent = 90

	minProgress = 1

	unreadable = -1
)

var (
	rePercentSign  = regexp.MustCompile(text.PercentSignRegex)
	reLeadingDigit = regexp.MustCompile(text.LeadingDigitsRegex)
)

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func inRange(p int) bool { return p >= minPercent && p <= maxPercent }

func ParsePercentage(raw string) int {
	if m := rePercentSign.FindStringSubmatch(raw); m != nil {
		p, _ := strconv.Atoi(m[1])
		log.Printf(text.LogPercentWithSign, p)
		if inRange(p) {
			return p
		}
	}
	if len(raw) >= 3 {
		for _, cand := range []string{raw[:2], raw[:3]} {
			if !isDigits(cand) {
				continue
			}
			if p, _ := strconv.Atoi(cand); inRange(p) {
				log.Printf(text.LogPercentMisread, raw, p)
				return p
			}
		}
	}
	if m := reLeadingDigit.FindStringSubmatch(raw); m != nil {
		p, _ := strconv.Atoi(m[1])
		log.Printf(text.LogPercentFirstDigit, raw, p)
		return p
	}
	log.Printf(text.LogPercentNotFound, raw)
	return unreadable
}

func ReadPercentage(img image.Image, box image.Rectangle) int {
	crop := vision.CropGray(img, box)
	proc := vision.DarkTextOnLight(vision.Threshold(vision.ScaleCubic(crop, percentScale), percentThreshold))
	line, err := ocr.Line(proc, text.WhitelistPercentage)
	if err != nil {
		log.Printf(text.LogPercentExtractErr, err)
		return unreadable
	}
	log.Printf(text.LogPercentRawText, line)
	return ParsePercentage(line)
}

type MonitorResult struct {
	ShouldSkip bool
	Reason     string
	Duration   int
}

func MonitorPercentage(ctx context.Context, checkInterval, maxDuration float64, onSkip, onComplete func()) MonitorResult {
	start := time.Now()
	since := func() float64 { return time.Since(start).Seconds() }
	last := unreadable
	baselineSet := false
	checks := 0

	log.Printf(text.LogMonitorStart, maxDuration, checkInterval)
	for since() < maxDuration {
		checks++
		elapsed := since()

		img, err := Screenshot()
		if err != nil {
			logAndRecord(text.TagPercentExcept, fmt.Sprintf(text.LogMonitorCheckErr, checks, err), err)
			runctl.Sleep(ctx, checkInterval)
			continue
		}
		// An event hands out reward picks during an attack - around 33%,
		// again around 70%, and at 100% - and each one hangs a banner over
		// the battle. Damage does not move while the player is meant to be
		// choosing, so a reading taken across one would look like a stalled
		// attack. Skip the comparison and take a fresh baseline afterwards.
		if PickRewardIn(img) {
			log.Printf(text.LogMonitorPickWait, checks)
			baselineSet = false
			runctl.Sleep(ctx, checkInterval)
			continue
		}

		current := ReadPercentage(img, PercentageCropBox)

		if current < 0 {
			logAndRecord(text.TagPercentOCRFail, fmt.Sprintf(text.LogMonitorUnreadable, checks, elapsed), nil)
			if last >= highPercent && last <= maxPercent {
				logAndRecord(text.TagPercentHighEnd, fmt.Sprintf(text.LogMonitorHighEnd, last), nil)
				if onComplete != nil {
					onComplete()
				}
				return MonitorResult{false, text.ReasonAttackComplete, int(elapsed)}
			}
			runctl.Sleep(ctx, checkInterval)
			continue
		}

		log.Printf(text.LogMonitorCurrent, checks, elapsed, current)
		if current > maxPercent {
			log.Printf(text.LogMonitorInvalid, current)
			runctl.Sleep(ctx, checkInterval)
			continue
		}

		if !baselineSet {
			baselineSet, last = true, current
			log.Printf(text.LogMonitorBaseline, current)
		} else {
			diff := current - last
			if diff < 0 {
				diff = -diff
			}
			log.Printf(text.LogMonitorChange, last, current, diff)
			if diff < minProgress {
				log.Printf(text.LogMonitorNoProgress, diff)
				if onSkip != nil {
					onSkip()
				}
				return MonitorResult{true, fmt.Sprintf(text.ReasonNoProgress, diff), int(elapsed)}
			}
			log.Printf(text.LogMonitorProgress, diff)
			last = current
		}
		runctl.Sleep(ctx, checkInterval)
	}
	log.Print(text.LogMonitorFinished)
	return MonitorResult{false, text.ReasonFullDuration, int(since())}
}

func logAndRecord(tag, msg string, err error) {
	log.Print(msg)
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	status.LogADB([]string{tag}, tagCode(tag), msg, detail)
}

func tagCode(tag string) string {
	if tag == text.TagPercentOCRFail {
		return text.TagOCRFail
	}
	return tag
}
