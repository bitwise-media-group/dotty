// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package mise

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDotfilesRoot(t *testing.T) {
	repo := t.TempDir()
	t.Setenv("HOME", filepath.Dir(repo))
	dir := filepath.Join(repo, "profiles", "work", "mise")
	if err := EnsureConfig(dir); err != nil {
		t.Fatal(err)
	}
	client := New(&fakeRunner{}, "mise", dir)
	for range 2 {
		if err := client.DotfilesRoot(filepath.Join(repo, "home")); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(ConfigPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	wantRoot := `root = "~/` + filepath.Base(repo) + `/home"`
	if strings.Count(string(data), `[settings.dotfiles]`) != 1 || !strings.Contains(string(data), wantRoot) {
		t.Fatalf("capture root config:\n%s", data)
	}
}

func TestDotfilesPassthrough(t *testing.T) {
	r := &fakeRunner{}
	c := New(r, "mise", t.TempDir())
	if err := c.Dotfiles(context.Background(), "track", "--dry-run", "~/a file"); err != nil {
		t.Fatal(err)
	}
	want := "interactive dot --cd " + c.Dir + " track --dry-run ~/a file"
	if got := r.argvs(t, "mise", c.Dir); len(got) != 1 || got[0] != want {
		t.Fatalf("calls = %v", got)
	}
}

// TestPruneMissingDotfiles drops dotty's registrations whose source moved
// away under a managed root, and keeps live ones, user entries outside the
// roots, and long-form tables a user edited.
func TestPruneMissingDotfiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	repoHome := filepath.Join(home, "Repos", "dotfiles", "home")
	live := filepath.Join(repoHome, ".config", "zsh", ".zshrc")
	if err := os.MkdirAll(filepath.Dir(live), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(live, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, "mise")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	config := `[dotfiles]
# dotty: registered home tree
"~/.ssh/config" = { source = "~/Repos/dotfiles/home/.ssh/config", mode = "symlink" }
"~/.config/zsh/.zshrc" = { source = "~/Repos/dotfiles/home/.config/zsh/.zshrc", mode = "symlink" }
"~/.gone" = "~/Repos/dotfiles/home/.gone"
"~/.mine" = "~/elsewhere/.mine"

[dotfiles."~/.edited"]
source = "~/Repos/dotfiles/home/.edited"
`
	if err := os.WriteFile(ConfigPath(dir), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	client := New(&fakeRunner{}, "mise", dir)
	pruned, err := client.PruneMissingDotfiles(repoHome)
	if err != nil {
		t.Fatalf("PruneMissingDotfiles: %v", err)
	}
	if want := []string{"~/.ssh/config", "~/.gone"}; !slices.Equal(pruned, want) {
		t.Errorf("pruned = %q, want %q", pruned, want)
	}
	data, err := os.ReadFile(ConfigPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{`"~/.ssh/config"`, `"~/.gone"`} {
		if strings.Contains(string(data), gone) {
			t.Errorf("config still declares %s:\n%s", gone, data)
		}
	}
	for _, kept := range []string{`"~/.config/zsh/.zshrc"`, `"~/.mine"`, `[dotfiles."~/.edited"]`} {
		if !strings.Contains(string(data), kept) {
			t.Errorf("config lost %s:\n%s", kept, data)
		}
	}

	if pruned, err := client.PruneMissingDotfiles(repoHome); err != nil || len(pruned) != 0 {
		t.Errorf("second PruneMissingDotfiles = %q, %v; want nothing pruned", pruned, err)
	}
}
