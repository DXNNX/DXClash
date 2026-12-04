// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"fmt"
	"image"
	"log"
	"strconv"
	"time"

	"dxclash/internal/adb"
	"dxclash/internal/proc"
	"dxclash/internal/runctl"
	"dxclash/internal/status"
	"dxclash/internal/text"
)

const (
	clickExecOutTimeout = 5 * time.Second
	clickShellTimeout   = 3 * time.Second
)

func click(ctx context.Context, p image.Point) {
	x, y := strconv.Itoa(p.X), strconv.Itoa(p.Y)

	var ok bool
	if adb.Default.IsBlueStacks() {
		ok = tryClick(clickExecOutTimeout, text.ADBCmdExecOut, text.ADBCmdInput, text.ADBCmdTap, x, y) ||
			tryClick(clickShellTimeout, text.ADBCmdShell, text.ADBCmdInput, text.ADBCmdTap, x, y) ||
			tryClick(clickShellTimeout, text.ADBCmdShell, text.ADBCmdInput, text.ADBCmdTouchscreen, text.ADBCmdTap, x, y)
	} else {
		ok = tryClick(0, text.ADBCmdShell, text.ADBCmdInput, text.ADBCmdTap, x, y)
	}
	if ok {
		log.Printf(text.LogClickDone, p.X, p.Y)
	} else {
		log.Printf(text.LogClickFailed, p.X, p.Y)
	}
	runctl.Sleep(ctx, clickPause)
}

func tryClick(timeout time.Duration, args ...string) bool {
	full := append(adb.Default.DeviceArgs(), args...)
	logCmd := append([]string{adb.Exec}, full...)
	status.LogADB(logCmd, "", "", "")
	res := adb.Run(timeout, full...)
	logResult(logCmd, res)
	return res != nil && res.ReturnCode == 0
}

func logResult(cmd []string, res *proc.Result) {
	if res == nil {
		status.LogADB(cmd, text.LogNoResult, "", "")
		return
	}
	status.LogADB(cmd, fmt.Sprint(res.ReturnCode), string(res.Stdout), string(res.Stderr))
}
