// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package git

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// out reads one trimmed line of git output.
func (s squashRepo) out(args ...string) string {
	s.t.Helper()
	b, err := s.Output(s.ctx, "git", args...)
	if err != nil {
		s.t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(b))
}

// squashStack builds feat-a ← feat-b ← feat-c with two commits each, HEAD on
// feat-b, and returns the stack and each layer's commits.
func squashStack(s squashRepo) (Stack, map[string][]Commit) {
	s.t.Helper()
	st := Stack{ID: "s1"}
	commits := map[string][]Commit{}
	parent := "main"
	for _, b := range []string{"feat-a", "feat-b", "feat-c"} {
		s.branch(b, parent, 2)
		cs, err := LayerCommits(s.ctx, s, parent, b)
		if err != nil {
			s.t.Fatal(err)
		}
		commits[b] = cs
		st.Layers = append(st.Layers, Layer{Branch: b})
		parent = b
	}
	s.git("checkout", "feat-b")
	return st, commits
}

func TestSquashLayers(t *testing.T) {
	trunk := Trunk{Remote: "origin", Branch: "main"}
	cases := []struct {
		name          string
		squash        []string
		wantRewritten []string
		wantCounts    []int // commits per layer afterwards
	}{
		{"the bottom moves both layers above", []string{"feat-a"},
			[]string{"feat-a", "feat-b", "feat-c"}, []int{1, 2, 2}},
		{"the middle leaves the bottom alone", []string{"feat-b"},
			[]string{"feat-b", "feat-c"}, []int{2, 1, 2}},
		{"every layer", []string{"feat-a", "feat-b", "feat-c"},
			[]string{"feat-a", "feat-b", "feat-c"}, []int{1, 1, 1}},
		{"nothing to squash", nil, nil, []int{2, 2, 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newSquashRepo(t)
			st, commits := squashStack(s)
			trees := map[string]string{}
			for _, l := range st.Layers {
				trees[l.Branch] = s.out("rev-parse", l.Branch+"^{tree}")
			}
			keep := map[string][]Commit{}
			for _, b := range c.squash {
				keep[b] = commits[b]
			}

			got, rewritten, err := SquashLayers(s.ctx, s, st, trunk, keep)
			if err != nil {
				t.Fatalf("SquashLayers() error: %v", err)
			}
			if !slices.Equal(rewritten, c.wantRewritten) {
				t.Errorf("rewritten = %q, want %q", rewritten, c.wantRewritten)
			}
			parent := "main"
			for i, l := range got.Layers {
				if tree := s.out("rev-parse", l.Branch+"^{tree}"); tree != trees[l.Branch] {
					t.Errorf("content of %s changed", l.Branch)
				}
				after, err := LayerCommits(s.ctx, s, parent, l.Branch)
				if err != nil || len(after) != c.wantCounts[i] {
					t.Errorf("%s has %d commits (%v), want %d", l.Branch, len(after), err, c.wantCounts[i])
				}
				if ok, err := IsAncestor(s.ctx, s, parent, l.Branch); err != nil || !ok {
					t.Errorf("%s does not sit on %s (%v)", l.Branch, parent, err)
				}
				wantTitle := ""
				if slices.Contains(c.squash, l.Branch) {
					wantTitle = s.out("rev-parse", l.Branch)
				}
				if l.TitleSHA != wantTitle {
					t.Errorf("%s nominates %q, want %q", l.Branch, l.TitleSHA, wantTitle)
				}
				parent = l.Branch
			}
			if head := s.out("branch", "--show-current"); head != "feat-b" {
				t.Errorf("HEAD on %q, want feat-b", head)
			}
			if dirty := s.out("status", "--porcelain"); dirty != "" {
				t.Errorf("worktree dirty after squash:\n%s", dirty)
			}
		})
	}
}

// Leaving a message out drops the message only, and the primary commit's
// author carries over even when someone else squashes.
func TestSquashLayersMessageAndAuthor(t *testing.T) {
	t.Parallel()
	s := newSquashRepo(t)
	s.git("checkout", "-b", "feat-a")
	s.commit("one", "1\n", "chore: dropped")
	s.commit("two", "2\n", "fix: kept\n\n# not a comment")
	s.commit("three", "3\n", "feat: primary")
	s.git("commit", "--amend", "--no-edit", "--author", "Ada <ada@example.com>", "--date", "2026-01-02T03:04:05+00:00")
	commits, err := LayerCommits(s.ctx, s, "main", "feat-a")
	if err != nil {
		t.Fatal(err)
	}

	st := Stack{ID: "s1", Layers: []Layer{{Branch: "feat-a"}}}
	if _, _, err := SquashLayers(s.ctx, s, st, Trunk{Remote: "origin", Branch: "main"},
		map[string][]Commit{"feat-a": commits[1:]}); err != nil {
		t.Fatalf("SquashLayers() error: %v", err)
	}
	if got, want := s.out("log", "-1", "--format=%B"), "feat: primary\n\nfix: kept\n\n# not a comment"; got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
	if got, want := s.out("log", "-1", "--format=%an <%ae> %at"), "Ada <ada@example.com> 1767323045"; got != want {
		t.Errorf("author = %q, want %q", got, want)
	}
	if files := s.out("diff", "--name-only", "main", "feat-a"); files != "one\nthree\ntwo" {
		t.Errorf("files changed = %q, want all three", files)
	}
}

// failingRunner fails the nth interactive command, standing in for a signing
// prompt that is cancelled; ctx is cancelled with it, as Ctrl-C would.
type failingRunner struct {
	squashRepo
	left   int
	cancel context.CancelFunc
}

var errSigning = errors.New("signing cancelled")

func (r *failingRunner) RunInteractive(ctx context.Context, name string, args ...string) error {
	if r.left--; r.left == 0 {
		r.cancel()
		return errSigning
	}
	return r.squashRepo.RunInteractive(ctx, name, args...)
}

func TestSquashLayersRollsBack(t *testing.T) {
	// Three interactive steps: squash feat-a, move feat-b, squash feat-c.
	for n, step := range []string{"squashing the bottom", "moving the middle", "squashing the tip"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			s := newSquashRepo(t)
			st, commits := squashStack(s)
			before := s.out("for-each-ref", "refs/heads")

			ctx, cancel := context.WithCancel(s.ctx)
			defer cancel()
			r := &failingRunner{squashRepo: s, left: n + 1, cancel: cancel}
			_, _, err := SquashLayers(ctx, r, st, Trunk{Remote: "origin", Branch: "main"},
				map[string][]Commit{"feat-a": commits["feat-a"], "feat-c": commits["feat-c"]})
			if !errors.Is(err, errSigning) {
				t.Fatalf("SquashLayers() error = %v, want %v", err, errSigning)
			}
			if after := s.out("for-each-ref", "refs/heads"); after != before {
				t.Errorf("branches not restored:\n%s\nwant:\n%s", after, before)
			}
			if head := s.out("branch", "--show-current"); head != "feat-b" {
				t.Errorf("HEAD on %q, want feat-b", head)
			}
			if dirty := s.out("status", "--porcelain"); dirty != "" {
				t.Errorf("worktree dirty after rollback:\n%s", dirty)
			}
		})
	}
}

// An unfinished upper layer that already needed a rebase is not a reason to
// refuse the squash; it stays put, with its start recorded for the next sync.
func TestSquashLayersLeavesStaleUpperLayer(t *testing.T) {
	t.Parallel()
	s := newSquashRepo(t)
	st, commits := squashStack(s)
	s.git("checkout", "feat-b")
	s.commit("late", "x\n", "feat: late")
	commits["feat-b"] = append(commits["feat-b"], Commit{SHA: s.out("rev-parse", "HEAD"), Subject: "feat: late"})
	fork, tip := commits["feat-b"][1].SHA, s.out("rev-parse", "feat-c")

	_, rewritten, err := SquashLayers(s.ctx, s, st, Trunk{Remote: "origin", Branch: "main"},
		map[string][]Commit{"feat-b": commits["feat-b"]})
	if err != nil {
		t.Fatalf("SquashLayers() error: %v", err)
	}
	if !slices.Equal(rewritten, []string{"feat-b"}) {
		t.Errorf("rewritten = %q, want feat-b alone", rewritten)
	}
	if got := s.out("rev-parse", "feat-c"); got != tip {
		t.Errorf("stale feat-c moved to %s", got)
	}
	if base := s.out("config", "--local", "--default", "", "--get", branchBaseKey("feat-c")); base != fork {
		t.Errorf("base of feat-c = %q, want %q", base, fork)
	}
}
