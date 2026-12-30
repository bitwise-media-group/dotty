// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const mergedPRListCmd = "gh pr list --repo acme/widgets --head feat-a --base main " +
	"--state merged --json number,headRepositoryOwner,headRefOid"

// squashProbeFake answers the git side of SquashLanded for feat-a: trunk at
// T2, the branch cut at T1 with tip B, and a combined patch that git cherry
// marks with mark. Ancestry is false unless a test says otherwise.
func squashProbeFake(mark string) *ghFakeRunner {
	notAncestor := map[string]error{}
	for _, pair := range [][2]string{{"B", "H"}, {"H", "B"}, {"H", "T1"}} {
		notAncestor["git merge-base --is-ancestor "+pair[0]+" "+pair[1]] = exitErr(1)
	}
	return &ghFakeRunner{
		outputs: map[string]string{
			fakeRemoteURLCmd:                    fakeRemoteURL,
			fakeOriginRemoteURLCmd:              fakeRemoteURL,
			"git rev-parse refs/heads/feat-a":   "B\n",
			"git merge-base upstream/main B":    "T1\n",
			"git rev-parse upstream/main":       "T2\n",
			"git rev-parse T1^{tree}":           "tree1\n",
			"git rev-parse B^{tree}":            "tree2\n",
			"git cherry upstream/main P T1":     mark + " P\n",
			"git merge-base --is-ancestor B H":  "",
			"git merge-base --is-ancestor H B":  "",
			"git merge-base --is-ancestor H T1": "",
			"git -c user.name=dotty -c user.email=dotty@localhost commit-tree tree2 -p T1 -m squash probe": "P\n",
		},
		errs: notAncestor,
	}
}

func TestSquashLanded(t *testing.T) {
	const mergedPR = `[{"number":7,"headRefOid":"H","headRepositoryOwner":{"login":"acme"}}]`
	cases := []struct {
		name     string
		mark     string // what git cherry says about the combined patch
		prs      string // gh pr list output
		prErr    error
		ancestor string // "a b": a is an ancestor of b
		setup    func(*ghFakeRunner)
		want     SquashVerdict
		wantGH   bool
	}{
		{
			name: "the combined patch on trunk settles it without GitHub",
			mark: "-",
			want: SquashVerdict{Landed: true},
		},
		{
			name:     "a merged PR that contained the tip landed it",
			mark:     "+",
			prs:      mergedPR,
			ancestor: "B H",
			want:     SquashVerdict{Landed: true},
			wantGH:   true,
		},
		{
			name:     "commits on top of a merged PR keep the branch",
			mark:     "+",
			prs:      mergedPR,
			ancestor: "H B",
			want:     SquashVerdict{ExtendsPR: 7},
			wantGH:   true,
		},
		{
			name:   "a merged PR with unrelated history says nothing",
			mark:   "+",
			prs:    mergedPR,
			wantGH: true,
		},
		{
			name: "a namesake's PR from before the branch was cut says nothing",
			mark: "+",
			prs:  mergedPR,
			setup: func(f *ghFakeRunner) {
				delete(f.errs, "git merge-base --is-ancestor H T1")
				delete(f.errs, "git merge-base --is-ancestor H B")
			},
			wantGH: true,
		},
		{
			name:     "another fork's PR of the same name is not ours",
			mark:     "+",
			prs:      `[{"number":7,"headRefOid":"H","headRepositoryOwner":{"login":"stranger"}}]`,
			ancestor: "B H",
			wantGH:   true,
		},
		{
			name:   "without gh the branch has not landed",
			mark:   "+",
			prErr:  errors.New("gh: not found"),
			wantGH: true,
		},
		{
			name: "no net diff is never landed",
			mark: "-",
			setup: func(f *ghFakeRunner) {
				f.outputs["git rev-parse B^{tree}"] = "tree1\n"
			},
		},
		{
			name: "an unmoved trunk cannot have taken anything",
			mark: "-",
			setup: func(f *ghFakeRunner) {
				f.outputs["git rev-parse upstream/main"] = "T1\n"
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := squashProbeFake(c.mark)
			fake.outputs[mergedPRListCmd] = c.prs
			if c.prErr != nil {
				fake.errs[mergedPRListCmd] = c.prErr
			}
			delete(fake.errs, "git merge-base --is-ancestor "+c.ancestor)
			if c.setup != nil {
				c.setup(fake)
			}
			got, err := SquashLanded(context.Background(), fake,
				Trunk{Remote: "upstream", Branch: "main"}, "feat-a", "", "B")
			if err != nil {
				t.Fatalf("SquashLanded() error: %v", err)
			}
			if got != c.want {
				t.Errorf("SquashLanded() = %+v, want %+v", got, c.want)
			}
			if asked := slices.Contains(fake.calls, mergedPRListCmd); asked != c.wantGH {
				t.Errorf("asked GitHub = %v, want %v", asked, c.wantGH)
			}
		})
	}
}

// squashRepo is a real repository whose origin/main ref tests move by hand:
// SquashLanded only reads the tracking ref, so no remote is needed.
type squashRepo struct {
	*realGitRunner
	t   *testing.T
	ctx context.Context
}

func newSquashRepo(t *testing.T) squashRepo {
	t.Helper()
	r, ctx := initRepo(t)
	s := squashRepo{realGitRunner: r, t: t, ctx: ctx}
	// A hook from the user's global configuration may edit messages.
	s.git("config", "core.hooksPath", "/dev/null")
	s.commit("base", "line 1\nline 2\nline 3\n", "chore: base")
	s.publish()
	return s
}

func (s squashRepo) git(args ...string) {
	s.t.Helper()
	gitRun(s.t, s.dir, args...)
}

func (s squashRepo) commit(file, content, msg string) {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.dir, file), []byte(content), 0o644); err != nil {
		s.t.Fatal(err)
	}
	s.git("add", "-A")
	s.git("commit", "-m", msg)
}

// branch cuts name from start and gives it n commits of its own.
func (s squashRepo) branch(name, start string, n int) {
	s.t.Helper()
	s.git("checkout", "-b", name, start)
	for i := range n {
		s.commit(name, fmt.Sprintf("%s %d\n", name, i), fmt.Sprintf("feat: %s %d", name, i))
	}
}

// squashOnto lands ref on main as one commit, the way GitHub does.
func (s squashRepo) squashOnto(ref string) {
	s.t.Helper()
	s.git("checkout", "main")
	s.git("merge", "--squash", ref)
	s.git("commit", "-m", "squash "+ref)
	s.publish()
}

func (s squashRepo) publish() {
	s.t.Helper()
	s.git("update-ref", "refs/remotes/origin/main", "refs/heads/main")
}

func landedNames(landings []Landing) []string {
	names := make([]string, 0, len(landings))
	for _, l := range landings {
		names = append(names, l.Branch)
	}
	return names
}

func TestSquashLandedBranches(t *testing.T) {
	trunk := Trunk{Remote: "origin", Branch: "main"}
	stack := func(s squashRepo, layers ...string) {
		st := Stack{ID: "s1"}
		for _, l := range layers {
			st.Layers = append(st.Layers, Layer{Branch: l})
		}
		if err := SaveStack(s.ctx, s, st); err != nil {
			s.t.Fatal(err)
		}
	}
	cases := []struct {
		name  string
		build func(s squashRepo)
		want  []string
	}{
		{
			name: "a multi-commit branch squashed after trunk moved",
			build: func(s squashRepo) {
				s.branch("feat-a", "main", 3)
				s.git("checkout", "main")
				s.commit("other", "x\n", "fix: other")
				s.squashOnto("feat-a")
				s.commit("later", "x\n", "fix: later")
				s.publish()
			},
			want: []string{"feat-a"},
		},
		{
			name: "a branch with a commit after the squash",
			build: func(s squashRepo) {
				s.branch("feat-a", "main", 2)
				s.squashOnto("feat-a")
				s.git("checkout", "feat-a")
				s.commit("extra", "x\n", "feat: extra")
			},
		},
		{
			name: "a branch with no net change",
			build: func(s squashRepo) {
				s.branch("feat-a", "main", 1)
				s.git("revert", "--no-edit", "HEAD")
				s.git("checkout", "main")
				s.commit("other", "x\n", "fix: other")
				s.publish()
			},
		},
		{
			name: "only the bottom of a stack",
			build: func(s squashRepo) {
				s.branch("feat-a", "main", 2)
				s.branch("feat-b", "feat-a", 2)
				stack(s, "feat-a", "feat-b")
				s.squashOnto("feat-a")
			},
			want: []string{"feat-a"},
		},
		{
			name: "layers squashed one after another",
			build: func(s squashRepo) {
				s.branch("feat-b", "main", 2) // alphabetical order is not stack order
				s.branch("feat-a", "feat-b", 2)
				stack(s, "feat-b", "feat-a")
				s.squashOnto("feat-b")
				// The second squash holds only the upper layer's own changes.
				s.commit("feat-a", "feat-a 1\n", "squash feat-a")
				s.publish()
			},
			want: []string{"feat-b", "feat-a"},
		},
		{
			name: "an upper layer landing whole takes the ones below",
			build: func(s squashRepo) {
				s.branch("feat-a", "main", 2)
				s.branch("feat-b", "feat-a", 2)
				stack(s, "feat-a", "feat-b")
				s.squashOnto("feat-b")
			},
			want: []string{"feat-a", "feat-b"},
		},
		{
			name: "a lower layer with newer commits than the landed one above",
			build: func(s squashRepo) {
				s.branch("feat-a", "main", 2)
				s.branch("feat-b", "feat-a", 2)
				stack(s, "feat-a", "feat-b")
				s.git("checkout", "feat-a")
				s.commit("late", "x\n", "feat: late")
				s.squashOnto("feat-b")
			},
			want: []string{"feat-b"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newSquashRepo(t)
			c.build(s)
			got, extended, err := SquashLandedBranches(s.ctx, s, trunk, nil)
			if err != nil {
				t.Fatalf("SquashLandedBranches() error: %v", err)
			}
			if names := landedNames(got); !slices.Equal(names, c.want) {
				t.Errorf("SquashLandedBranches() = %q, want %q", names, c.want)
			}
			if len(extended) != 0 {
				t.Errorf("extended = %v, want none without GitHub", extended)
			}
		})
	}
}

// The first landed layer dropped may be the upper one; the base recorded for
// the layer above both must stay the higher of the two tips.
func TestRemoveLandedLayerKeepsHighestBase(t *testing.T) {
	for _, order := range [][]string{{"feat-a", "feat-b"}, {"feat-b", "feat-a"}} {
		t.Run(order[0]+" first", func(t *testing.T) {
			t.Parallel()
			s := newSquashRepo(t)
			s.branch("feat-a", "main", 1)
			s.branch("feat-b", "feat-a", 1)
			s.branch("feat-c", "feat-b", 1)
			st := Stack{ID: "s1", Layers: []Layer{{Branch: "feat-a"}, {Branch: "feat-b"}, {Branch: "feat-c"}}}
			if err := SaveStack(s.ctx, s, st); err != nil {
				t.Fatal(err)
			}
			want, err := RevParse(s.ctx, s, "feat-b")
			if err != nil {
				t.Fatal(err)
			}
			for _, b := range order {
				if st, err = RemoveLandedLayer(s.ctx, s, st, b); err != nil {
					t.Fatalf("RemoveLandedLayer(%s) error: %v", b, err)
				}
			}
			got, err := configGet(s.ctx, s, branchBaseKey("feat-c"))
			if err != nil || got != want {
				t.Errorf("base of feat-c = %q, %v, want feat-b's tip %q", got, err, want)
			}
		})
	}
}

func TestRebaseOntoIgnoresLeftoverBase(t *testing.T) {
	t.Parallel()
	s := newSquashRepo(t)
	s.branch("feat-a", "main", 1)
	s.branch("feat-b", "main", 1)
	// feat-a's tip is not part of feat-b, as after a rebase that was finished
	// by hand.
	tip, err := RevParse(s.ctx, s, "feat-a")
	if err != nil {
		t.Fatal(err)
	}
	if err := configSet(s.ctx, s, branchBaseKey("feat-b"), tip); err != nil {
		t.Fatal(err)
	}
	s.git("checkout", "main")
	s.commit("other", "x\n", "fix: other")
	s.publish()

	if err := RebaseOnto(s.ctx, s, "feat-b", "origin/main"); err != nil {
		t.Fatalf("RebaseOnto() error: %v", err)
	}
	commits, err := LayerCommits(s.ctx, s, "origin/main", "feat-b")
	if err != nil || len(commits) != 1 {
		t.Errorf("feat-b has commits %+v, %v, want its own one", commits, err)
	}
	if base, _ := configGet(s.ctx, s, branchBaseKey("feat-b")); base != "" {
		t.Errorf("base %q survived the rebase", base)
	}
}
