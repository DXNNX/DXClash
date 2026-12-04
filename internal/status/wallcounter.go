// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package status

import (
	"encoding/json"
	"log"
	"os"
	"sync"

	"dxclash/internal/paths"
	"dxclash/internal/text"
)

var wallMu sync.Mutex

type wallCounter struct {
	Total int `json:"total_wall_upgrades"`
}

func WallCounter() int {
	wallMu.Lock()
	defer wallMu.Unlock()
	return readWallCounter()
}

func readWallCounter() int {
	b, err := os.ReadFile(paths.WallCounterFile())
	if err != nil {
		return 0
	}
	var data wallCounter
	if err := json.Unmarshal(b, &data); err != nil {
		log.Printf(text.LogWallCounterReadFail, err)
		return 0
	}
	return data.Total
}

func writeWallCounter(total int) error {
	if err := os.MkdirAll(wallCounterDir(), paths.DirMode); err != nil {
		return err
	}
	b, err := json.Marshal(wallCounter{Total: total})
	if err != nil {
		return err
	}
	return os.WriteFile(paths.WallCounterFile(), b, paths.FileMode)
}

func AddWallUpgrades(n int) int {
	wallMu.Lock()
	defer wallMu.Unlock()
	current := readWallCounter()
	total := current + n
	if err := writeWallCounter(total); err != nil {
		log.Printf(text.LogWallCounterSaveFail, err)
		return 0
	}
	log.Printf(text.LogWallCounterUpdated, current, n, total)
	return total
}

func ResetWallCounter() {
	wallMu.Lock()
	defer wallMu.Unlock()
	if err := writeWallCounter(0); err != nil {
		log.Printf(text.LogWallCounterResetErr, err)
		return
	}
	log.Print(text.LogWallCounterReset)
}
