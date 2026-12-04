// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ocr

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"dxclash/internal/paths"
	"dxclash/internal/proc"
	"dxclash/internal/text"
)

const tesseractTimeout = 30 * time.Second

const (
	colLevel = 0
	colLeft  = 6
	colTop   = 7
	colWidth = 8
	colHeigh = 9
	colConf  = 10
	colText  = 11
	colCount = 12
)

const confidenceScale = 100

func tesseractExe() (string, error) {
	bundled := filepath.Join(paths.ExeDir(), text.DirTesseract)
	for _, c := range []string{
		filepath.Join(bundled, text.FileTesseractExe),
		os.Getenv(text.EnvTesseract),
		filepath.Join(os.Getenv(text.EnvProgramFiles), text.DirTesseractInstal, text.FileTesseractExe),
	} {
		if c == "" {
			continue
		}
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	if p, err := exec.LookPath(text.TesseractExe); err == nil {
		return p, nil
	}
	return "", fmt.Errorf(text.ErrTesseractNotFound, bundled)
}

func runTesseract(img image.Image, args ...string) (string, error) {
	exe, err := tesseractExe()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	full := []string{text.TesseractInput, text.TesseractOutput}
	if td := filepath.Join(filepath.Dir(exe), text.DirTesseractData); dirExists(td) {
		full = append(full, text.TesseractFlagTessdata, td)
	}
	full = append(full, args...)
	res, err := proc.Run(tesseractTimeout, buf.Bytes(), exe, full...)
	if err != nil {
		return "", fmt.Errorf(text.ErrTesseractRun, err)
	}
	if res.ReturnCode != 0 {
		return "", fmt.Errorf(text.ErrTesseractExit, res.ReturnCode, strings.TrimSpace(string(res.Stderr)))
	}
	return string(res.Stdout), nil
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func Line(img image.Image, whitelist string) (string, error) {
	args := []string{text.TesseractFlagPSM, text.TesseractPSMLine}
	if whitelist != "" {
		args = append(args, text.TesseractFlagConfig, text.TesseractCharWhitelist+whitelist)
	}
	out, err := runTesseract(img, args...)
	return strings.TrimSpace(out), err
}

type Word struct {
	Box  image.Rectangle
	Text string
	Conf float64
}

func Words(img image.Image) ([]Word, error) {
	out, err := runTesseract(img, text.TesseractFlagPSM, text.TesseractPSMSparse, text.TesseractFlagTSV)
	if err != nil {
		return nil, err
	}
	return parseWordTSV(out)
}

func parseWordTSV(tsv string) ([]Word, error) {
	r := csv.NewReader(strings.NewReader(tsv))
	r.Comma = '\t'
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	var words []Word
	header := true
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return words, nil
		}
		if err != nil {
			return words, err
		}
		if header {
			header = false
			continue
		}
		if len(rec) < colCount || rec[colLevel] != text.TesseractLevelWord {
			continue
		}
		word := strings.TrimSpace(rec[colText])
		if word == "" {
			continue
		}
		left, _ := strconv.Atoi(rec[colLeft])
		top, _ := strconv.Atoi(rec[colTop])
		w, _ := strconv.Atoi(rec[colWidth])
		h, _ := strconv.Atoi(rec[colHeigh])
		conf, _ := strconv.ParseFloat(rec[colConf], 64)
		words = append(words, Word{
			Box:  image.Rect(left, top, left+w, top+h),
			Text: word,
			Conf: conf / confidenceScale,
		})
	}
}
