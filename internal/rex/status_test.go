// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package rex

import "testing"

// TestStatusSequence pins the set-status → OSC 7501 mapping and that the app
// id cannot break out of the sequence's key=value syntax.
func TestStatusSequence(t *testing.T) {
	tests := []struct {
		name, app, state, want string
	}{
		{name: "waiting is done", app: "codex", state: "waiting", want: "\033]7501;state=done:app=codex\033\\"},
		{
			name: "attention is a permission block", app: "codex", state: "attention",
			want: "\033]7501;state=blocked:kind=permission:app=codex\033\\",
		},
		{name: "clear", app: "opencode", state: "clear", want: "\033]7501;state=clear:app=opencode\033\\"},
		{name: "unknown state clears", app: "codex", state: "bogus", want: "\033]7501;state=clear:app=codex\033\\"},
		{
			name: "delimiters stripped from app", app: "co:dex;x=\033", state: "waiting",
			want: "\033]7501;state=done:app=codexx\033\\",
		},
		{name: "empty app omitted", app: "", state: "waiting", want: "\033]7501;state=done\033\\"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StatusSequence(tt.app, tt.state); got != tt.want {
				t.Errorf("StatusSequence(%q, %q) = %q, want %q", tt.app, tt.state, got, tt.want)
			}
		})
	}
}
