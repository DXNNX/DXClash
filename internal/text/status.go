// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	StatusMaxStorage   = "max_storage"
	StatusCoCClosed    = "coc_closed"
	StatusWallProgress = "wall_upgrade_in_progress"
	StatusWallDone     = "wall_upgrades_completed"
	StatusErrorRecover = "error_recovery"
)

const (
	KeyStatus            = "status"
	KeyGold              = "gold"
	KeyElixir            = "elixir"
	KeyDarkElixir        = "dark_elixir"
	KeySkipped           = "skipped"
	KeyAttacks           = "attacks"
	KeyBaseID            = "base_id"
	KeyError             = "error"
	KeyCurrentUpgrade    = "current_upgrade"
	KeyTotalWallUpgrades = "total_wall_upgrades"
	KeyWallThisSession   = "wall_upgrades_this_session"
	KeySessionGold       = "session_gold"
	KeySessionElixir     = "session_elixir"
	KeySessionDark       = "session_dark_elixir"
	KeyPhase             = "phase"
)

// Phases are the short line the Main tab shows while the bot runs: what it
// is doing right now, in the user's words rather than the log's.
const (
	PhaseStarting    = "Starting"
	PhaseVillage     = "Opening attack screen"
	PhaseSearching   = "Searching base"
	PhaseAttacking   = "Attacking"
	PhaseBattleWait  = "Battle in progress"
	PhaseRewardTap   = "Claim reward tap"
	PhaseStarBonus   = "Claim star bonus"
	PhaseReturning   = "Returning home"
	PhaseReadingLoot = "Reading battle loot"
	PhaseStorages    = "Checking storages"
	PhaseWalls       = "Upgrading walls"
	PhaseRecovering  = "Recovering"
)

const LogStatusPhase = "[STATUS] %s"

const BaseIDFormat = "%.6f"

const (
	LogTimestampLayout = "2006-01-02 15:04:05.000000"
	LogLineCommand     = "[%s] CMD: %s\n"
	LogLineReturn      = "[%s] RETURN: %s\n"
	LogLineStdout      = "[%s] STDOUT: %s\n"
	LogLineStderr      = "[%s] STDERR: %s\n"
	LogNoResult        = "None"
)

const (
	TagAutoStop       = "AUTO-STOP"
	TagGameClosed     = "GAME_CLOSED"
	TagPercentExcept  = "PERCENTAGE_EXCEPTION"
	TagPercentOCRFail = "PERCENTAGE_OCR_FAIL"
	TagOCRFail        = "OCR_FAIL"
	TagPercentHighEnd = "PERCENTAGE_HIGH_END"
)

const (
	LogStatusSaveFail      = "Error saving attack status: %v"
	LogStatusRemoveFail    = "Error removing %s: %v"
	LogWallCounterReadFail = "Error reading wall counter: %v"
	LogWallCounterSaveFail = "Error updating wall counter: %v"
	LogWallCounterReset    = "Wall upgrade counter reset to 0 on app start"
	LogWallCounterResetErr = "Error resetting wall counter: %v"
	LogWallCounterUpdated  = "Wall upgrade counter updated: %d + %d = %d"
)
