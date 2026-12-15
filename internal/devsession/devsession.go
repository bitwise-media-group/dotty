// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package devsession

import "path/filepath"

// Agent is one coding agent a dev session gives a window when installed.
type Agent struct {
	// Bin is the executable looked up on PATH; it doubles as the agent's
	// display name.
	Bin string
	// Glyph is the window icon: a lobe-icons brand codepoint (U+F4000–U+F47FF),
	// which renders only with the lobe-icons font installed and reachable by
	// the terminal — `dotty init` installs ~/Library/Fonts/lobe-icons.ttf and
	// maps the range in ghostty (font-codepoint-map); Rex finds it through
	// CoreText fallback. The pinned release lives in internal/fonts. lobe-icons
	// has no Pi mark, so pi takes the Nerd Font nf-md-pi glyph (U+F03FF), which
	// the terminal's Nerd Font already covers.
	Glyph string
	// Args is the argv tail every launch passes, sandboxed or not.
	Args []string
	// Unsandboxed is the argv tail that runs the agent with its OS sandbox
	// turned off; permission prompts still apply. nil means the agent has no
	// such switch.
	Unsandboxed []string
}

// Window is the agent's tmux-style window name: glyph and name.
func (a Agent) Window() string { return a.Glyph + "  " + a.Bin }

// Agents lists the coding agents in the order their windows appear, after
// the editor and shell windows.
//
// grok launches with --trust: its sandbox profile write-denies
// trusted_folders.toml, so accepting the trust prompt lasts only for that
// session and the prompt returns every launch. --trust records the grant
// before the sandbox starts.
var Agents = []Agent{
	{Bin: "claude", Glyph: "\U000F4036", Unsandboxed: []string{"--settings", `{"sandbox":{"enabled":false}}`}},
	{Bin: "codex", Glyph: "\U000F403E", Unsandboxed: []string{"--sandbox", "danger-full-access"}},
	{Bin: "grok", Glyph: "\U000F4079", Args: []string{"--trust"}, Unsandboxed: []string{"--sandbox", "off"}},
	{Bin: "opencode", Glyph: "\U000F40D3"},
	{Bin: "pi", Glyph: "\U000F03FF", Unsandboxed: []string{"--no-sandbox"}},
}

// Glyphs for the tmux session's non-agent windows: the editor (nf-cod-code)
// and the shell (nf-cod-terminal), plus the marker an unsandboxed agent's
// window carries.
const (
	EditorGlyph      = "\uebc8"
	ShellGlyph       = "\uea85"
	UnsandboxedGlyph = "\uea6c"
)

// Label is a window label carrying the workdir, for terminals whose tab bar
// spans sessions: "<name> · <basename of dir>". It has no glyph because such
// a terminal (Rex) draws its own icon for the program running in the tab.
func Label(name, dir string) string {
	return name + " · " + filepath.Base(dir)
}
