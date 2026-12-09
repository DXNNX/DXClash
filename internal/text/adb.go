// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package text

const ADBDefaultExe = "adb"

const (
	ADBArgDevice        = "-s"
	ADBCmdDevices       = "devices"
	ADBCmdConnect       = "connect"
	ADBCmdShell         = "shell"
	ADBCmdExecOut       = "exec-out"
	ADBCmdPull          = "pull"
	ADBCmdStartServer   = "start-server"
	ADBCmdKillServer    = "kill-server"
	ADBCmdInput         = "input"
	ADBCmdTap           = "tap"
	ADBCmdSwipe         = "swipe"
	ADBCmdTouchscreen   = "touchscreen"
	ADBCmdScreencap     = "screencap"
	ADBCmdRemove        = "rm"
	ADBCmdPidof         = "pidof"
	ADBCmdGetEvent      = "getevent"
	ADBFlagGetEventList = "-pl"
	ADBFlagPNG          = "-p"
	ADBStdout           = "-"
)

const ADBScreenshotPath = "/sdcard/screen.png"

const (
	DevInputPrefix    = "/dev/input/"
	GetEventAddDevice = "add device"
	GetEventPositionX = "ABS_MT_POSITION_X"
	GetEventPositionY = "ABS_MT_POSITION_Y"
	GetEventFieldSep  = ","
	GetEventMaxField  = "max"

	ShellSendEvent = "sendevent %s %s %s %s;"
)

const (
	ErrTouchProbeFailed = "could not list the emulator input devices"
	ErrNoTouchDevice    = "no touchscreen was found in the emulator"
	ErrPinchFailed      = "the emulator refused the pinch gesture"
)

const (
	ADBStateDevice     = "device"
	ADBPrefixLocalhost = "127.0.0.1:"
	ADBPrefixEmulator  = "emulator-"
	ADBPrefixBlueStack = "127.0.0.1:555"
	ADBCRLF            = "\r\n"
	ADBLF              = "\n"
)

const (
	EmulatorMuMu       = "mumu"
	EmulatorBlueStacks = "bluestacks"
	EmulatorAuto       = "auto"
)

const (
	EmulatorNameMuMu       = "MuMu Player"
	EmulatorNameBlueStacks = "BlueStacks"
)

const (
	ADBReplyConnected        = "connected to"
	ADBReplyAlreadyConnected = "already connected"
)

const (
	ADBCaptureExecOut = "exec-out screencap -p"
	ADBCaptureShell   = "shell screencap -p"
	ADBCaptureSDCard  = "sdcard + pull"
)

const (
	ErrADBUnavailable     = "adb not available"
	ErrScreencapToSDCard  = "screencap to sdcard failed"
	ErrCaptureDetail      = "returncode=%d, stdout_size=%d, stderr=%s"
	ErrCaptureFailed      = "Failed to capture screen via adb after trying %d methods."
	ErrCaptureDeviceIs    = " Device: "
	ErrCaptureNoDevice    = " No device specified"
	ErrNoDeviceAvailable  = "no ADB device available"
	ErrExecutableNotFound = "executable file not found"
)

const (
	PortMuMu        = "127.0.0.1:7555"
	PortBlueStacks1 = "127.0.0.1:5555"
	PortBlueStacks2 = "127.0.0.1:5556"
	PortBlueStacks3 = "127.0.0.1:5557"
	PortBlueStacks4 = "127.0.0.1:5558"
)
