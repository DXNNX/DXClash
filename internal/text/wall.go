// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	ResourceGold   = "gold"
	ResourceElixir = "elixir"
)

const (
	WallWord      = "wall"
	WallWordOCR   = "wa11"
	WallNameRegex = `(?i)(?:wa11|wall|wa1l|wal1)`
)

const (
	QuantityOnlyRegex = `(?i)^\s*[x×]\s*\d+\s*$`

	NonDigitRegex = `\D`

	QuantityRegex = `(?i)(^|[^A-Za-z])[x×]\s*\d+\b`

	NumberRegex = `\d[\d\s,]*\d|\d+`

	SpaceSepRegex = `[\s,]`

	QuantityReplacement = "${1}"
)

var DigitLookAlikes = []string{
	"o", "0", "O", "0", "@", "0",
	"l", "1", "I", "1",
	"S", "5", "s", "5",
	"B", "8", "G", "6",
}

const DigitLookAlikeSet = "oOlISsBbGg@"

const (
	LogWallScreenshotErr  = "[WALL] %v"
	LogWallSaveFail       = "[WALL] Failed to save screenshot: %v"
	LogWallSaveOCRFail    = "[WALL] Failed to save OCR processed image: %v"
	LogWallSaveInitFail   = "[WALL] Failed to save initial screenshot: %v"
	LogWallOCRFail        = "[WALL] OCR failed: %v"
	LogWallOCRRaw         = "[WALL] OCR found %d raw items"
	LogWallOCRCleaned     = "[WALL] OCR detected: '%s' -> cleaned: '%s' at %v"
	LogWallOCRDetected    = "[WALL] OCR detected text: '%s' at %v"
	LogWallOCRFiltered    = "[WALL] OCR filtered to %d items (conf >= %.1f)"
	LogWallRowScan        = "[WALL] Row %d: combined='%s' cost_candidates=%q target_digits='%s'"
	LogWallExactMatch     = "[WALL] Exact match: target='%s' candidate='%s'"
	LogWallMatchFound     = "[WALL] MATCH FOUND! Row %d matches target. Combined: '%s'"
	LogWallMatchMissed    = "[WALL] Row %d has 'Wall' but target doesn't match: '%s'"
	LogWallMatchPriceOnly = "[WALL] Row %d matches the price but does not read as a wall, using it anyway: '%s'"

	LogWallSwipeIssued  = "[WALL] looking_for_more: swipe issued"
	LogWallMaxUpgrades  = "[WALL] reached max_upgrades limit: %d"
	LogWallTapping      = "[WALL] tapping matched item at screen coords: (%d, %d)"
	LogWallCounterTotal = "[WALL] Wall upgrade counter updated: %d total upgrades"
	LogWallInitMatches  = "[WALL] initial matches: %v"
	LogWallSuccess      = "[WALL] SUCCESS: completed %d/%d upgrades"
	LogWallScrollLimit  = "[WALL] stopping: reached scroll limit=%d (completed %d upgrades)"
	LogWallScanLoop     = "[WALL] scan loop #%d (completed %d upgrades)"
	LogWallNoRows       = "[WALL] no OCR rows after swipe, continuing..."
	LogWallNoDigitRows  = "[WALL] no digit rows found, continuing to search..."
	LogWallRowsSame     = "[WALL] rows unchanged since last swipe"
	LogWallRowsSameStop = "[WALL] stopping: rows unchanged and the upgrade target is met"
	LogWallSwipeMatches = "[WALL] matches after swipe #%d: %v"
	LogWallNoMatches    = "[WALL] no matches found in loop #%d"
	LogWallScanDone     = "[WALL] finished scanning: performed %d upgrades"
	LogWallNotFound     = "[WALL] wall not found - exiting build menu"
)

const (
	LogWallIntStart      = "[Wall Integration] Starting wall upgrade process... target cost: %s"
	LogWallIntResErr     = "[Wall Integration] Error getting resources: %v"
	LogWallIntNoRes      = "[Wall Integration] No resources detected, aborting"
	LogWallIntBudget     = "[Wall Integration] Gold: %s -> %d upgrades | Elixir: %s -> %d upgrades | Target cost: %s"
	LogWallIntNoBudget   = "[Wall Integration] No upgrades possible with current resources"
	LogWallIntAttempting = "[Wall Integration] Attempting %d %s upgrades..."
	LogWallIntComplete   = "[Wall Integration] Wall upgrade process complete! Total upgrades performed: %d"
	LogWallIntAttempt    = "[Wall Integration] %s upgrade %d/%d"
	LogWallIntRestart    = "[Wall Integration] Wall not found (search %d/%d) - restarting from the build menu"
	LogWallIntNoneFound  = "[Wall Integration] No %s upgrades found on attempt %d"
	LogWallIntOK         = "[Wall Integration] %s upgrade %d successful (%d/%d completed)"
	LogWallIntSeqDone    = "[Wall Integration] %s upgrade sequence complete: %d/%d upgrades performed"
	LogWallIntPlan       = "[Wall Integration] Paying with gold=%v elixir=%v (full storages decide)"
	LogWallIntSkipRes    = "[Wall Integration] Skipping %s: its storage is not full"
)

const (
	ReasonNoResources           = "No resources detected"
	ReasonNoPayment             = "No resource selected to pay with"
	ReasonInsufficientResources = "Insufficient resources for upgrades"
)

const ReasonWallNotFound = "no wall at that price was found"
