// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import "testing"

const getEventSample = `add device 1: /dev/input/event5
  name:     "Xiaomi Joystick"
    KEY (0001): BTN_MISC
    REL (0002): REL_X                 REL_Y
add device 2: /dev/input/event4
  name:     "Xiaomi Input"
    REL (0002): REL_X                 REL_Y                 REL_HWHEEL            REL_WHEEL
    ABS (0003): ABS_MT_POSITION_X    : value 0, min 0, max 1080, fuzz 0, flat 0, resolution 0
                ABS_MT_POSITION_Y    : value 0, min 0, max 1920, fuzz 0, flat 0, resolution 0
add device 3: /dev/input/event3
  name:     "Xiaomi mouse integration"
`

func TestTouchDeviceIsTheNodeWithTouchPositions(t *testing.T) {
	got := touchDeviceIn(getEventSample)
	if got.Node != "/dev/input/event4" || got.MaxX != 1080 || got.MaxY != 1920 {
		t.Errorf("touchDeviceIn = %+v, want event4 1080x1920", got)
	}
}

func TestTouchDeviceIsEmptyWithoutATouchscreen(t *testing.T) {
	out := `add device 1: /dev/input/event5
    REL (0002): REL_X                 REL_Y
`
	if got := touchDeviceIn(out); got.Node != "" {
		t.Errorf("touchDeviceIn = %+v, want empty", got)
	}
}

func TestAxisMaxReadsTheMaxField(t *testing.T) {
	line := "ABS_MT_POSITION_Y    : value 0, min 0, max 1920, fuzz 0, flat 0, resolution 0"
	if got := axisMax(line); got != 1920 {
		t.Errorf("axisMax = %d, want 1920", got)
	}
	if got := axisMax("ABS_MT_POSITION_Y"); got != 0 {
		t.Errorf("axisMax = %d, want 0 when there is no max", got)
	}
}
