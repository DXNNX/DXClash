// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package bot

import (
	"context"
	"log"
	"sync/atomic"

	"dxclash/internal/adb"
	"dxclash/internal/game"
	"dxclash/internal/runctl"
	"dxclash/internal/text"
)

type monitor struct {
	cancel     context.CancelFunc
	monitoring atomic.Bool
	shouldSkip atomic.Bool
}

func (m *monitor) stop() { m.cancel() }

func startMonitor(parent context.Context, duration float64) *monitor {
	ctx, cancel := context.WithCancel(parent)
	m := &monitor{cancel: cancel}
	m.monitoring.Store(true)
	go func() {
		defer m.monitoring.Store(false)
		defer runctl.Recover()
		res := game.MonitorPercentage(ctx, monitorInterval, duration,
			func() { m.endBattle(ctx) },
			func() {
				log.Print(text.LogMonitorCompleteEarly)
				m.shouldSkip.Store(true)
			})
		log.Printf(text.LogMonitorResult, res)
	}()
	return m
}

func (m *monitor) endBattle(ctx context.Context) {
	log.Print(text.LogMonitorSkipCallback)
	endBattle(ctx)
	m.shouldSkip.Store(true)
}

// endBattle taps End Battle and confirms it. The bot uses it both when the
// loot is already in and when an event's reward pick cuts the attack short.
func endBattle(ctx context.Context) {
	adb.Default.Tap(endBattleTap.X, endBattleTap.Y)
	runctl.Sleep(ctx, endBattlePause)
	adb.Default.Tap(confirmEndTap.X, confirmEndTap.Y)
}
