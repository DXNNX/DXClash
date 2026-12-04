// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import (
	"reflect"
	"testing"
)

func TestOnlineDevices(t *testing.T) {
	out := "List of devices attached\r\n" +
		"127.0.0.1:5555\tdevice\r\n" +
		"emulator-5554\toffline\r\n" +
		"127.0.0.1:7555\tunauthorized\r\n" +
		"emulator-5556\tdevice\r\n"
	got := onlineDevices(out)
	want := []string{"127.0.0.1:5555", "emulator-5556"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("onlineDevices = %v, want %v", got, want)
	}
}

func TestOnlineDevicesEmpty(t *testing.T) {
	if got := onlineDevices("List of devices attached\n\n"); len(got) != 0 {
		t.Fatalf("onlineDevices = %v, want none", got)
	}
}

func TestConnectSucceeded(t *testing.T) {
	cases := map[string]bool{
		"connected to 127.0.0.1:5555":         true,
		"already connected to 127.0.0.1:5555": true,
		"Connected to 127.0.0.1:5555":         true,
		"cannot connect to 127.0.0.1:5555":    false,
		"":                                    false,
	}
	for in, want := range cases {
		if got := connectSucceeded(in); got != want {
			t.Errorf("connectSucceeded(%q) = %v, want %v", in, got, want)
		}
	}
}
