// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package status

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"dxclash/internal/paths"
	"dxclash/internal/text"
)

type Data map[string]any

func Write(data Data) error {
	file := paths.StatusFile()
	tmp := file + text.SuffixTemp
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, b, paths.FileMode); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}

func WriteStatus(name string, extra Data) error {
	data := Data{text.KeyStatus: name}
	for k, v := range extra {
		data[k] = v
	}
	return Write(data)
}

func SaveAttack(gold, elixir, darkElixir int, skipped bool, attacks int, baseID string) {
	saveAttack(Data{}, gold, elixir, darkElixir, skipped, attacks, baseID)
}

func SaveAttackWithSession(gold, elixir, darkElixir int, skipped bool, attacks int, baseID string,
	sessionGold, sessionElixir, sessionDark int) {
	saveAttack(Data{
		text.KeySessionGold:   sessionGold,
		text.KeySessionElixir: sessionElixir,
		text.KeySessionDark:   sessionDark,
	}, gold, elixir, darkElixir, skipped, attacks, baseID)
}

func saveAttack(extra Data, gold, elixir, darkElixir int, skipped bool, attacks int, baseID string) {
	var id any
	if baseID != "" {
		id = baseID
	}
	data := Data{
		text.KeyGold: gold, text.KeyElixir: elixir, text.KeyDarkElixir: darkElixir,
		text.KeySkipped: skipped, text.KeyAttacks: attacks, text.KeyBaseID: id,
	}
	for k, v := range extra {
		data[k] = v
	}
	if err := Write(data); err != nil {
		log.Printf(text.LogStatusSaveFail, err)
	}
}

func Read() (Data, error) {
	b, err := os.ReadFile(paths.StatusFile())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var data Data
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, err
	}
	return data, nil
}

func Clear() {
	for _, p := range []string{paths.StatusFile(), paths.StatusFile() + text.SuffixTemp} {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			log.Printf(text.LogStatusRemoveFail, p, err)
		}
	}
}

func NewBaseID() string {
	return fmt.Sprintf(text.BaseIDFormat, float64(time.Now().UnixNano())/float64(time.Second))
}

func (d Data) String(key string) string {
	s, _ := d[key].(string)
	return s
}

func (d Data) Int(key string) int {
	if f, ok := d[key].(float64); ok {
		return int(f)
	}
	return 0
}

func (d Data) Bool(key string) bool {
	b, _ := d[key].(bool)
	return b
}

func (d Data) Any(key string) any { return d[key] }

func wallCounterDir() string { return filepath.Dir(paths.WallCounterFile()) }
