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
	UIIdleText       = "Ready. Open Clash of Clans on your village, then press Start Bot."
	UIBasesChecked   = "Bases checked: %d"
	UIAttacks        = "%d"
	UIWallUpgrades   = "%d"
	UIConnectingTo   = "Connecting to %s..."
	UIBotRunning     = "Bot running. Looking for a base to attack..."
	UIBotStopped     = "Bot stopped. Press Start Bot to run again."
	UIBotStoppedErr  = "Bot stopped: %s\nFix that, then press Start Bot."
)

const (
	UILootHeading    = "Loot Minimums"
	UIStorageHeading = "Storage Limits"
	UIBattleHeading  = "Battle"
	UIWallHeading    = "Wall Upgrades"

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

	UIStorageHint = "Check a storage to stop the bot once it reaches that amount. Unchecked storages never stop it."
)

var UIHeroOptions = []string{"0", "1", "2", "3", "4"}

var UITroopOptions = []string{"1", "2", "3"}

const (
	UIStatusMaxStorage   = "Storage limit reached. The bot stopped - spend the loot, then press Start Bot."
	UIAttacksMaxStorage  = "stopped - storage full"
	UIStatusCoCClosed    = "Clash of Clans closed. The bot stopped - reopen the game, then press Start Bot."
	UIStatusWallProgress = "Upgrading walls... %v"
	UIStatusWallDone     = "Walls upgraded: %d this session."
	UIStatusRecovering   = "The last loop failed. The bot is starting the next one..."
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
	UISetupStart     = "3. Press Start Bot. It searches for bases above your loot minimums and attacks them."
	UISetupRestore   = "Restore Defaults"
)

const (
	UICurrentBase = "Current base"
	UIThisSession = "This session"
)
