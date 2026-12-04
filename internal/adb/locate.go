// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package adb

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dxclash/internal/paths"
	"dxclash/internal/proc"
	"dxclash/internal/text"
)

var Exec = resolveExecutable()

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func firstExisting(candidates ...string) string {
	for _, c := range candidates {
		if c != "" && exists(c) {
			return c
		}
	}
	return ""
}

func resolveExecutable() string {
	exeDir := paths.ExeDir()
	wd, _ := os.Getwd()
	found := firstExisting(
		filepath.Join(exeDir, text.FileADBExe),
		filepath.Clean(filepath.Join(exeDir, text.DirParent, text.DirTools, text.FileADBExe)),
		filepath.Join(wd, text.FileADBExe),
	)
	if found != "" {
		return found
	}
	if p := os.Getenv(text.EnvADBPath); p != "" {
		return p
	}
	return text.ADBDefaultExe
}

func hasADBDll(adbPath string) bool {
	if adbPath == "" || adbPath == text.ADBDefaultExe {
		return true
	}
	wd, _ := os.Getwd()
	return firstExisting(
		filepath.Join(filepath.Dir(adbPath), text.FileADBWinAPI),
		filepath.Join(wd, text.FileADBWinAPI),
	) != ""
}

func init() {
	if Exec != text.ADBDefaultExe && !hasADBDll(Exec) {
		log.Printf(text.LogADBMissingDLL, Exec)
	}
}

func Run(timeout time.Duration, args ...string) *proc.Result {
	res, err := proc.Run(timeout, nil, Exec, args...)
	if err != nil {
		if os.IsNotExist(err) || strings.Contains(err.Error(), text.ErrExecutableNotFound) {
			log.Printf(text.LogADBNotFound, Exec)
		} else {
			log.Printf(text.LogADBRunError, err)
		}
		return res
	}
	return res
}
