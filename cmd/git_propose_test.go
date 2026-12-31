// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"github.com/bitwise-media-group/dotty/internal/cli"
	"github.com/bitwise-media-group/dotty/internal/git"
	"github.com/bitwise-media-group/dotty/internal/tui"
)

// fakeLayerLog answers the one `git log` LayerCommits issues, joining commits
// with the NUL/RS framing that format string produces.
type fakeLayerLog struct {
	commits []git.Commit
	err     error
	spec    string // the rev range the log was asked for
}

func (f *fakeLayerLog) Output(_ context.Context, _ string, args ...string) ([]byte, error) {
	f.spec = args[len(args)-1]
	if f.err != nil {
		return nil, f.err
	}
	var b strings.Builder
	for _, c := range f.commits {
		b.WriteString(c.SHA + "\x00" + c.Subject + "\x00" + c.Body + "\x1e")
	}
	return []byte(b.String()), nil
}

func (f *fakeLayerLog) Run(context.Context, string, ...string) error            { return nil }
func (f *fakeLayerLog) RunInteractive(context.Context, string, ...string) error { return nil }

func TestLayerTitleCommit(t *testing.T) {
	one := git.Commit{SHA: "aaaaaaaaaaaa", Subject: "feat: only", Body: "sole body"}
	two := git.Commit{SHA: "bbbbbbbbbbbb", Subject: "feat: second", Body: "second body"}
	cases := []struct {
		name     string
		commits  []git.Commit
		logErr   error
		titleSHA string
		want     string // wanted subject; empty means no commit resolves
		wantBody string // checked when set
		wantSpec string
	}{
		{
			name:     "a single-commit layer needs no nomination",
			commits:  []git.Commit{one},
			want:     "feat: only",
			wantSpec: "feat-a..feat-b",
		},
		{
			name:     "an abbreviated nomination still resolves",
			commits:  []git.Commit{one, two},
			titleSHA: "bbbbbbb",
			want:     "feat: second",
		},
		{
			name:     "the summary is rebuilt from every commit",
			commits:  []git.Commit{one, two},
			titleSHA: git.SummaryTitleSHA,
			want:     "feat: only",
			wantBody: "sole body\n\nsecond body",
		},
		{
			name:    "a multi-commit layer with no nomination does not resolve",
			commits: []git.Commit{one, two},
		},
		{
			name:     "a nomination the rebase dropped does not resolve",
			commits:  []git.Commit{one, two},
			titleSHA: "cccccccc",
		},
		{
			name:   "an unreadable log does not resolve",
			logErr: errors.New("fatal: bad revision"),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := git.Stack{ID: "s1", Layers: []git.Layer{
				{Branch: "feat-a"},
				{Branch: "feat-b", TitleSHA: c.titleSHA},
			}}
			fake := &fakeLayerLog{commits: c.commits, err: c.logErr}
			got, ok := layerTitleCommit(context.Background(), fake, s, 1,
				git.Trunk{Remote: "upstream", Branch: "main"})
			if ok != (c.want != "") {
				t.Fatalf("layerTitleCommit() ok = %v, want %v", ok, c.want != "")
			}
			if ok && got.Subject != c.want {
				t.Errorf("layerTitleCommit() subject = %q, want %q", got.Subject, c.want)
			}
			if c.wantBody != "" && got.Body != c.wantBody {
				t.Errorf("layerTitleCommit() body = %q, want %q", got.Body, c.wantBody)
			}
			// The exclusive lower bound is the layer below, not trunk.
			if c.wantSpec != "" && fake.spec != c.wantSpec {
				t.Errorf("logged %q, want %q", fake.spec, c.wantSpec)
			}
		})
	}
}

// Whatever the picklist returns is stored as the layer's TitleSHA, and the
// refresh that follows must rebuild the same text from it.
func TestTitleOptionsRoundTrip(t *testing.T) {
	commits := []git.Commit{
		{SHA: "aaaaaaaaaaaa", Subject: "fix: first", Body: "first body"},
		{SHA: "bbbbbbbbbbbb", Subject: "feat: second", Body: "second body"},
	}
	opts := titleOptions(commits)
	if len(opts) != 3 || !opts[0].Selected || opts[0].Label != "Summarise all 2 commits" {
		t.Fatalf("titleOptions() = %+v, want the summary first and preselected", opts)
	}
	wantSubjects := []string{"feat: second", "fix: first", "feat: second"}
	for i, o := range opts {
		chosen := titleChoice(commits, o.Value)
		if chosen.Subject != wantSubjects[i] {
			t.Errorf("titleChoice(%q) subject = %q, want %q", o.Value, chosen.Subject, wantSubjects[i])
		}
		s := git.Stack{ID: "s1", Layers: []git.Layer{{Branch: "feat-a", TitleSHA: chosen.SHA}}}
		got, ok := layerTitleCommit(context.Background(), &fakeLayerLog{commits: commits}, s, 0,
			git.Trunk{Remote: "origin", Branch: "main"})
		if !ok || got != chosen {
			t.Errorf("layerTitleCommit() = %+v, %v, want %+v", got, ok, chosen)
		}
	}
}

func TestSquashOptions(t *testing.T) {
	commits := []git.Commit{
		{SHA: "aaaaaaaaaaaa", Subject: "chore: first"},
		{SHA: "bbbbbbbbbbbb", Subject: "feat!: second"},
		{SHA: "cccccccccccc", Subject: "feat: third", Body: "BREAKING CHANGE: v1 is gone"},
	}
	wantLocked := []bool{false, true, true}
	for i, o := range squashOptions(commits) {
		if !o.Selected || o.Locked != wantLocked[i] || o.Value != commits[i].SHA {
			t.Errorf("option %d = %+v, want it ticked with Locked = %v", i, o, wantLocked[i])
		}
	}

	got := keptCommits(commits, []string{"cccccccccccc", "aaaaaaaaaaaa"})
	if len(got) != 2 || got[0].SHA != commits[0].SHA || got[1].SHA != commits[2].SHA {
		t.Errorf("keptCommits() = %+v, want the first and third in commit order", got)
	}
}

// squashFixture builds a published stack feat-a ← feat-b ← feat-c of two
// commits each and returns what squashLayers needs to work on it.
func squashFixture(t *testing.T) (string, *cli.ExecRunner, git.Stack) {
	t.Helper()
	repo := doneRepo(t)
	for i, b := range []string{"feat-a", "feat-b", "feat-c"} {
		verb := "append"
		if i == 0 {
			verb = "start"
		}
		if err := execDotty(t, "git", verb, b); err != nil {
			t.Fatalf("git %s %s: %v", verb, b, err)
		}
		commitFile(t, repo, b, "1\n", "chore: "+b+" 1")
		commitFile(t, repo, b, "2\n", "feat: "+b+" 2")
		gitT(t, repo, "push", "origin", b)
	}
	r := newRunner(cli.System())
	s, err := git.LoadStackForHEAD(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	return repo, r, s
}

func TestProposeSquashLayers(t *testing.T) {
	repo, r, s := squashFixture(t)
	trunk := git.Trunk{Remote: "origin", Branch: "main"}
	var asked []string
	keepAll := func(branch string, commits []git.Commit) ([]git.Commit, error) {
		asked = append(asked, branch)
		return commits, nil
	}
	// Proposing from feat-b: feat-c is out of scope, but has to follow.
	if _, err := squashLayers(context.Background(), cli.System(), r, s, trunk, 1, nil, keepAll); err != nil {
		t.Fatalf("squashLayers() error: %v", err)
	}
	if want := []string{"feat-a", "feat-b"}; !slices.Equal(asked, want) {
		t.Errorf("asked about %q, want %q", asked, want)
	}
	cases := []struct{ parent, branch, want string }{
		{"origin/main", "feat-a", "feat: feat-a 2"},
		{"feat-a", "feat-b", "feat: feat-b 2"},
		{"feat-b", "feat-c", "feat: feat-c 2\nchore: feat-c 1"},
	}
	for _, c := range cases {
		if got := gitT(t, repo, "log", "--format=%s", c.parent+".."+c.branch); got != c.want {
			t.Errorf("%s..%s = %q, want %q", c.parent, c.branch, got, c.want)
		}
		local := gitT(t, repo, "rev-parse", c.branch)
		if remote := gitT(t, repo, "ls-remote", "origin", "refs/heads/"+c.branch); !strings.HasPrefix(remote, local) {
			t.Errorf("origin has %s = %q, want %s", c.branch, remote, local)
		}
	}
	want := gitT(t, repo, "rev-parse", "feat-b")
	if got := configValue(t, repo, "dotty.branch.feat-b.titlesha"); got != want {
		t.Errorf("feat-b nominates %q, want its squash %q", got, want)
	}
}

func TestProposeSquashChangesNothingWhenRefused(t *testing.T) {
	keepAll := func(_ string, commits []git.Commit) ([]git.Commit, error) { return commits, nil }
	cases := []struct {
		name  string
		setup func(t *testing.T, repo string)
		ask   func(string, []git.Commit) ([]git.Commit, error)
	}{
		{
			name: "backing out of the second question",
			ask: func(branch string, commits []git.Commit) ([]git.Commit, error) {
				if branch == "feat-b" {
					return nil, tui.ErrAborted
				}
				return commits, nil
			},
		},
		{
			name: "uncommitted changes",
			setup: func(t *testing.T, repo string) {
				if err := os.WriteFile(filepath.Join(repo, "wip"), []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			ask: keepAll,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, r, s := squashFixture(t)
			if c.setup != nil {
				c.setup(t, repo)
			}
			before := gitT(t, repo, "for-each-ref")
			if _, err := squashLayers(context.Background(), cli.System(), r, s,
				git.Trunk{Remote: "origin", Branch: "main"}, 2, nil, c.ask); err == nil {
				t.Fatal("squashLayers() succeeded, want an error")
			}
			if after := gitT(t, repo, "for-each-ref"); after != before {
				t.Errorf("refs changed:\n%s\nwant:\n%s", after, before)
			}
		})
	}
}

// githubRepo is doneRepo with origin at a GitHub address: ssh reaches the
// local bare repository instead, and gh is a script that logs each call as one
// line, with newlines in arguments shown as "|". PR numbers count up from 1.
func githubRepo(t *testing.T) (repo string, ghCalls func() []string) {
	t.Helper()
	repo = doneRepo(t)
	origin := gitT(t, repo, "remote", "get-url", "origin")
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	scripts := map[string]string{
		"ssh": "#!/bin/sh\nfor last; do :; done\nexec ${last%% *} '" + origin + "'\n",
		"gh": "#!/bin/sh\nd='" + bin + "'\n" + `
for a; do printf '%s ' "$a" | tr '\n' '|'; done >>"$d/calls"; echo >>"$d/calls"
case "$1 $2" in
"api graphql")
  echo '{"autoMergeAllowed":true,"rebaseMergeAllowed":true,'
  echo '"squashMergeAllowed":true,"mergeCommitAllowed":true}' ;;
"pr list") echo '[]' ;;
"pr create") echo >>"$d/prs"; echo "https://github.com/acme/widgets/pull/$(grep -c '' "$d/prs")" ;;
"pr view") echo null ;;
esac
`,
	}
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GIT_SSH_COMMAND", filepath.Join(bin, "ssh"))
	gitT(t, repo, "remote", "set-url", "origin", "git@github.com:acme/widgets.git")
	return repo, func() []string {
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
}

// Which layers get armed depends on how the PRs land: a squash takes one layer
// at a time, everything else covers the whole stack.
func TestProposeArmsLayers(t *testing.T) {
	cases := []struct {
		mode string
		verb string // the gh call that arms a PR
		want []string
	}{
		{"squash", "pr merge", []string{
			"pr merge 1 --repo acme/widgets --auto --squash --subject feat: feat-a (#1) --body Why feat-a.",
		}},
		{"rebase", "pr merge", []string{
			"pr merge 1 --repo acme/widgets --auto --rebase",
			"pr merge 2 --repo acme/widgets --auto --rebase",
		}},
		{"comment", "pr comment", []string{
			"pr comment 1 --repo acme/widgets --body /auto-merge",
			"pr comment 2 --repo acme/widgets --body /auto-merge",
		}},
	}
	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			resetProposeFlags(t)
			t.Cleanup(func() { resetProposeFlags(t) })
			repo, ghCalls := githubRepo(t)
			for i, b := range []string{"feat-a", "feat-b"} {
				if err := execDotty(t, "git", []string{"start", "append"}[i], b); err != nil {
					t.Fatalf("create %s: %v", b, err)
				}
				commitFile(t, repo, b, "x\n", "feat: "+b+"\n\nWhy "+b+".")
			}
			if err := execDotty(t, "git", "propose", "--auto-merge="+c.mode); err != nil {
				t.Fatalf("git propose: %v", err)
			}
			var got []string
			for _, call := range ghCalls() {
				if strings.HasPrefix(call, c.verb) {
					got = append(got, strings.TrimSpace(call))
				}
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("arming calls = %q, want %q", got, c.want)
			}
		})
	}
}

// resetProposeFlags returns the propose command to its pre-parse state: the
// flag values and cobra's "changed" bookkeeping alike, since the command is a
// package-level singleton shared by every case.
func resetProposeFlags(t *testing.T) {
	t.Helper()
	gitProposeFlags.All = false
	gitProposeFlags.AutoMerge = autoMergeOff
	gitProposeFlags.Browse = false
	gitProposeFlags.Copy = false
	gitProposeFlags.Draft = false
	gitProposeFlags.Squash = false
	gitProposeCmd.Flags().VisitAll(func(f *pflag.Flag) { f.Changed = false })
}

func TestProposeDraftExcludesAutoMerge(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"draft alone", []string{"--draft"}, false},
		{"auto-merge alone", []string{"--auto-merge=rebase"}, false},
		{"a draft cannot also be flagged to merge", []string{"--draft", "--auto-merge=rebase"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resetProposeFlags(t)
			t.Cleanup(func() { resetProposeFlags(t) })
			if err := gitProposeCmd.Flags().Parse(c.args); err != nil {
				t.Fatalf("parse %v: %v", c.args, err)
			}
			if err := gitProposeCmd.ValidateFlagGroups(); (err != nil) != c.wantErr {
				t.Fatalf("ValidateFlagGroups() error = %v, wantErr %v", err, c.wantErr)
			}
		})
	}
}

// A configured auto-merge is a default, not an argument, so --draft may be
// given alongside it: the value lands but the flag stays unchanged, and
// propose drops it at run time rather than refusing the command line.
func TestProposeDraftToleratesConfiguredAutoMerge(t *testing.T) {
	resetProposeFlags(t)
	t.Cleanup(func() { resetProposeFlags(t) })
	if err := gitProposeCmd.Flags().Parse([]string{"--draft"}); err != nil {
		t.Fatalf("parse --draft: %v", err)
	}
	fake := &fakeGitConfig{values: map[string]string{"dotty.propose.auto-merge": "rebase"}}
	if err := applyGitConfigFlagDefaults(context.Background(), fake, gitProposeCmd); err != nil {
		t.Fatalf("applyGitConfigFlagDefaults: %v", err)
	}
	if gitProposeFlags.AutoMerge != "rebase" {
		t.Errorf("AutoMerge = %q, want %q from config", gitProposeFlags.AutoMerge, "rebase")
	}
	if err := gitProposeCmd.ValidateFlagGroups(); err != nil {
		t.Errorf("ValidateFlagGroups() error = %v, want nil for a config-sourced default", err)
	}
}

func TestAutoMergeModeSet(t *testing.T) {
	cases := []struct {
		in      string
		want    autoMergeMode
		wantErr bool
	}{
		{"merge", "merge", false},
		{"rebase", "rebase", false},
		{"squash", "squash", false},
		{"comment", autoMergeComment, false},
		{"REBASE", "rebase", false},
		{"COMMENT", autoMergeComment, false},
		{"true", "", true},
		{"false", "", true},
		{"yes", "", true},
		{"banana", "", true},
		{"", "", true},
	}
	for _, c := range cases {
		t.Run("input "+c.in, func(t *testing.T) {
			var m autoMergeMode
			err := m.Set(c.in)
			if (err != nil) != c.wantErr {
				t.Fatalf("Set(%q) error = %v, wantErr %v", c.in, err, c.wantErr)
			}
			if !c.wantErr && m != c.want {
				t.Errorf("Set(%q) = %q, want %q", c.in, m, c.want)
			}
		})
	}
}

func TestAutoMergeModeMergeMethod(t *testing.T) {
	cases := []struct {
		mode autoMergeMode
		want string
	}{
		{autoMergeOff, ""},
		{autoMergeComment, ""},
		{"merge", "merge"},
		{"rebase", "rebase"},
		{"squash", "squash"},
	}
	for _, c := range cases {
		if got := c.mode.mergeMethod(); got != c.want {
			t.Errorf("(%q).mergeMethod() = %q, want %q", c.mode, got, c.want)
		}
	}
}
