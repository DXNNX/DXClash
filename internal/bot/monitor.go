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

// endBattle gives up on an attack that is not progressing. It never does so
// over a reward pick: the banner stalls the damage reading by itself, and
// the game picks a reward on its own once the timer on it runs out.
func (m *monitor) endBattle(ctx context.Context) {
	if pick, err := game.PickRewardVisible(); err != nil {
		log.Printf(text.LogMonitorPickLookFail, err)
	} else if pick {
		log.Printf(text.LogMonitorPickNoEnd, battleSettlePause)
		runctl.Sleep(ctx, battleSettlePause)
		return
	}
	log.Print(text.LogMonitorSkipCallback)
	adb.Default.Tap(endBattleTap.X, endBattleTap.Y)
	runctl.Sleep(ctx, endBattlePause)
	adb.Default.Tap(confirmEndTap.X, confirmEndTap.Y)
	m.shouldSkip.Store(true)
}
