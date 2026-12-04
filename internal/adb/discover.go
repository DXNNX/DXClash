// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import (
	"log"
	"strings"
	"time"

	"dxclash/internal/text"
)

const connectSettle = 500 * time.Millisecond

var emulatorPorts = map[string][]string{
	text.EmulatorMuMu: {text.PortMuMu},
	text.EmulatorBlueStacks: {
		text.PortBlueStacks1, text.PortBlueStacks2,
		text.PortBlueStacks3, text.PortBlueStacks4,
	},
}

func (c *Client) devicesOutput() string {
	res := Run(0, text.ADBCmdDevices)
	if res == nil {
		return ""
	}
	return string(res.Stdout)
}

func onlineDevices(out string) []string {
	normalised := strings.ReplaceAll(out, text.ADBCRLF, text.ADBLF)
	lines := strings.Split(strings.TrimSpace(normalised), text.ADBLF)
	var devices []string
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == text.ADBStateDevice {
			devices = append(devices, fields[0])
		}
	}
	return devices
}

func (c *Client) FindEmulatorDevice() string {
	out := c.devicesOutput()
	if out == "" {
		return ""
	}
	log.Printf(text.LogADBScanOutput, strings.Split(strings.TrimSpace(out), text.ADBLF))
	devices := onlineDevices(out)
	for _, d := range devices {
		log.Printf(text.LogADBOnlineDevice, d)
	}
	for _, pick := range []struct {
		prefix string
		logMsg string
	}{
		{text.ADBPrefixLocalhost, text.LogADBPickLocalhost},
		{text.ADBPrefixEmulator, text.LogADBPickEmulator},
	} {
		for _, d := range devices {
			if strings.HasPrefix(d, pick.prefix) {
				log.Printf(pick.logMsg, d)
				return d
			}
		}
	}
	if len(devices) > 0 {
		log.Printf(text.LogADBPickFirst, devices[0])
		return devices[0]
	}
	return ""
}

func (c *Client) EnsureDevice(refresh bool) string {
	if d := c.Device(); d != "" && !refresh {
		return d
	}
	d := c.FindEmulatorDevice()
	c.SetDevice(d)
	return d
}

func (c *Client) ConnectToEmulator(emulatorType string) bool {
	if emulatorType == text.EmulatorAuto {
		d := c.FindEmulatorDevice()
		c.SetDevice(d)
		return d != ""
	}
	ports, ok := emulatorPorts[emulatorType]
	if !ok {
		return false
	}
	if existing := c.FindEmulatorDevice(); existing != "" {
		for _, p := range ports {
			if existing == p {
				c.SetDevice(existing)
				log.Printf(text.LogADBAlreadyThere, emulatorType, existing)
				return true
			}
		}
	}
	for _, target := range ports {
		if c.connectPort(emulatorType, target) {
			return true
		}
	}
	log.Printf(text.LogADBNoPortWorked, emulatorType)
	return false
}

func (c *Client) connectPort(emulatorType, target string) bool {
	log.Printf(text.LogADBTryConnect, emulatorType, target)
	res := Run(0, text.ADBCmdConnect, target)
	if res == nil {
		log.Printf(text.LogADBNoResult, target)
		return false
	}
	stdout := strings.TrimSpace(string(res.Stdout))
	log.Printf(text.LogADBConnectResult, res.ReturnCode, stdout, strings.TrimSpace(string(res.Stderr)))
	if res.ReturnCode != 0 && !connectSucceeded(stdout) {
		log.Printf(text.LogADBConnectFailed, target)
		return false
	}
	time.Sleep(connectSettle)
	connected := c.FindEmulatorDevice()
	if connected == "" {
		log.Printf(text.LogADBNoDevicesAfter)
		return false
	}
	if connected == target || strings.Contains(c.devicesOutput(), target) {
		c.SetDevice(target)
		log.Printf(text.LogADBConnectedOK, emulatorType, target)
	} else {
		log.Printf(text.LogADBOtherDevice, connected)
		c.SetDevice(connected)
	}
	return true
}

func connectSucceeded(stdout string) bool {
	low := strings.ToLower(stdout)
	return strings.Contains(low, text.ADBReplyConnected) ||
		strings.Contains(low, text.ADBReplyAlreadyConnected)
}

func (c *Client) IsConnected() bool {
	return len(onlineDevices(c.devicesOutput())) > 0
}
