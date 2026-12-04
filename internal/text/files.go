// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	EnvAppData      = "APPDATA"
	EnvProgramFiles = "ProgramFiles"
	EnvADBPath      = "ADB_PATH"
	EnvTesseract    = "TESSERACT_PATH"
)

const (
	DirApp             = "DXClash"
	DirAppUnix         = ".dxclash"
	DirAppData         = "AppData"
	DirRoaming         = "Roaming"
	DirWallScreenshots = "wall_screenshots"
	DirTools           = "tools"
	DirAssets          = "assets"
	DirTesseract       = "tesseract"
	DirTesseractData   = "tessdata"
	DirTesseractInstal = "Tesseract-OCR"
	DirParent          = ".."
)

const (
	FileSettings    = "dxclash_settings.json"
	FileStatus      = "attack_status.json"
	FileBotLog      = "dxclash.log"
	FileWallCounter = "wall_counter.json"
	FileADBLog      = "DXClash_adb_debug.log"
	SuffixTemp      = ".tmp"
)

const (
	FileADBExe       = "adb.exe"
	FileADBWinAPI    = "AdbWinApi.dll"
	FileTesseractExe = "tesseract.exe"
)

const (
	FileWallArea      = "area.png"
	FileWallProcessed = "ocr_processed.png"
	FileWallInitial   = "initial_scan.png"

	FileWallSwipeFull = "swipe_%d_full.png"
	FileWallSwipeCrop = "swipe_%d_crop.png"
)

const (
	AssetDigitTemplate = "%s/%d.png"

	AssetIcon        = "icon/dxclash.png"
	SetStorageDigits = "storage_digits"
	SetAttackDigits  = "attack_digits"
)

const GOOSWindows = "windows"

const (
	DirRuntime        = "runtime"
	FilePayloadADB    = "adb.zip"
	FilePayloadTess   = "tesseract.zip"
	FileRuntimeStamp  = ".unpacked"
	PayloadDir        = "payload"
	RuntimeTesseract  = "tesseract/tesseract.exe"
	RuntimeStampWidth = 16
)

const (
	DirAttacks = "attacks"

	AssetAttack = "attacks/%s.json"

	AttackDefault = "default"
)
