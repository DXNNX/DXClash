// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import (
	"strings"
	"sync"

	"dxclash/internal/text"
)

type Client struct {
	mu     sync.Mutex
	device string
	touch  Touch
}

var Default = &Client{}

func (c *Client) Device() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.device
}

func (c *Client) SetDevice(d string) {
	c.mu.Lock()
	c.device = d
	c.mu.Unlock()
}

func (c *Client) IsBlueStacks() bool {
	return strings.HasPrefix(c.Device(), text.ADBPrefixBlueStack)
}

func (c *Client) DeviceArgs() []string {
	if d := c.Device(); d != "" {
		return []string{text.ADBArgDevice, d}
	}
	return nil
}

func (c *Client) withDevice(args ...string) []string {
	return append(c.DeviceArgs(), args...)
}
