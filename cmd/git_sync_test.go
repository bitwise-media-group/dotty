// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeSigner configures repo to sign commits with a stand-in gpg, so the
// resign step of a stack rebase runs without a key.
func fakeSigner(t *testing.T, repo string) {
	t.Helper()
	script := filepath.Join(t.TempDir(), "gpg")
	body := "#!/bin/sh\ncat >/dev/null\n" +
		"printf '\\n[GNUPG:] SIG_CREATED D\\n' >&2\n" +
		"printf -- '-----BEGIN PGP SIGNATURE-----\\n\\nfake\\n-----END PGP SIGNATURE-----\\n'\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	gitT(t, repo, "config", "--local", "gpg.program", script)
	gitT(t, repo, "config", "--local", "user.signingkey", "test")
}

// Each layer edits the line the one below it wrote, so replaying a landed
// layer's own commits onto its squash would conflict.
func TestGitSyncAfterBottomLayerSquashMerged(t *testing.T) {
	cases := []struct {
		name    string
		layers  []string
		viaDone bool // git done drops the landed layer before the sync
	}{
		{"two layers", []string{"feat-a", "feat-b"}, false},
		{"three layers", []string{"feat-a", "feat-b", "feat-c"}, false},
		{"three layers after git done", []string{"feat-a", "feat-b", "feat-c"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := doneRepo(t)
			fakeSigner(t, repo)
			for i, b := range c.layers {
				verb := "append"
				if i == 0 {
					verb = "start"
				}
				if err := execDotty(t, "git", verb, b); err != nil {
					t.Fatalf("git %s %s: %v", verb, b, err)
				}
				commitFile(t, repo, "shared", b+" 1\n", "feat: "+b+" 1")
				commitFile(t, repo, "shared", b+" 2\n", "feat: "+b+" 2")
				gitT(t, repo, "push", "origin", b)
			}
			tip := c.layers[len(c.layers)-1]
			squashOnOrigin(t, repo, "feat-a")
			if c.viaDone {
				if err := execDotty(t, "git", "done"); err != nil {
					t.Fatalf("git done: %v", err)
				}
			}
			gitT(t, repo, "checkout", tip)

			t.Cleanup(func() {
				gitSyncFlags.Yes = false
				gitSyncCmd.Flags().Lookup("yes").Changed = false
			})
			if err := execDotty(t, "git", "sync", "--yes"); err != nil {
				t.Fatalf("git sync: %v", err)
			}

			if branchExists(t, repo, "feat-a") || remoteBranchExists(t, repo, "feat-a") {
				t.Error("squash-merged bottom layer survived the sync")
			}
			parent := "origin/main"
			for _, b := range c.layers[1:] {
				want := "feat: " + b + " 1\nfeat: " + b + " 2"
				if got := gitT(t, repo, "log", "--reverse", "--format=%s", parent+".."+b); got != want {
					t.Errorf("%s..%s = %q, want %q", parent, b, got, want)
				}
				if gitT(t, repo, "rev-parse", b) != gitT(t, repo, "rev-parse", "origin/"+b) {
					t.Errorf("rebased %s was not pushed", b)
				}
				if base := configValue(t, repo, "dotty.branch."+b+".base"); base != "" {
					t.Errorf("%s still records base %s", b, base)
				}
				parent = b
			}
			if got := gitT(t, repo, "show", tip+":shared"); got != tip+" 2" {
				t.Errorf("tip content = %q, want %q", got, tip+" 2")
			}
			id := configValue(t, repo, "dotty.branch."+tip+".stack")
			want := strings.Join(c.layers[1:], ",")
			if got := configValue(t, repo, "dotty.stack."+id+".layers"); got != want {
				t.Errorf("stack layers = %q, want %q", got, want)
			}
		})
	}
}
