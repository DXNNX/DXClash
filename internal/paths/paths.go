// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package paths

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"dxclash/internal/text"
)

const (
	FileMode fs.FileMode = 0o644
	DirMode  fs.FileMode = 0o755
)

func ExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		wd, _ := os.Getwd()
		return wd
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

func DataDir() string {
	var dir string
	if runtime.GOOS == text.GOOSWindows {
		appData := os.Getenv(text.EnvAppData)
		if appData == "" {
			appData = homeDir()
		}
		dir = filepath.Join(appData, text.DirApp)
	} else {
		dir = filepath.Join(homeDir(), text.DirAppUnix)
	}
	_ = os.MkdirAll(dir, DirMode)
	return dir
}

func homeDir() string {
	home, _ := os.UserHomeDir()
	return home
}

func SettingsFile() string { return filepath.Join(DataDir(), text.FileSettings) }
func StatusFile() string   { return filepath.Join(DataDir(), text.FileStatus) }

func WallCounterFile() string {
	return filepath.Join(homeDir(), text.DirAppData, text.DirRoaming, text.DirApp, text.FileWallCounter)
}

func ADBLogFile() string { return filepath.Join(homeDir(), text.FileADBLog) }

func BotLogFile() string { return filepath.Join(DataDir(), text.FileBotLog) }

func WallScreenshotDir() string {
	dir := filepath.Join(DataDir(), text.DirWallScreenshots)
	_ = os.MkdirAll(dir, DirMode)
	return dir
}
