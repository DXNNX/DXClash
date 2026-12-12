// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	DlgTitleConnectFailed = "Connection Failed"
	DlgTitleBotRunning    = "Bot Already Running"
	DlgTitleCooldown      = "Reconnect Cooldown"
	DlgTitleRestore       = "Restore Defaults"
	DlgTitleBotStopped    = "Bot Stopped"
	DlgTitleBotLog        = "Bot Log"
	DlgClose              = "Close"
)

const (
	DlgBotRunning = "The bot is already running."
	DlgCooldown   = "Wait %d seconds before reconnecting to the emulator."
	DlgRestore    = "Put every setting on this tab back to what a fresh install ships with?\n\n" +
		"Your loot minimums, army, battle length and wall settings are replaced."
	DlgRestoreConfirm = "Restore Defaults"
	DlgRestoreKeep    = "Keep My Settings"
	DlgBotStopped     = "The bot stopped. This session's counters are cleared; your settings are kept."
)

const DlgConnectFailed = "Could not connect to %s. Check that:\n\n" +
	"1. %s is running, with Clash of Clans open\n" +
	"2. ADB debugging is enabled in the emulator's settings\n" +
	"3. The emulator is set to 1920x1080\n\n" +
	"The Info tab links to the troubleshooting steps."

const DlgConnectFailedBlueStacks = "Could not connect to BlueStacks. Try this, in order:\n\n" +
	"1. Let BlueStacks finish starting - the launcher alone is not enough\n" +
	"2. In BlueStacks, turn on Settings > Advanced > Enable ADB debugging\n" +
	"3. Restart BlueStacks after turning it on\n" +
	"4. Some versions also need 'adb connect 127.0.0.1:5555' run by hand once\n\n" +
	"The Info tab links to the troubleshooting steps."

const DlgCannotStart = "The bot cannot start: no connection to %s.\n\nCheck that:\n\n" +
	"1. %s is running, with Clash of Clans open\n" +
	"2. ADB debugging is enabled in the emulator's settings\n\n" +
	"Then pick your emulator again above to reconnect."

const LogADBMissingDLL = "[ADB] WARNING: adb.exe resolved to '%s' but adbwinapi.dll not found beside it. ADB calls may fail."

const (
	LogADBNotFound       = "[ADB] Executable not found: %s. ADB functionality disabled."
	LogADBRunError       = "[ADB] Unexpected error running command: %v"
	LogADBScanOutput     = "[ADB] Device scan output: %q"
	LogADBOnlineDevice   = "[ADB] Found online device: %s"
	LogADBPickLocalhost  = "[ADB] Selected localhost device: %s"
	LogADBPickEmulator   = "[ADB] Selected emulator device: %s"
	LogADBPickFirst      = "[ADB] Selected first available device: %s"
	LogADBAlreadyThere   = "[ADB] %s already connected at %s"
	LogADBTryConnect     = "[ADB] Trying to connect to %s at %s"
	LogADBNoResult       = "[ADB] No result from ADB connect command for %s"
	LogADBConnectResult  = "[ADB] Connect result: returncode=%d, stdout='%s', stderr='%s'"
	LogADBConnectFailed  = "[ADB] Connection failed for %s"
	LogADBNoDevicesAfter = "[ADB] Connection command succeeded but no devices found"
	LogADBConnectedOK    = "[ADB] Successfully connected to %s at %s"
	LogADBOtherDevice    = "[ADB] Connected but using different device: %s"
	LogADBNoPortWorked   = "[ADB] Could not connect to %s on any port"

	LogScreenTryMethod  = "[SCREEN] Trying capture method %d: %s"
	LogScreenMethodFail = "[SCREEN] Method %d failed: %v"
	LogScreenBadData    = "[SCREEN] Method %d returned undecodable data: %v"
	LogScreenCaptured   = "[SCREEN] Successfully captured using method %d"
	LogScreenGiveUp     = "[SCREEN] %s"
)

const (
	DlgTitleMaxNotSet = "Storage Maximum Not Set"
	DlgMaxNotSet      = "%s checked but left at 0.\n\n" +
		"A limit of 0 never stops the bot, so the checkbox does nothing.\n\n" +
		"Enter your storage capacity, or uncheck it to ignore that storage."
	MaxNotSetSeparator = ", "
)

const (
	LabelMaxGold   = "Max Gold"
	LabelMaxElixir = "Max Elixir"
	LabelMaxDark   = "Max Dark Elixir"
)
