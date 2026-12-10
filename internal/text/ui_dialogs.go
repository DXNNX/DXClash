// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const (
	DlgTitleConnectFailed = "Connection Failed"
	DlgTitleBotRunning    = "Bot Already Running"
	DlgTitleCooldown      = "Reconnect Cooldown"
	DlgTitleRestore       = "Restore Defaults"
	DlgTitleBotStopped    = "Bot Stopped"
)

const (
	DlgBotRunning = "The bot is already running."
	DlgCooldown   = "Please wait a few seconds before trying to reconnect to the emulator again."
	DlgRestore    = "Put every setting on this tab back to what a fresh install ships with?\n\n" +
		"Your loot minimums, army and wall settings are replaced."
	DlgBotStopped = "The bot has been completely stopped and reset. Ready to start again."
)

const DlgConnectFailed = "Could not connect to %s. Please make sure:\n" +
	"1. %s is running\n" +
	"2. ADB debugging is enabled in the emulator\n" +
	"3. Try the ADB troubleshooting steps (click the 'i' button)"

const DlgConnectFailedBlueStacks = "Could not connect to BlueStacks. Please try:\n\n" +
	"1. Make sure BlueStacks is fully started (not just launcher)\n" +
	"2. In BlueStacks, go to Settings > Advanced > Enable ADB debugging\n" +
	"3. Restart BlueStacks after enabling ADB\n" +
	"4. Try the ADB troubleshooting steps (click the 'i' button)\n" +
	"5. Some BlueStacks versions need 'adb connect 127.0.0.1:5555' run manually"

const DlgCannotStart = "Cannot start bot - no connection to %s.\n\nPlease ensure:\n" +
	"1. %s is running\n" +
	"2. Try clicking the emulator option again to reconnect\n" +
	"3. Check ADB troubleshooting (click 'i' button)"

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
		"A storage set to 0 is ignored, so that limit does nothing. If every " +
		"storage is left at 0, the bot never stops and wall upgrades never run.\n\n" +
		"Enter your storage capacity, or uncheck it to ignore that storage."
	MaxNotSetSeparator = ", "
)

const (
	LabelMaxGold   = "Max Gold"
	LabelMaxElixir = "Max Elixir"
	LabelMaxDark   = "Max Dark Elixir"
)
