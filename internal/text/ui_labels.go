// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	UIAppID       = "com.dxclash.bot"
	UIWindowTitle = "DXClash"
	UITabMain     = "Main"
	UITabAttack   = "Attack Settings"
)

const (
	UIEmulatorStatus = "Emulator Status:"
	UIEmulatorLabel  = "Emulator:"
	UINotConnected   = "Not Connected"
	UIConnected      = "Connected"
	UIConnecting     = "Connecting to emulator..."
	UIConnectedTo    = "Connected to %s (%s)"
	UIConnectFailed  = "Failed to connect to %s"
	UIStartBot       = "Start Bot"
	UIStopBot        = "Stop Bot"
	UIIdleText       = "Thanks for using DXClash! Hope you enjoy!"
	UIBasesChecked   = "Bases checked: %d"
	UIAttacks        = "%d"
	UIWallUpgrades   = "%d"
	UIConnectingTo   = "Connecting to %s..."
	UIBotRunning     = "Bot running - waiting for status update..."
	UIBotStopped     = "Bot stopped - ready to start"
	UIBotStoppedErr  = "Bot stopped: %s"
)

const (
	UILootHeading    = "Loot Minimum Values Per Attack"
	UIStorageHeading = "Storage Maximum Values"
	UIBattleHeading  = "Battle"
	UIWallHeading    = "Wall Upgrade Settings"

	UIMinGold   = "Min Gold:"
	UIMinElixir = "Min Elixir:"
	UIMinDark   = "Min Dark Elixir:"
	UIMaxGold   = "Max Gold:"
	UIMaxElixir = "Max Elixir:"
	UIMaxDark   = "Max Dark Elixir:"

	UIArmyHeading   = "Army"
	UITroopCount    = "Troop Types:"
	UITapsPerTroop  = "Taps per Troop:"
	UISiege         = "Use Siege Machine"
	UIHeroCount     = "Hero Count:"
	UIWallEnable    = "Enable Wall Upgrades (when storage full)"
	UIWallCost      = "Target Wall Cost:"
	UIAttackLength  = "Attack Length:"
	UIAttackMinutes = "min"
	UIAttackSeconds = "sec"
	UIAttackHint    = "Each attack waits %d:%02d: the battle, then the end screen. %d:%02d at most."

	UIStorageHint = "Check a box to make the bot stop at that value. Unchecked storages are ignored."
)

var UIHeroOptions = []string{"0", "1", "2", "3", "4"}

var UITroopOptions = []string{"1", "2", "3"}

const (
	UIStatusMaxStorage   = "Max storage reached! Bot stopped. Click Start to resume."
	UIAttacksMaxStorage  = "stopped - max storage"
	UIStatusCoCClosed    = "Clash of Clans is not running - bot stopped."
	UIStatusWallProgress = "Upgrading walls... %v"
	UIStatusWallDone     = "Wall upgrades completed! %d this session."
	UIStatusRecovering   = "Temporary issue detected - bot recovering..."
	UIAttacksRecovering  = "%d (recovering)"
)

const (
	LogUISettingsSaveFail = "Error saving settings: %v"
	LogUIEmulatorChanged  = "Emulator type changed to: %s"
	LogUIDeviceSet        = "ADB device set to: %s"
	LogUIBotTerminating   = "Terminating bot..."
	LogUIStatusReadFail   = "[UI] Error reading status file: %v"
)

const (
	AssetIconGold       = "icons/gold.svg"
	AssetIconElixir     = "icons/elixir.svg"
	AssetIconDarkElixir = "icons/dark-elixir.svg"
	AssetIconAttacking  = "icons/attacking.svg"
	AssetIconSkipped    = "icons/skipped.svg"
	AssetIconAttacks    = "icons/attacks.svg"
	AssetIconWalls      = "icons/walls.svg"
)

const (
	UISetupHeading   = "Before your first attack"
	UISetupConnect   = "1. Start your emulator at 1920x1080 with Clash of Clans open, then pick it above."
	UISetupConfigure = "2. In Attack Settings, match Troop Types, Siege and Hero Count to the army you built."
	UISetupStart     = "3. Press Start Bot. It hunts bases above your loot minimums and attacks them."
	UISetupRestore   = "Restore Defaults"
)

const (
	UICurrentBase = "Current base"
	UIThisSession = "This session"
)
