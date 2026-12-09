// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"

	"dxclash/internal/adb"
	"dxclash/internal/runctl"
	"dxclash/internal/text"
)

// zoomOutNow puts the camera on the whole village before an attack starts.
//
// The emulator turns Ctrl+scroll into a pinch of its own and never passes
// a wheel event to Android, so the bot pinches directly. A pinch is
// relative, so the gap closes far enough to reach the game's widest view
// in one go from any starting zoom: that clamp is what makes the camera
// end up the same before every attack.
func zoomOutNow() error {
	log.Print(text.LogZoomOut)
	for i := 0; i < pinchRepeats; i++ {
		if err := adb.Default.Pinch(pinchFrom, pinchTo, pinchSteps); err != nil {
			return err
		}
	}
	log.Print(text.LogZoomOutDone)
	return nil
}

func zoomOut(ctx context.Context) {
	if err := zoomOutNow(); err != nil {
		log.Printf(text.LogZoomOutFail, err)
		return
	}
	runctl.Sleep(ctx, afterZoomPause)
}
