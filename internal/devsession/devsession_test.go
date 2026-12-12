// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package devsession

import "testing"

// TestLabel pins the workdir-carrying window label both the Rex layout and
// Rex's init.lua agent keys produce.
func TestLabel(t *testing.T) {
	tests := []struct {
		name, label, dir, want string
	}{
		{name: "repository basename", label: "claude", dir: "/Users/x/Repos/org/dotty", want: "claude · dotty"},
		{name: "trailing slash", label: "zsh", dir: "/Users/x/Repos/web/", want: "zsh · web"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Label(tt.label, tt.dir); got != tt.want {
				t.Errorf("Label(%q, %q) = %q, want %q", tt.label, tt.dir, got, tt.want)
			}
		})
	}
}

// TestAgentWindow pins the tmux window name: glyph and executable.
func TestAgentWindow(t *testing.T) {
	for _, a := range Agents {
		if got, want := a.Window(), a.Glyph+"  "+a.Bin; got != want {
			t.Errorf("%s Window() = %q, want %q", a.Bin, got, want)
		}
	}
}
