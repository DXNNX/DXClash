// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package ui

import (
	"strings"
	"testing"
)

func TestCheckedButZeroNamesOnlyTheStoragesThatDoNothing(t *testing.T) {
	cases := []struct {
		name   string
		fields []maxField
		want   string
	}{
		{"a checked storage with a value is fine",
			[]maxField{{"Max Gold", true, 1000}}, ""},
		{"an unchecked storage at zero is deliberate",
			[]maxField{{"Max Gold", false, 0}}, ""},
		{"an unchecked storage with a value is ignored on purpose",
			[]maxField{{"Max Gold", false, 5000}}, ""},
		{"a checked storage at zero would never stop the bot",
			[]maxField{{"Max Gold", true, 0}}, "Max Gold"},
		{"every offender is named",
			[]maxField{{"Max Gold", true, 0}, {"Max Elixir", true, 0}, {"Max Dark Elixir", true, 0}},
			"Max Gold|Max Elixir|Max Dark Elixir"},
		{"only the offenders are named",
			[]maxField{{"Max Gold", true, 1000}, {"Max Elixir", true, 0}, {"Max Dark Elixir", false, 0}},
			"Max Elixir"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := strings.Join(checkedButZero(c.fields), "|")
			if got != c.want {
				t.Errorf("checkedButZero = %q, want %q", got, c.want)
			}
		})
	}
}
