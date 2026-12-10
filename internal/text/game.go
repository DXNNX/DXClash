// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	LabelGold         = "gold"
	LabelElixir       = "elixir"
	LabelDarkElixir   = "dark_elixir"
	LabelMyGold       = "my_gold"
	LabelMyElixir     = "my_elixir"
	LabelMyDarkElixir = "my_dark_elixir"
)

const (
	LogOCRError         = "[OCR] %v"
	LogLootTemplateFail = "[LOOT] %s: %v"
	LogStorageRawValue  = "[DEBUG %s] Raw recognized value: '%s'"
	LogStorageOCRValue  = "[DEBUG OCR %s] %d"
	LogStorageTmplFail  = "[DEBUG] Template matching failed: %v"
	LogStorageFallback  = "[DEBUG] Template results: gold=%d, elixir=%d, dark_elixir=%d - using OCR fallback"
)

const (
	LogPercentWithSign   = "[PERCENTAGE OCR] Found percentage with %%: %d%%"
	LogPercentMisread    = "[PERCENTAGE OCR] Detected misread %% symbol: '%s' -> %d%%"
	LogPercentFirstDigit = "[PERCENTAGE OCR] Using first digits: '%s' -> %d%%"
	LogPercentNotFound   = "[PERCENTAGE OCR] No valid percentage found in text: '%s'"
	LogPercentRawText    = "[PERCENTAGE OCR] Raw text detected: '%s'"
	LogPercentExtractErr = "Error extracting percentage: %v"

	LogMonitorStart      = "[PERCENTAGE] Starting continuous monitoring for %.0fs, checking every %.0fs"
	LogMonitorCheckErr   = "[PERCENTAGE] Error during check #%d: %v"
	LogMonitorUnreadable = "[PERCENTAGE] Check #%d (%.0fs): Could not read percentage, continuing..."
	LogMonitorHighEnd    = "[PERCENTAGE] Last valid percentage was %d (in 90s), assuming attack complete."
	LogMonitorCurrent    = "[PERCENTAGE] Check #%d (%.0fs): Current = %d%%"
	LogMonitorInvalid    = "[PERCENTAGE] Invalid OCR reading (%d%%), skipping this check..."
	LogMonitorBaseline   = "[PERCENTAGE] Baseline set: %d%%"
	LogMonitorChange     = "[PERCENTAGE] Change from last check: %d%% -> %d%% (diff: %d%%)"
	LogMonitorNoProgress = "[PERCENTAGE] No progress detected! (diff: %d%%) - triggering skip"
	LogMonitorProgress   = "[PERCENTAGE] Progress detected (%d%% change), continuing monitoring..."
	LogMonitorFinished   = "[PERCENTAGE] Monitoring completed - full attack duration reached"
)

const (
	ReasonAttackComplete   = "Attack completed - percentage disappeared after high value"
	ReasonNoProgress       = "No progress detected between checks (diff: %d%%)"
	ReasonFullDuration     = "Full attack duration completed"
	LogMonitorPickWait     = "[MONITOR] Check %d: reward pick on screen, waiting it out"
	LogMonitorPickNoEnd    = "[MONITOR] Reward pick on screen: waiting %.0fs instead of ending the battle"
	LogMonitorPickLookFail = "[MONITOR] Could not check for a reward pick: %v"
)

const (
	PercentSignRegex = `(\d{1,3})%`

	LeadingDigitsRegex = `^(\d{1,2})`
)

const LogGainedTemplateFail = "[LOOT] Template reader unavailable for gained %s: %v"
