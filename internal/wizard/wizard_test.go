// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package wizard

import (
	"slices"
	"testing"

	"github.com/bitwise-media-group/dotty/internal/scaffold"
)

// TestMergeAnswersWorktrees pins the re-run worktree migration: a stored
// legacy in-repo default moves to the shared default, while an explicit
// flag — even one naming the legacy location — and a custom stored answer
// stay as given.
func TestMergeAnswersWorktrees(t *testing.T) {
	cases := []struct {
		name   string
		stored string
		flag   string
		want   string
	}{
		{"legacy default migrates", scaffold.LegacyDefaultWorktrees, "", scaffold.DefaultWorktrees},
		{"explicit legacy flag kept", scaffold.LegacyDefaultWorktrees, ".worktrees", ".worktrees"},
		{"flag overrides stored", "~/wt", "/abs/wt", "/abs/wt"},
		{"custom relative kept", "wt", "", "wt"},
		{"custom absolute kept", "~/wt", "", "~/wt"},
		{"current default kept", scaffold.DefaultWorktrees, "", scaffold.DefaultWorktrees},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prev := scaffold.Answers{Worktrees: c.stored}
			got := mergeAnswers(prev, Flags{Worktrees: c.flag}, "/home/x/Repos", "/home/x/Repos/dots", "/home/x")
			if got.Worktrees != c.want {
				t.Errorf("mergeAnswers(stored %q, flag %q).Worktrees = %q, want %q",
					c.stored, c.flag, got.Worktrees, c.want)
			}
		})
	}
}

// TestMergeAnswersTerminals pins that --terminals replaces the stored pick on
// a re-run and an absent flag keeps it.
func TestMergeAnswersTerminals(t *testing.T) {
	cases := []struct {
		name   string
		stored []string
		flag   []string
		want   []string
	}{
		{"flag replaces", []string{"ghostty"}, []string{"ghostty", "rex"}, []string{"ghostty", "rex"}},
		{"no flag keeps", []string{"rex"}, nil, []string{"rex"}},
		{"flag clears", []string{"ghostty"}, []string{}, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			prev := scaffold.Answers{Terminals: c.stored}
			got := mergeAnswers(prev, Flags{Terminals: c.flag}, "/home/x/Repos", "/home/x/Repos/dots", "/home/x")
			if !slices.Equal(got.Terminals, c.want) {
				t.Errorf("Terminals = %v, want %v", got.Terminals, c.want)
			}
		})
	}
}

// TestDockAppOptions pins the Dock picklist: each selected terminal, then
// each selected agent's desktop app.
func TestDockAppOptions(t *testing.T) {
	cases := []struct {
		name      string
		terminals []string
		agents    []string
		want      []string
	}{
		{"ghostty only", []string{"ghostty"}, nil, []string{"ghostty"}},
		{"rex only", []string{"rex"}, nil, []string{"rex"}},
		{"both plus agents", []string{"rex", "ghostty"}, []string{"codex", "claude-code"},
			[]string{"ghostty", "rex", "claude-code", "codex"}},
		{"no terminal", []string{}, []string{"codex"}, []string{"codex"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, o := range dockAppOptions(c.terminals, c.agents) {
				got = append(got, o.Value)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("dockAppOptions = %v, want %v", got, c.want)
			}
		})
	}
}
