// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const CoCPackage = "com.supercell.clashofclans"

const (
	ActionTap   = "tap"
	ActionSwipe = "swipe"
)

const (
	LogBotStart              = "main() called with: %+v"
	LogBotDevice             = "[DEBUG] Using ADB device: %s (BlueStacks=%v)"
	LogBotLoopStart          = "=== Starting new bot loop ==="
	LogSyncSeen              = "Reading the screen before anything else (%d/%d): %s"
	LogSyncLookFail          = "Could not read the screen to join the cycle: %v"
	LogSyncGiveUp            = "Still could not name the screen after %d looks - running the village steps"
	LogBotJoinBattle         = "A battle is already running - waiting it out instead of starting one"
	LogBotJoinScouting       = "Already on a scouting screen - searching from here"
	LogBotClearPanel         = "Tapping the middle of the village to close anything left open"
	LogBotFirstCheck         = "=== Checking storages before the first attack (wall upgrades are on) ==="
	LogBotFirstCheckNo       = "Wall upgrades are off: skipping the storage check before the first attack"
	LogBotFirstCheckEr       = "Storage check before the first attack failed: %v"
	LogBotLoopError          = "Exception in main loop: %v"
	LogBotRecovering         = "Attempting to recover and continue bot (attack #%d)..."
	LogBotPanic              = "panic: %v\n%s"
	LogBotHeroEvent          = "Calling HeroCountEvent..."
	LogBotAttackWait         = "Attack in progress - waiting for completion..."
	LogBotAttackTime         = "[MAIN] Attack time: %.0fs, monitoring=%v, should_skip=%v"
	LogBotSkipTrigger        = "[MAIN] Percentage monitor triggered skip - ending attack early"
	LogBotAttackSaved        = "Attack #%d %s - status saved for UI"
	LogBotPickSeen           = "Reward pick found after %.0fs: waiting %.0fs, then looking for Return Home again"
	LogBotClaimSeen          = "Reward hand-off screen found after %.0fs: tapping Continue to get back to the battle end"
	LogBotClaimContinue      = "Continue on the reward screen - tap %d/%d"
	LogBotClaimLookFail      = "Could not look for the Continue button on the reward screen: %v"
	LogBotClaimStuck         = "Continue tapped %d times and the reward screen is still up"
	LogBotSettleLookFail     = "[BOT] Could not check the end screen: %v"
	LogBotSettleWait         = "[BOT] Reward pick or Return Home is up; waiting %.0fs for it to settle"
	LogBotReturnHomeSeen     = "Return Home found after %.0fs: the attack is over"
	LogBotReturnHomeLookFail = "Could not look for Return Home: %v"
	LogBotReturnHome         = "Executing final taps to return to base..."
	LogBotRecover            = "Recovering: the bot is on %s, not out scouting - heading back to the village"
	LogBotRecoverLookFail    = "Could not see which screen to recover from: %v"
	LogBotTapped             = "Tapped at (%d, %d)"
	LogBotLoopDone           = "Full event series completed in %.2f seconds. Restarting..."
	LogBotHeadlessFail       = "bot: %v"
)

const (
	LogStarBonusSettle      = "Waiting %.0fs for the village to settle before checking the Star Bonus"
	LogStarBonusLookFail    = "Could not look for the Star Bonus screen: %v"
	LogStarBonusNone        = "No Star Bonus to claim - going on with the attack cycle"
	LogStarBonusFound       = "Star Bonus screen found - claiming before the next attack"
	LogStarBonusClaimed     = "Claim tapped - waiting %.0fs for the reward reveal"
	LogStarBonusReveal      = "Reward tap %d/%d at (%d, %d)"
	LogStarBonusContinue    = "Continue button found on check %d/%d - tapping it"
	LogStarBonusContWait    = "Continue button not up yet - check %d/%d, looking again in %.0fs"
	LogStarBonusContGone    = "Continue button gone - the reward screen is dismissed"
	LogStarBonusContStuck   = "Continue tapped but still on screen after %d checks"
	LogStarBonusContMissing = "Continue button never showed up in %d checks - going on with the attack cycle"
	LogStarBonusContFail    = "Could not look for the Continue button: %v"
	LogStarBonusDone        = "Star Bonus claimed in %.2f seconds"
)

const (
	LogZoomOut     = "Zooming the village out with a pinch"
	LogZoomOutDone = "Zoom out done: the camera is on the whole village"
	LogZoomOutFail = "Could not zoom out: %v"
)

const (
	AttackCompleted = "completed"
	AttackSkipped   = "percentage_skip"
)

const (
	MsgCoCNotRunning   = "[AUTO-STOP] Clash of Clans is not running in the emulator. Stopping bot."
	MsgCoCClosedMidAtk = "[AUTO-STOP] Clash of Clans closed during attack. Stopping bot."
)

const (
	LogLootReadError  = "[ThresholdCheck] read_loot() raised: %v"
	LogLootScanned    = "Scanned Loot: Gold=%d, Elixir=%d, Dark Elixir=%d"
	LogLootNoneFound  = "No loot detected after retries - proceeding to skip this base"
	LogLootLoading    = "Detected possible loading screen - retry %d/%d after %.1fs"
	LogLootMeets      = "Loot meets thresholds! Attacking."
	LogLootBelow      = "Loot does NOT meet thresholds. Skipping base..."
	LogLootSkipTapped = "Clicked skip at %v, waiting %.0f seconds before re-scanning..."

	LogFindBaseStraySeen   = "A base read empty and the screen looks like %s - looking again in %.0fs"
	LogFindBaseStray       = "The search is on %s, not on a scouting screen - stopping the search"
	LogFindBaseEmptyGiveUp = "%d bases in a row read empty - stopping the search and starting the loop over"
	LogFindBaseLookFail    = "Could not check which screen the search is on: %v"
)

const (
	LogHeroScriptError = "Error running hero count script: %v"
	LogHeroScriptStart = "Running attack script for %d heroes (%d actions)"
	LogHeroProgress    = "Progress: %d/%d actions completed"
	LogHeroScriptDone  = "%d hero attack sequence completed - %d actions executed"

	LogClickDone   = "[CLICK] Clicked at (%d, %d)"
	LogClickFailed = "[CLICK] WARNING: All click methods failed for (%d, %d)"
)

const (
	LogMonitorSkipCallback  = "[MONITOR] Skip callback triggered - executing skip sequence..."
	LogMonitorCompleteEarly = "[MONITOR] Attack completion detected - ending monitoring early"
	LogMonitorResult        = "[MONITOR] Monitoring completed: %+v"
)

const (
	LogStorageCurrent   = "Current storages: Gold=%d, Elixir=%d, Dark Elixir=%d"
	LogStorageMax       = "Max thresholds: Gold=%d, Elixir=%d, Dark Elixir=%d"
	LogStorageBelowMax  = "Storage thresholds not met, continuing bot loop."
	LogStorageAtMax     = "Storage threshold(s) met. Checking for wall upgrades..."
	LogWallDisabled     = "Wall upgrades disabled in settings."
	LogWallEnabled      = "Wall upgrades enabled! Target cost: %s"
	LogWallExhausted    = "Wall not found after all retries - assuming no more wall upgrades. Stopping bot."
	LogWallDone         = "Wall upgrades completed! Total upgrades: %d"
	LogWallContinue     = "Continuing bot after wall upgrades..."
	LogWallNonePerormed = "No wall upgrades performed or none found."
	LogBotStopping      = "Stopping bot - storage thresholds met and no wall upgrades performed."
)

const (
	FlagBot          = "--bot"
	ErrNotEnoughArgs = "Not enough arguments for bot mode: --bot hero minGold minElixir minDark maxGold maxElixir maxDark [troops] [siege 0|1] [taps]"
	ErrArgNotNumber  = "argument %d (%q) is not a number\n"
)

const (
	KindTroop = "troop"
	KindSiege = "siege"
	KindHero  = "hero"
	KindSpell = "spell"
)

const (
	ErrNoAttack         = "no attack named %q: %w"
	ErrAttackNoBar      = "attack %q declares no deployment bar"
	LogAttackLoaded     = "Attack %q: %d units (%d heroes available, %d requested)"
	LogAttackBadSlot    = "Attack unit %q asks for slot %d, but the bar has %d slots - skipped"
	LogAttackFewHeroes  = "Attack asks for %d heroes but the army declares %d"
	LogAttackCompiled   = "Attack compiled to %d actions"
	LogAttackNoSiege    = "No siege machine in the army: %q is skipped"
	LogAttackTroopShare = "Troop card %d (slot %d) gets %d of the recorded drops"
)

const NameTroopCard = "troop"

const LogAttackAbility = "Firing the ability of %q (slot %d)"

const FollowLastHero = "lastHero"

const (
	LogAttackFollowing      = "Dropping %q where the last hero landed, at (%d, %d)"
	LogAttackNoHeroToFollow = "No hero was deployed, so %q falls back to its recorded point (%d, %d)"
)

const (
	LogBotGained     = "Loot collected this attack: %d gold, %d elixir, %d dark elixir"
	LogBotGainedNone = "No loot read from the end screen"
	LogBotGainedFail = "Could not read the end screen loot: %v"
)
