// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

//go:build embedded

package runtimedeps

import (
	"embed"
	"path"

	"dxclash/internal/text"
)

//go:embed payload/*.zip
var payload embed.FS

func payloads() map[string][]byte {
	entries, err := payload.ReadDir(text.PayloadDir)
	if err != nil {
		return nil
	}
	out := make(map[string][]byte, len(entries))
	for _, e := range entries {
		b, err := payload.ReadFile(path.Join(text.PayloadDir, e.Name()))
		if err != nil {
			continue
		}
		out[e.Name()] = b
	}
	return out
}
