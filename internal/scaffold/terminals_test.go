// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package scaffold

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestRenderTerminals pins what each terminal pick renders: its config tree,
// its compiled terminfo entries and its mise fragment, nothing of the
// unpicked terminal, the multiplexer default env.zsh exports, and the ssh
// include of Rex's guard.
func TestRenderTerminals(t *testing.T) {
	const (
		ghosttyConfig = "home/.config/ghostty/config"
		ghosttyInfo   = "home/.terminfo/78/xterm-ghostty"
		rexInit       = "home/.config/rex/init.lua"
		rexInfo       = "home/.terminfo/78/xterm-rex"
		rexTheme      = "home/.config/rex/themes/cyberdream"
	)
	ghosttyFiles := []string{ghosttyConfig, ghosttyInfo, "home/.terminfo/67/ghostty"}
	rexFiles := []string{
		rexInit, rexInfo, rexTheme,
		"home/.terminfo/72/rex", "home/.terminfo/r/rex", "home/.terminfo/x/xterm-rex",
	}
	for _, tc := range []struct {
		name        string
		terminals   []string
		addOns      []string
		ghostty     bool
		rex         bool
		multiplexer string // empty: env.zsh exports none
	}{
		{name: "never asked keeps ghostty", terminals: nil, ghostty: true},
		{name: "ghostty", terminals: []string{"ghostty"}, addOns: []string{"tmux"}, ghostty: true, multiplexer: "tmux"},
		{name: "rex", terminals: []string{"rex"}, rex: true, multiplexer: "rex"},
		{
			name: "ghostty and rex with tmux", terminals: []string{"ghostty", "rex"}, addOns: []string{"tmux"},
			ghostty: true, rex: true, multiplexer: "rex",
		},
		{name: "answered none", terminals: []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Security keys render the ssh config, which carries the guard
			// include; without them ~/.ssh/config is the user's own.
			a := Answers{
				ProfileName: "t", ReposDir: "/r", Terminals: tc.terminals, AddOns: tc.addOns, SecurityKeys: true,
			}
			ops, err := Plan(a)
			if err != nil {
				t.Fatalf("Plan: %v", err)
			}
			repo, profileDir := t.TempDir(), t.TempDir()
			if err := Render(ops, repo, profileDir, NewVars(a, "/home/x", repo)); err != nil {
				t.Fatalf("Render: %v", err)
			}
			exists := func(root, rel string) bool {
				_, err := os.Lstat(filepath.Join(root, rel))
				return err == nil
			}
			for _, f := range ghosttyFiles {
				if exists(repo, f) != tc.ghostty {
					t.Errorf("%s rendered = %v, want %v", f, !tc.ghostty, tc.ghostty)
				}
			}
			for _, f := range rexFiles {
				if exists(repo, f) != tc.rex {
					t.Errorf("%s rendered = %v, want %v", f, !tc.rex, tc.rex)
				}
			}
			for frag, want := range map[string]bool{"terminal-ghostty.toml": tc.ghostty, "terminal-rex.toml": tc.rex} {
				if got := exists(profileDir, filepath.Join(MiseFragmentsDir, frag)); got != want {
					t.Errorf("fragment %s rendered = %v, want %v", frag, got, want)
				}
			}

			env, err := os.ReadFile(filepath.Join(profileDir, "env.zsh"))
			if err != nil {
				t.Fatal(err)
			}
			export := `export DOTTY_MULTIPLEXER="` + tc.multiplexer + `"`
			if tc.multiplexer == "" {
				if bytes.Contains(env, []byte("DOTTY_MULTIPLEXER")) {
					t.Errorf("env.zsh exports DOTTY_MULTIPLEXER without a multiplexer:\n%s", env)
				}
			} else if !bytes.Contains(env, []byte(export)) {
				t.Errorf("env.zsh missing %s:\n%s", export, env)
			}
			if got := bytes.Contains(env, []byte(`export REX_SERVER="${REX_SERVER:-unix://`)); got != tc.rex {
				t.Errorf("env.zsh defaults REX_SERVER = %v, want %v:\n%s", got, tc.rex, env)
			}

			if exists(repo, "home/.ssh/config") {
				t.Error("ssh config rendered into the shared tree, want the profile")
			}
			ssh, err := os.ReadFile(filepath.Join(profileDir, "home/.ssh/config"))
			if err != nil {
				t.Fatal(err)
			}
			const guard = `Include "/home/x/.config/rex/ssh_config"` + "\n"
			if got := bytes.Contains(ssh, []byte(guard)); got != tc.rex {
				t.Errorf("ssh config includes the rex guard = %v, want %v:\n%s", got, tc.rex, ssh)
			}
			if tc.rex && bytes.Index(ssh, []byte(guard)) > bytes.Index(ssh, []byte("Include ~/.ssh/config.d")) {
				t.Errorf("rex guard include must precede the private drop-ins:\n%s", ssh)
			}
		})
	}
}

// TestPlanRejectsUnknownTerminal pins that a typoed --terminals fails when the
// plan is built rather than silently installing no terminal.
func TestPlanRejectsUnknownTerminal(t *testing.T) {
	_, err := Plan(Answers{ProfileName: "t", ReposDir: "/r", Terminals: []string{"ghosty"}})
	if err == nil || !strings.Contains(err.Error(), "terminal:ghosty") {
		t.Fatalf("Plan error = %v, want it to name terminal:ghosty", err)
	}
}

// TestDefaultTerminalHandler pins which app the default-terminal group hands
// scripts to: Ghostty whenever it is picked, Rex when it is the only
// terminal, and no handler changes without a terminal.
func TestDefaultTerminalHandler(t *testing.T) {
	for _, tc := range []struct {
		name      string
		terminals []string
		want      string // bundle id; empty means no duti hook
	}{
		{name: "never asked", terminals: nil, want: "com.mitchellh.ghostty"},
		{name: "both", terminals: []string{"rex", "ghostty"}, want: "com.mitchellh.ghostty"},
		{name: "rex only", terminals: []string{"rex"}, want: "com.superlogical.rex"},
		{name: "none", terminals: []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := Answers{ProfileName: "t", ReposDir: "/r", Terminals: tc.terminals,
				MacOSDefaults: []string{"default-terminal"}}
			got := renderFragment(t, a, "macos-default-terminal.toml")
			if strings.Contains(got, "{{") {
				t.Errorf("template actions left in the render:\n%s", got)
			}
			if tc.want == "" {
				if strings.Contains(got, "duti -s") || strings.Contains(got, "brew:duti") {
					t.Errorf("duti hook rendered without a terminal:\n%s", got)
				}
				return
			}
			if n := strings.Count(got, "duti -s "+tc.want+" "); n != 4 {
				t.Errorf("duti lines for %s = %d, want 4:\n%s", tc.want, n, got)
			}
		})
	}
}

// TestDockPinsRex pins Rex in the Dock only when it is a selected terminal.
func TestDockPinsRex(t *testing.T) {
	for _, tc := range []struct {
		name      string
		terminals []string
		dockApps  []string
		ghostty   bool
		rex       bool
	}{
		{name: "both unasked", terminals: []string{"ghostty", "rex"}, ghostty: true, rex: true},
		{name: "rex only", terminals: []string{"rex"}, rex: true},
		{name: "stale rex pick", terminals: []string{"ghostty"}, dockApps: []string{"ghostty", "rex"}, ghostty: true},
		{name: "picked rex", terminals: []string{"ghostty", "rex"}, dockApps: []string{"rex"}, rex: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := Answers{ProfileName: "t", ReposDir: "/r", Terminals: tc.terminals, DockApps: tc.dockApps,
				MacOSDefaults: []string{"dock"}}
			got := renderFragment(t, a, "macos-dock.toml")
			if strings.Contains(got, `"/Applications/Ghostty.app"`) != tc.ghostty {
				t.Errorf("Ghostty pinned = %v, want %v:\n%s", !tc.ghostty, tc.ghostty, got)
			}
			if strings.Contains(got, `"/Applications/Rex.app"`) != tc.rex {
				t.Errorf("Rex pinned = %v, want %v:\n%s", !tc.rex, tc.rex, got)
			}
		})
	}
}

// renderFragment plans and renders a, returning one rendered mise fragment.
func renderFragment(t *testing.T, a Answers, name string) string {
	t.Helper()
	ops, err := Plan(a)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	repo, profileDir := t.TempDir(), t.TempDir()
	if err := Render(ops, repo, profileDir, NewVars(a, "/home/x", repo)); err != nil {
		t.Fatalf("Render: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(profileDir, MiseFragmentsDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestRexThemesMatchGhostty pins the Rex theme files `dotty rex setup`
// imports to the Ghostty palettes they copy, so the two terminals never
// drift apart.
func TestRexThemesMatchGhostty(t *testing.T) {
	const ghostty, rex = "template/home/.config/ghostty/themes", "template/home/.config/rex/themes"
	entries, err := fs.ReadDir(templateFS, ghostty)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
		want, err := fs.ReadFile(templateFS, ghostty+"/"+e.Name())
		if err != nil {
			t.Fatal(err)
		}
		got, err := fs.ReadFile(templateFS, rex+"/"+e.Name())
		if err != nil {
			t.Errorf("rex theme %s missing: %v", e.Name(), err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("rex theme %s differs from the ghostty palette", e.Name())
		}
	}
	rexEntries, err := fs.ReadDir(templateFS, rex)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range rexEntries {
		if !slices.Contains(names, e.Name()) {
			t.Errorf("rex theme %s has no ghostty counterpart", e.Name())
		}
	}
}

// TestPruneShared removes a shared-tree render the template now renders per
// profile, and is a no-op once it is gone.
func TestPruneShared(t *testing.T) {
	repo := t.TempDir()
	stale := filepath.Join(repo, "home", ".ssh", "config")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("Include ~/.ssh/config.d/*.conf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pruned, err := PruneShared(repo)
	if err != nil {
		t.Fatalf("PruneShared: %v", err)
	}
	if !slices.Equal(pruned, []string{"home/.ssh/config"}) {
		t.Errorf("pruned = %q, want [home/.ssh/config]", pruned)
	}
	if _, err := os.Lstat(stale); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stale shared ssh config still present: %v", err)
	}
	if pruned, err := PruneShared(repo); err != nil || len(pruned) != 0 {
		t.Errorf("second PruneShared = %q, %v; want nothing pruned", pruned, err)
	}
}
