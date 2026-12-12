// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"
)

// TestTmuxSetStatusNeverFails pins the hook contract: whatever the argv shape
// or environment, the command exits 0. The tmux cases point $TMUX at a socket
// that cannot exist so the real tmux client fails (or is absent entirely) and
// the error is swallowed; the non-tmux cases fall back to the terminal title,
// whose /dev/tty write fails harmlessly when the test has no terminal.
func TestTmuxSetStatusNeverFails(t *testing.T) {
	tests := []struct {
		name string
		tmux string // $TMUX value; empty selects the terminal-title branch
		args []string
	}{
		{name: "no state, no tmux", args: []string{"tmux", "set-status"}},
		{name: "unknown state, no tmux", args: []string{"tmux", "set-status", "bogus"}},
		{
			name: "waiting, unreachable tmux",
			tmux: "/dev/null/no-such-socket,0,0",
			args: []string{"tmux", "set-status", "waiting"},
		},
		{name: "app flag, no tmux", args: []string{"tmux", "set-status", "waiting", "--app", "codex"}},
		{name: "unknown flag, no tmux", args: []string{"tmux", "set-status", "waiting", "--bogus"}},
		{
			name: "extra args, unreachable tmux",
			tmux: "/dev/null/no-such-socket,0,0",
			args: []string{"tmux", "set-status", "attention", "extra"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TMUX", tt.tmux)
			t.Setenv("TMUX_PANE", "%999")

			if err := execDotty(t, tt.args...); err != nil {
				t.Errorf("execute %v = %v, want nil", tt.args, err)
			}
		})
	}
}

// TestTerminalStatus pins what set-status writes outside tmux: nothing in Rex
// unless the hook names its app (Claude Code, Grok and Pi report natively, so
// a write would double the badge), an OSC 7501 report when it does, and the
// OSC 0 title anywhere else.
func TestTerminalStatus(t *testing.T) {
	tests := []struct {
		name  string
		env   map[string]string
		state string
		app   string
		want  string
	}{
		{name: "rex without app writes nothing", env: map[string]string{"REX_BLOCK": "block:01"}, state: "attention"},
		{
			name: "rex with app reports status", env: map[string]string{"REX_BLOCK": "block:01"},
			state: "attention", app: "codex", want: "\033]7501;state=blocked:kind=permission:app=codex\033\\",
		},
		{
			name: "elsewhere titles the terminal", env: map[string]string{"PWD": "/repo/dotty"},
			state: "waiting", app: "codex", want: "\033]0;● dotty\007",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := terminalStatus(func(k string) string { return tt.env[k] }, tt.state, tt.app)
			if got != tt.want {
				t.Errorf("terminalStatus = %q, want %q", got, tt.want)
			}
			if tt.want == "" && strings.Contains(got, "\033") {
				t.Errorf("terminalStatus wrote an escape sequence: %q", got)
			}
		})
	}
}
