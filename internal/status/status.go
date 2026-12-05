// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package status

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"dxclash/internal/paths"
	"dxclash/internal/text"
)

type Data map[string]any

var session struct {
	mu                 sync.Mutex
	gold, elixir, dark int
}

func SetSessionLoot(gold, elixir, dark int) {
	session.mu.Lock()
	defer session.mu.Unlock()
	session.gold, session.elixir, session.dark = gold, elixir, dark
}

func addSessionLoot(data Data) Data {
	session.mu.Lock()
	defer session.mu.Unlock()
	data[text.KeySessionGold] = session.gold
	data[text.KeySessionElixir] = session.elixir
	data[text.KeySessionDark] = session.dark
	return data
}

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
	data := addSessionLoot(Data{text.KeyStatus: name})
	for k, v := range extra {
		data[k] = v
	}
	return Write(data)
}

func SaveAttack(gold, elixir, darkElixir int, skipped bool, attacks int, baseID string) {
	var id any
	if baseID != "" {
		id = baseID
	}
	err := Write(addSessionLoot(Data{
		text.KeyGold: gold, text.KeyElixir: elixir, text.KeyDarkElixir: darkElixir,
		text.KeySkipped: skipped, text.KeyAttacks: attacks, text.KeyBaseID: id,
	}))
	if err != nil {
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
	switch v := d[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return 0
}

func (d Data) Bool(key string) bool {
	b, _ := d[key].(bool)
	return b
}

func (d Data) Any(key string) any { return d[key] }

func wallCounterDir() string { return filepath.Dir(paths.WallCounterFile()) }
