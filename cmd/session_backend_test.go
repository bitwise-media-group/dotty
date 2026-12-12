// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import "testing"

// TestSessionBackendName pins backend selection: the multiplexer the caller
// is inside wins (tmux before Rex, since tmux inside Rex inherits
// $REX_BLOCK), then the profile default, then tmux.
func TestSessionBackendName(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{name: "nothing set", env: nil, want: backendTmux},
		{name: "inside rex", env: map[string]string{"REX_BLOCK": "block:01"}, want: backendRex},
		{name: "inside tmux", env: map[string]string{"TMUX": "/tmp/tmux,1,0"}, want: backendTmux},
		{
			name: "tmux inside rex",
			env:  map[string]string{"TMUX": "/tmp/tmux,1,0", "REX_BLOCK": "block:01"},
			want: backendTmux,
		},
		{name: "profile default rex", env: map[string]string{"DOTTY_MULTIPLEXER": "rex"}, want: backendRex},
		{name: "profile default tmux", env: map[string]string{"DOTTY_MULTIPLEXER": "tmux"}, want: backendTmux},
		{
			name: "inside tmux beats profile rex",
			env:  map[string]string{"TMUX": "/tmp/tmux,1,0", "DOTTY_MULTIPLEXER": "rex"},
			want: backendTmux,
		},
		{
			name: "inside rex beats profile tmux",
			env:  map[string]string{"REX_BLOCK": "block:01", "DOTTY_MULTIPLEXER": "tmux"},
			want: backendRex,
		},
		{name: "unknown profile value", env: map[string]string{"DOTTY_MULTIPLEXER": "zellij"}, want: backendTmux},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(k string) string { return tt.env[k] }
			if got := sessionBackendName(getenv); got != tt.want {
				t.Errorf("sessionBackendName = %q, want %q", got, tt.want)
			}
		})
	}
}
