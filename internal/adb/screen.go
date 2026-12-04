// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"log"
	"strings"
	"time"

	"dxclash/internal/text"
)

const (
	captureTimeout = 10 * time.Second
	cleanupTimeout = 5 * time.Second
)

type captureMethod struct {
	name string
	run  func() ([]byte, error)
}

func (c *Client) Screenshot() (image.Image, error) {
	for i, m := range c.captureMethods() {
		log.Printf(text.LogScreenTryMethod, i+1, m.name)
		data, err := m.run()
		if err != nil {
			log.Printf(text.LogScreenMethodFail, i+1, err)
			continue
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			log.Printf(text.LogScreenBadData, i+1, err)
			continue
		}
		log.Printf(text.LogScreenCaptured, i+1)
		return img, nil
	}
	return nil, c.captureError()
}

func (c *Client) captureMethods() []captureMethod {
	execOut := captureMethod{text.ADBCaptureExecOut, func() ([]byte, error) {
		return c.capture(text.ADBCmdExecOut, text.ADBCmdScreencap, text.ADBFlagPNG)
	}}
	shellCap := captureMethod{text.ADBCaptureShell, func() ([]byte, error) {
		return c.capture(text.ADBCmdShell, text.ADBCmdScreencap, text.ADBFlagPNG)
	}}
	sdcard := captureMethod{text.ADBCaptureSDCard, c.captureViaSDCard}
	if c.IsBlueStacks() {
		return []captureMethod{execOut, sdcard, shellCap}
	}
	return []captureMethod{execOut, shellCap, sdcard}
}

func (c *Client) captureViaSDCard() ([]byte, error) {
	res := Run(captureTimeout, c.withDevice(text.ADBCmdShell, text.ADBCmdScreencap, text.ADBScreenshotPath)...)
	if res == nil || res.ReturnCode != 0 {
		return nil, errors.New(text.ErrScreencapToSDCard)
	}
	data, err := c.capture(text.ADBCmdPull, text.ADBScreenshotPath, text.ADBStdout)
	if err == nil {
		Run(cleanupTimeout, c.withDevice(text.ADBCmdShell, text.ADBCmdRemove, text.ADBScreenshotPath)...)
	}
	return data, err
}

func (c *Client) capture(args ...string) ([]byte, error) {
	res := Run(captureTimeout, c.withDevice(args...)...)
	if res == nil {
		return nil, errors.New(text.ErrADBUnavailable)
	}
	if res.ReturnCode != 0 || len(res.Stdout) == 0 {
		return nil, fmt.Errorf(text.ErrCaptureDetail,
			res.ReturnCode, len(res.Stdout), strings.TrimSpace(string(res.Stderr)))
	}
	return res.Stdout, nil
}

func (c *Client) captureError() error {
	msg := fmt.Sprintf(text.ErrCaptureFailed, len(c.captureMethods()))
	if d := c.Device(); d != "" {
		msg += text.ErrCaptureDeviceIs + d
	} else {
		msg += text.ErrCaptureNoDevice
	}
	log.Printf(text.LogScreenGiveUp, msg)
	return errors.New(msg)
}
