// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package wall

import (
	"context"
	"image"
	"log"
	"path/filepath"

	"dxclash/internal/adb"
	"dxclash/internal/game"
	"dxclash/internal/paths"
	"dxclash/internal/runctl"
	"dxclash/internal/text"
	"dxclash/internal/vision"
)

func tap(ctx context.Context, p image.Point) {
	adb.Default.Tap(p.X, p.Y)
	runctl.Sleep(ctx, tapDelay)
}

func swipe(ctx context.Context, s swipeSpec) {
	adb.Default.Swipe(s.X1, s.Y1, s.X2, s.Y2, s.DurationMs)
	runctl.Sleep(ctx, swipePause)
}

func shotPath(name string) string { return filepath.Join(paths.WallScreenshotDir(), name) }

func preprocess(img image.Image, region image.Rectangle) *image.Gray {
	gray := vision.CropGray(img, region)
	return vision.DarkTextOnLight(vision.Threshold(vision.ScaleCubic(gray, listScale), listThreshold))
}

func saveShot(name string, img image.Image, logMsg string) {
	if err := vision.SavePNG(shotPath(name), img); err != nil {
		log.Printf(logMsg, err)
	}
}

func openBuildMenu(ctx context.Context) {
	tap(ctx, buildMenuTap)
	runctl.Sleep(ctx, menuOpenPause)
	img, err := game.Screenshot()
	if err != nil {
		log.Printf(text.LogWallScreenshotErr, err)
		return
	}
	saveShot(text.FileWallArea, preprocess(img, targetRegion), text.LogWallSaveFail)
}

func scrollList(ctx context.Context) {
	swipe(ctx, scrollSwipe)
	runctl.Sleep(ctx, settlePause)
	log.Print(text.LogWallSwipeIssued)
}

func performUpgradeSequence(ctx context.Context, resource string) {
	if resource == text.ResourceElixir {
		tap(ctx, elixirUpgradeTap)
	} else {
		tap(ctx, goldUpgradeTap)
	}
	runctl.Sleep(ctx, stepDelay)
	tap(ctx, confirmTap)
	runctl.Sleep(ctx, stepDelay)
	tap(ctx, centerTap)
	runctl.Sleep(ctx, stepDelay)
}
