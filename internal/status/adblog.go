// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package status

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"dxclash/internal/paths"
	"dxclash/internal/text"
)

var logMu sync.Mutex

func LogADB(cmd []string, code, stdout, stderr string) {
	logMu.Lock()
	defer logMu.Unlock()
	f, err := os.OpenFile(paths.ADBLogFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, paths.FileMode)
	if err != nil {
		return
	}
	defer f.Close()
	ts := time.Now().Format(text.LogTimestampLayout)
	fmt.Fprintf(f, text.LogLineCommand, ts, strings.Join(cmd, text.Space))
	if code == "" {
		return
	}
	fmt.Fprintf(f, text.LogLineReturn, ts, code)
	if s := strings.TrimSpace(stdout); s != "" {
		fmt.Fprintf(f, text.LogLineStdout, ts, s)
	}
	if s := strings.TrimSpace(stderr); s != "" {
		fmt.Fprintf(f, text.LogLineStderr, ts, s)
	}
}
