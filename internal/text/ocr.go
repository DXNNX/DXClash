// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	TesseractInput  = "stdin"
	TesseractOutput = "stdout"
	TesseractExe    = "tesseract"

	TesseractFlagTessdata  = "--tessdata-dir"
	TesseractFlagPSM       = "--psm"
	TesseractFlagConfig    = "-c"
	TesseractFlagTSV       = "tsv"
	TesseractCharWhitelist = "tessedit_char_whitelist="

	TesseractPSMLine   = "7"
	TesseractPSMSparse = "11"

	TesseractLevelWord = "5"
)

const (
	WhitelistAmount     = "0123456789,"
	WhitelistPercentage = "0123456789%"
	WhitelistLetters    = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz "
	WordReturnHome      = "HOME"
	WordPick            = "PICK"
	WordClaim           = "CLAIM"
	WordContinue        = "CONTIN"
)

const (
	ErrTesseractNotFound = "tesseract.exe not found (put it in %s or install Tesseract-OCR)"
	ErrTesseractRun      = "tesseract: %w"
	ErrTesseractExit     = "tesseract exit %d: %s"
	ErrTemplateNotFound  = "template image not found: %s/0.png: %w"
)
