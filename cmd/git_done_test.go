// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// doneRepo builds a bare origin and a clone of it with main pushed, chdirs
// into the clone, and returns the clone.
func doneRepo(t *testing.T) string {
	t.Helper()
	home := gitEnv(t)
	seed := newRepo(t, filepath.Join(home, "seed"))
	origin := filepath.Join(home, "origin.git")
	gitT(t, home, "clone", "--bare", seed, origin)
	clone := filepath.Join(home, "Repos", "proj")
	gitT(t, home, "clone", origin, clone)
	t.Chdir(clone)
	return clone
}

// mergedAgentWorktree starts an agent worktree, commits in it, and
// fast-forwards main onto that commit without pushing — so the branch is
// merged into main but nowhere on the remote, and git done's own
// fast-forward + push publish it.
func mergedAgentWorktree(t *testing.T, repo, suffix string) string {
	t.Helper()
	if err := execWorktree(t, "add", repo, suffix); err != nil {
		t.Fatalf("add: %v", err)
	}
	path := worktreePath(suffix)
	gitT(t, path, "commit", "--allow-empty", "-m", "agent "+suffix)
	gitT(t, repo, "push", "origin", "agent/proj-"+suffix+":main")
	return path
}

func TestGitDoneRemovesMergedWorktrees(t *testing.T) {
	repo := doneRepo(t)
	path := mergedAgentWorktree(t, repo, "landed")

	if err := execDotty(t, "git", "done"); err != nil {
		t.Fatalf("git done: %v", err)
	}
	if dirExists(path) {
		t.Fatal("merged worktree survived git done")
	}
	if branchExists(t, repo, "agent/proj-landed") {
		t.Fatal("merged agent branch survived git done")
	}
}

func TestGitDoneKeepsDirtyMergedWorktree(t *testing.T) {
	repo := doneRepo(t)
	path := mergedAgentWorktree(t, repo, "dirty")
	if err := os.WriteFile(filepath.Join(path, "wip.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := execDotty(t, "git", "done"); err != nil {
		t.Fatalf("git done: %v", err)
	}
	if !dirExists(path) {
		t.Fatal("dirty merged worktree removed without confirmation")
	}
	if !branchExists(t, repo, "agent/proj-dirty") {
		t.Fatal("branch of a kept worktree was deleted")
	}
}

func TestGitDonePrunesLineageOfMissingBranches(t *testing.T) {
	repo := doneRepo(t)
	gitT(t, repo, "checkout", "-b", "feat/live")
	gitT(t, repo, "commit", "--allow-empty", "-m", "feat: live")
	for key, value := range map[string]string{
		"dotty.stack.cleanup":          "false",
		"dotty.stack.s1.layers":        "feat/gone.v1,feat/live",
		"dotty.branch.feat/gone.v1.pr": "95",
		"dotty.branch.feat/live.stack": "s1",
		"dotty.branch.feat/live.pr":    "96",
		"dotty.stack.s2.layers":        "fix/gone",
		"dotty.branch.fix/gone.stack":  "s2",
	} {
		gitT(t, repo, "config", "--local", key, value)
	}

	if err := execDotty(t, "git", "done"); err != nil {
		t.Fatalf("git done: %v", err)
	}
	got := gitT(t, repo, "config", "--local", "--get-regexp", "^dotty")
	for _, want := range []string{
		"dotty.stack.cleanup false",
		"dotty.stack.s1.layers feat/live",
		"dotty.branch.feat/live.stack s1",
		"dotty.branch.feat/live.pr 96",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("config lost %q; have:\n%s", want, got)
		}
	}
	if strings.Contains(got, "gone") || strings.Contains(got, "s2") {
		t.Errorf("lineage of deleted branches survived:\n%s", got)
	}
}

// configValue reads one local git config value, "" when it is unset.
func configValue(t *testing.T, repo, key string) string {
	t.Helper()
	return gitT(t, repo, "config", "--local", "--default", "", "--get", key)
}

func TestGitStartAndAppendIgnoreDeletedNamesake(t *testing.T) {
	repo := doneRepo(t)
	for _, b := range []string{"reused-1", "reused-2"} {
		gitT(t, repo, "config", "--local", "dotty.stack.old-"+b+".layers", b)
		gitT(t, repo, "config", "--local", "dotty.branch."+b+".stack", "old-"+b)
		gitT(t, repo, "config", "--local", "dotty.branch."+b+".pr", "95")
	}

	if err := execDotty(t, "git", "start", "reused-1"); err != nil {
		t.Fatalf("git start: %v", err)
	}
	if err := execDotty(t, "git", "append", "reused-2"); err != nil {
		t.Fatalf("git append: %v", err)
	}
	for _, b := range []string{"reused-1", "reused-2"} {
		if pr := configValue(t, repo, "dotty.branch."+b+".pr"); pr != "" {
			t.Errorf("%s inherited PR %s from its deleted namesake", b, pr)
		}
		if layers := configValue(t, repo, "dotty.stack.old-"+b+".layers"); layers != "" {
			t.Errorf("old stack of %s survived with layers %s", b, layers)
		}
	}
	id := configValue(t, repo, "dotty.branch.reused-1.stack")
	if got := configValue(t, repo, "dotty.stack."+id+".layers"); got != "reused-1,reused-2" {
		t.Errorf("new stack layers = %q, want reused-1,reused-2", got)
	}
}

// commitFile writes content to file in repo and commits it.
func commitFile(t *testing.T, repo, file, content, msg string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, file), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitT(t, repo, "add", "-A")
	gitT(t, repo, "commit", "-m", msg)
}

// squashOnOrigin lands ref on origin's main as one commit, the way a GitHub
// squash merge does, leaving the clone's own main behind.
func squashOnOrigin(t *testing.T, repo, ref string) {
	t.Helper()
	gitT(t, repo, "fetch", "origin")
	gitT(t, repo, "checkout", "--detach", "origin/main")
	gitT(t, repo, "merge", "--squash", ref)
	gitT(t, repo, "commit", "-m", "squash of "+ref)
	gitT(t, repo, "push", "origin", "HEAD:main")
	gitT(t, repo, "checkout", "main")
}

// remoteBranchExists asks origin itself rather than the tracking refs.
func remoteBranchExists(t *testing.T, repo, branch string) bool {
	t.Helper()
	return gitT(t, repo, "ls-remote", "origin", "refs/heads/"+branch) != ""
}

func TestGitDoneSquashMergedBranches(t *testing.T) {
	repo := doneRepo(t)
	for _, b := range []string{"landed", "extended", "ahead-on-origin", "origin-only", "open"} {
		gitT(t, repo, "checkout", "-b", b, "origin/main")
		commitFile(t, repo, b, "1\n", "feat: "+b+" 1")
		commitFile(t, repo, b, "2\n", "feat: "+b+" 2")
		gitT(t, repo, "push", "-u", "origin", b)
	}
	for _, b := range []string{"landed", "extended", "ahead-on-origin", "origin-only"} {
		squashOnOrigin(t, repo, b)
	}
	gitT(t, repo, "checkout", "extended")
	commitFile(t, repo, "extra", "x\n", "feat: extra")
	// Origin gains a commit that the landed local branch never had.
	gitT(t, repo, "checkout", "--detach", "ahead-on-origin")
	commitFile(t, repo, "extra", "x\n", "feat: pushed from elsewhere")
	gitT(t, repo, "push", "origin", "HEAD:ahead-on-origin")
	gitT(t, repo, "checkout", "main")
	gitT(t, repo, "branch", "-D", "origin-only")

	if err := execDotty(t, "git", "done"); err != nil {
		t.Fatalf("git done: %v", err)
	}
	cases := []struct {
		branch                string
		wantLocal, wantOrigin bool
	}{
		{"landed", false, false},
		{"extended", true, true},
		{"ahead-on-origin", false, true},
		{"origin-only", false, false},
		{"open", true, true},
	}
	for _, c := range cases {
		if got := branchExists(t, repo, c.branch); got != c.wantLocal {
			t.Errorf("local %s exists = %v, want %v", c.branch, got, c.wantLocal)
		}
		if got := remoteBranchExists(t, repo, c.branch); got != c.wantOrigin {
			t.Errorf("origin %s exists = %v, want %v", c.branch, got, c.wantOrigin)
		}
	}
}
