// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"dxclash/internal/text"
)

const (
	getEventTimeout = 5 * time.Second
	pinchTimeout    = 15 * time.Second
)

// Linux input event codes, as sendevent takes them.
const (
	evSyn = "0"
	evKey = "1"
	evAbs = "3"

	synReport = "0"
	btnTouch  = "330"

	absMTSlot       = "47"
	absMTTrackingID = "57"
	absMTPositionX  = "53"
	absMTPositionY  = "54"

	touchDown = "1"
	touchUp   = "0"

	fingerOneID = "100"
	fingerTwoID = "101"
	trackingEnd = "4294967295"

	slotOne = "0"
	slotTwo = "1"
)

// Touch describes the emulator's touchscreen: the node to write to and
// how large its coordinate space is.
type Touch struct {
	Node       string
	MaxX, MaxY int
}

// TouchDevice finds the multi-touch node and its coordinate range, asking
// the emulator once and remembering the answer.
func (c *Client) TouchDevice() (Touch, error) {
	c.mu.Lock()
	cached := c.touch
	c.mu.Unlock()
	if cached.Node != "" {
		return cached, nil
	}

	res := c.Shell(getEventTimeout, text.ADBCmdGetEvent, text.ADBFlagGetEventList)
	if res == nil || res.ReturnCode != 0 {
		return Touch{}, errors.New(text.ErrTouchProbeFailed)
	}
	t := touchDeviceIn(string(res.Stdout))
	if t.Node == "" {
		return Touch{}, errors.New(text.ErrNoTouchDevice)
	}

	c.mu.Lock()
	c.touch = t
	c.mu.Unlock()
	return t, nil
}

func touchDeviceIn(out string) Touch {
	var found, current Touch
	for _, line := range strings.Split(strings.ReplaceAll(out, text.ADBCRLF, text.ADBLF), text.ADBLF) {
		if i := strings.Index(line, text.DevInputPrefix); i >= 0 && strings.Contains(line, text.GetEventAddDevice) {
			if found.Node != "" {
				return found
			}
			current = Touch{Node: strings.TrimSpace(line[i:])}
			continue
		}
		if current.Node == "" {
			continue
		}
		switch {
		case strings.Contains(line, text.GetEventPositionX):
			current.MaxX = axisMax(line)
		case strings.Contains(line, text.GetEventPositionY):
			current.MaxY = axisMax(line)
		}
		if current.MaxX > 0 && current.MaxY > 0 {
			found = current
		}
	}
	return found
}

// axisMax reads the "max" field out of a getevent -pl axis line, which
// reads: ABS_MT_POSITION_X : value 0, min 0, max 1080, fuzz 0, ...
func axisMax(line string) int {
	for _, part := range strings.Split(line, text.GetEventFieldSep) {
		fields := strings.Fields(part)
		if len(fields) == 2 && fields[0] == text.GetEventMaxField {
			n, err := strconv.Atoi(fields[1])
			if err == nil {
				return n
			}
		}
	}
	return 0
}

// Pinch drags two fingers along the screen's long axis, from one gap to
// another, both given as a fraction of that axis. Which direction widens
// the view is the caller's business: see the pinch gaps in the bot.
//
// The whole gesture goes in one shell call: split across calls the
// emulator drops the contact and the camera does not move.
func (c *Client) Pinch(fromGap, toGap float64, steps int) error {
	if steps < 1 {
		return nil
	}
	t, err := c.TouchDevice()
	if err != nil {
		return err
	}

	midX, midY := t.MaxX/2, t.MaxY/2
	from, to := int(fromGap*float64(t.MaxY)), int(toGap*float64(t.MaxY))

	var b strings.Builder
	down(&b, t.Node, slotOne, fingerOneID, midX, midY-from, true)
	down(&b, t.Node, slotTwo, fingerTwoID, midX, midY+from, false)
	report(&b, t.Node)

	for i := 1; i <= steps; i++ {
		gap := from + (to-from)*i/steps
		event(&b, t.Node, evAbs, absMTSlot, slotOne)
		event(&b, t.Node, evAbs, absMTPositionY, strconv.Itoa(midY-gap))
		event(&b, t.Node, evAbs, absMTSlot, slotTwo)
		event(&b, t.Node, evAbs, absMTPositionY, strconv.Itoa(midY+gap))
		report(&b, t.Node)
	}

	for _, slot := range []string{slotOne, slotTwo} {
		event(&b, t.Node, evAbs, absMTSlot, slot)
		event(&b, t.Node, evAbs, absMTTrackingID, trackingEnd)
	}
	event(&b, t.Node, evKey, btnTouch, touchUp)
	report(&b, t.Node)

	res := c.Shell(pinchTimeout, b.String())
	if res == nil || res.ReturnCode != 0 {
		return errors.New(text.ErrPinchFailed)
	}
	return nil
}

func down(b *strings.Builder, node, slot, id string, x, y int, press bool) {
	event(b, node, evAbs, absMTSlot, slot)
	event(b, node, evAbs, absMTTrackingID, id)
	if press {
		event(b, node, evKey, btnTouch, touchDown)
	}
	event(b, node, evAbs, absMTPositionX, strconv.Itoa(x))
	event(b, node, evAbs, absMTPositionY, strconv.Itoa(y))
}

func report(b *strings.Builder, node string) { event(b, node, evSyn, synReport, "0") }

func event(b *strings.Builder, node, kind, code, value string) {
	fmt.Fprintf(b, text.ShellSendEvent, node, kind, code, value)
}
