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

// phase is the short line the UI shows for what the bot is doing. It rides
// along on every status write, so a phase change never costs the UI the
// loot numbers it is already showing, and a loot write never drops the
// phase.
var phase struct {
	mu   sync.Mutex
	name string
	last Data
}

// SetPhase records what the bot is doing and republishes the last status
// with it, so the line changes as soon as the step does rather than at the
// next attack.
func SetPhase(name string) {
	phase.mu.Lock()
	if phase.name == name {
		phase.mu.Unlock()
		return
	}
	phase.name = name
	log.Printf(text.LogStatusPhase, name)
	data := Data{}
	for k, v := range phase.last {
		data[k] = v
	}
	phase.mu.Unlock()

	if err := Write(addSessionLoot(data)); err != nil {
		log.Printf(text.LogStatusSaveFail, err)
	}
}

// Phase is what the bot last said it was doing.
func Phase() string {
	phase.mu.Lock()
	defer phase.mu.Unlock()
	return phase.name
}

func withPhase(data Data) Data {
	phase.mu.Lock()
	defer phase.mu.Unlock()
	if phase.name != "" {
		data[text.KeyPhase] = phase.name
	}
	phase.last = Data{}
	for k, v := range data {
		if k != text.KeyPhase {
			phase.last[k] = v
		}
	}
	return data
}

func Write(data Data) error {
	data = withPhase(data)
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

func clearPhase() {
	phase.mu.Lock()
	defer phase.mu.Unlock()
	phase.name, phase.last = "", nil
}

func Clear() {
	clearPhase()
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
