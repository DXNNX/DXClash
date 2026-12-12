// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strconv"

	"dxclash/internal/bot"
	"dxclash/internal/paths"
	"dxclash/internal/text"
	"dxclash/internal/ui"
)

const (
	botArgCount   = 7
	defaultTroops = 1
)

const (
	exitOK    = 0
	exitError = 1
)

// everyWriter writes a log line to each destination and never reports a
// failure. A windowed build has no usable console, so writing to stdout
// fails there - and io.MultiWriter stops at the first failure, which would
// cost the log file every line the app writes.
type everyWriter []io.Writer

func (w everyWriter) Write(p []byte) (int, error) {
	for _, dst := range w {
		if dst != nil {
			_, _ = dst.Write(p)
		}
	}
	return len(p), nil
}

func setupLog() {
	f, err := os.OpenFile(paths.BotLogFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, paths.FileMode)
	if err != nil {
		return
	}
	// The file comes first: it is the log the Main tab shows.
	log.SetOutput(everyWriter{f, os.Stdout})
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
}

func main() {
	setupLog()
	for i, a := range os.Args {
		if a == text.FlagBot {
			os.Exit(runHeadless(os.Args[i+1:]))
		}
	}
	ui.Run()
}

func runHeadless(args []string) int {
	cfg, err := parseBotArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitError
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := bot.Run(ctx, cfg); err != nil {
		log.Printf(text.LogBotHeadlessFail, err)
		return exitError
	}
	return exitOK
}

func parseBotArgs(args []string) (bot.Config, error) {
	if len(args) < botArgCount {
		return bot.Config{}, errors.New(text.ErrNotEnoughArgs)
	}
	n := make([]int, botArgCount)
	for i := range n {
		v, err := strconv.Atoi(args[i])
		if err != nil {
			return bot.Config{}, fmt.Errorf(text.ErrArgNotNumber, i+1, args[i])
		}
		n[i] = v
	}
	cfg := bot.Config{
		HeroCount: n[0],
		MinGold:   n[1], MinElixir: n[2], MinDarkElixir: n[3],
		MaxGold: n[4], MaxElixir: n[5], MaxDarkElixir: n[6],
		TroopCount: defaultTroops, UseSiegeMachine: true,
		TapsPerTroop: text.DefaultTapsPerTroop,
	}

	if len(args) > botArgCount {
		v, err := strconv.Atoi(args[botArgCount])
		if err != nil {
			return bot.Config{}, fmt.Errorf(text.ErrArgNotNumber, botArgCount+1, args[botArgCount])
		}
		cfg.TroopCount = v
	}
	if len(args) > botArgCount+1 {
		v, err := strconv.Atoi(args[botArgCount+1])
		if err != nil {
			return bot.Config{}, fmt.Errorf(text.ErrArgNotNumber, botArgCount+2, args[botArgCount+1])
		}
		cfg.UseSiegeMachine = v != 0
	}
	if len(args) > botArgCount+2 {
		v, err := strconv.Atoi(args[botArgCount+2])
		if err != nil {
			return bot.Config{}, fmt.Errorf(text.ErrArgNotNumber, botArgCount+3, args[botArgCount+2])
		}
		cfg.TapsPerTroop = v
	}
	return cfg, nil
}
