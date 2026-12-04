// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import (
	"strconv"
	"time"

	"dxclash/internal/proc"
	"dxclash/internal/text"
)

func (c *Client) Shell(timeout time.Duration, cmd ...string) *proc.Result {
	c.EnsureDevice(false)
	return Run(timeout, c.withDevice(append([]string{text.ADBCmdShell}, cmd...)...)...)
}

func (c *Client) Tap(x, y int) *proc.Result {
	return c.Shell(0, text.ADBCmdInput, text.ADBCmdTap, itoa(x), itoa(y))
}

func (c *Client) Swipe(x1, y1, x2, y2, durationMs int) *proc.Result {
	return c.Shell(0, text.ADBCmdInput, text.ADBCmdSwipe,
		itoa(x1), itoa(y1), itoa(x2), itoa(y2), itoa(durationMs))
}

func (c *Client) StartServer() *proc.Result { return Run(0, text.ADBCmdStartServer) }

func (c *Client) KillServer() *proc.Result { return Run(0, text.ADBCmdKillServer) }

func (c *Client) RestartServer(delay time.Duration) *proc.Result {
	c.KillServer()
	if delay > 0 {
		time.Sleep(delay)
	}
	return c.StartServer()
}

func itoa(n int) string { return strconv.Itoa(n) }
