// Copyright (c) 2026 DXNNX. DXClash, all rights reserved.

package settings

import "testing"

func TestDigitsOnly(t *testing.T) {
	cases := []struct{ in, def, want string }{
		{"26,000,000", "0", "26000000"},
		{"", "0", "0"},
		{"abc", "1500000", "1500000"},
		{"1 500 000", "0", "1500000"},
		{"١٢٣", "0", "0"},
	}
	for _, c := range cases {
		if got := DigitsOnly(c.in, c.def); got != c.want {
			t.Errorf("DigitsOnly(%q, %q) = %q, want %q", c.in, c.def, got, c.want)
		}
	}
}
