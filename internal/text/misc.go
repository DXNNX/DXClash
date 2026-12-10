// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	DefaultAmount         = "0"
	DefaultWallTargetCost = "1500000"

	// What a fresh install hunts for until the user says otherwise.
	DefaultMinGold   = "500000"
	DefaultMinElixir = "500000"

	DefaultTapsPerTroop = 19

	// Attack length the bot waits out before it heads home.
	DefaultAttackMinutes = 3
	DefaultAttackSeconds = 5
)

const ThousandsSeparator = ","

const (
	ErrParseAsset = "parse %s: %w"
)

const ErrPanic = "%v"

const Space = " "

const (
	ErrNoPayload      = "this build carries no embedded runtime: rebuild with build.ps1"
	ErrPayloadEscape  = "refusing to unpack %q outside the runtime folder"
	ErrPayloadRead    = "unpack %s: %w"
	LogRuntimeUnpack  = "[RUNTIME] Unpacking the embedded adb and Tesseract into %s"
	LogRuntimeReady   = "[RUNTIME] Runtime ready at %s"
	LogRuntimeFailed  = "[RUNTIME] %v"
	LogSelfTestOK     = "selftest: runtime at %s, adb and Tesseract both answer"
	ErrSelfTestNoFile = "selftest: %s is missing from the unpacked runtime"
	ErrSelfTestRun    = "selftest: %s did not run: %v"
	ErrSelfTestNoTSV  = "selftest: Tesseract has no tsv output mode (tessdata/configs missing)"
	FlagSelfTest      = "--selftest"
)
