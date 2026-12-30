// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package git

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Landing is a branch whose work is already on trunk.
type Landing struct {
	Branch string
	// Tip is the commit the branch pointed at when it was found to have
	// landed. It is only set for a squash landing.
	Tip string
	// Squashed marks work that landed as a different commit, so the branch is
	// not an ancestor of trunk and git's own merged checks do not see it.
	Squashed bool
}

// ExtendedPR is a branch whose pull request merged but which holds commits
// made on top of what the pull request contained, so it has not landed.
type ExtendedPR struct {
	Branch string
	PR     int
}

// SquashVerdict is what SquashLanded found out about one branch.
type SquashVerdict struct {
	Landed bool
	// ExtendsPR is the merged pull request the branch has further commits on
	// top of; 0 when there is none. It is never set together with Landed.
	ExtendsPR int
}

// SquashLanded reports whether the commits in base..tip landed on trunk
// combined into one commit. An empty base means the merge base with trunk.
//
// The combined patch is looked for among trunk's commits first, which works
// offline. When trunk's surrounding lines moved before the merge, that patch
// matches nothing, so GitHub is asked for a merged pull request from branch
// next; it counts only when it contained tip, which keeps commits added later
// safe. Without an answer from GitHub the branch has not landed.
func SquashLanded(ctx context.Context, r Runner, trunk Trunk, branch, base, tip string) (SquashVerdict, error) {
	fork, err := mergeBase(ctx, r, trunk.Ref(), tip)
	if err != nil {
		return SquashVerdict{}, err
	}
	trunkSHA, err := RevParse(ctx, r, trunk.Ref())
	if err != nil {
		return SquashVerdict{}, err
	}
	if fork == trunkSHA {
		return SquashVerdict{}, nil // trunk has not moved since the branch was cut
	}
	if base == "" {
		base = fork
	}
	landed, changed, err := patchOnTrunk(ctx, r, trunk, base, tip)
	if err != nil || landed || !changed {
		return SquashVerdict{Landed: landed}, err
	}

	prs, err := listHeadPRs(ctx, r, trunk.Remote, branch, trunk.Branch, "merged", "headRefOid")
	if err != nil {
		return SquashVerdict{}, nil // no gh, no network, or not a GitHub remote
	}
	var v SquashVerdict
	for _, pr := range prs {
		// A head already behind the fork point belongs to earlier work that
		// landed whole; a later branch of the same name says nothing about it.
		if old, err := IsAncestor(ctx, r, pr.HeadRefOid, fork); err == nil && old {
			continue
		}
		// The pull request's head may be missing locally; that errors, and an
		// unanswerable question is not a yes.
		if in, err := IsAncestor(ctx, r, tip, pr.HeadRefOid); err == nil && in {
			return SquashVerdict{Landed: true}, nil
		}
		if on, err := IsAncestor(ctx, r, pr.HeadRefOid, tip); err == nil && on {
			v.ExtendsPR = max(v.ExtendsPR, pr.Number)
		}
	}
	return v, nil
}

// patchOnTrunk reports whether the combined diff of base..tip matches a commit
// on trunk, and whether there is a diff at all: a branch with no net change
// matches nothing and is never treated as landed.
func patchOnTrunk(ctx context.Context, r Runner, trunk Trunk, base, tip string) (landed, changed bool, err error) {
	baseTree, err := RevParse(ctx, r, base+"^{tree}")
	if err != nil {
		return false, false, err
	}
	tipTree, err := RevParse(ctx, r, tip+"^{tree}")
	if err != nil {
		return false, false, err
	}
	if baseTree == tipTree {
		return false, false, nil
	}
	// The commit is only ever compared, never referenced, so its identity is
	// a placeholder: commit-tree would otherwise fail where none is set.
	out, err := r.Output(ctx, "git", "-c", "user.name=dotty", "-c", "user.email=dotty@localhost",
		"commit-tree", tipTree, "-p", base, "-m", "squash probe")
	if err != nil {
		return false, true, fmt.Errorf("combine %s..%s: %w", base, tip, err)
	}
	probe := strings.TrimSpace(string(out))
	out, err = r.Output(ctx, "git", "cherry", trunk.Ref(), probe, base)
	if err != nil {
		return false, true, fmt.Errorf("compare %s with %s: %w", tip, trunk.Ref(), err)
	}
	return strings.TrimSpace(string(out)) == "- "+probe, true, nil
}

func mergeBase(ctx context.Context, r Runner, a, b string) (string, error) {
	out, err := r.Output(ctx, "git", "merge-base", a, b)
	if err != nil {
		return "", fmt.Errorf("merge base of %s and %s: %w", a, b, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// squashLandedChain finds the squash-landed branches of a chain ordered bottom
// to tip. Each branch is measured from the last landed one below it, because a
// pull request merged after its lower neighbour contributes only its own
// changes. A branch that landed whole takes the branches it contains with it.
func squashLandedChain(ctx context.Context, r Runner, trunk Trunk, chain []string) ([]Landing, []ExtendedPR) {
	tips := make([]string, len(chain))
	landed := make([]bool, len(chain))
	extends := make([]int, len(chain))
	below := "" // tip of the last landed branch
	for i, branch := range chain {
		tip, err := RevParse(ctx, r, "refs/heads/"+branch)
		if err != nil {
			continue
		}
		tips[i] = tip
		// A branch that cannot be examined is kept, like any that has not
		// landed.
		v, err := SquashLanded(ctx, r, trunk, branch, squashBase(ctx, r, trunk, below, tip), tip)
		if err != nil {
			continue
		}
		extends[i] = v.ExtendsPR
		if !v.Landed {
			continue
		}
		landed[i], below = true, tip
		for j := range i {
			if landed[j] || tips[j] == "" {
				continue
			}
			// A lower branch that gained commits since is not contained.
			if in, err := IsAncestor(ctx, r, tips[j], tip); err == nil && in {
				landed[j] = true
			}
		}
	}

	var landings []Landing
	var extended []ExtendedPR
	for i, branch := range chain {
		switch {
		case landed[i]:
			landings = append(landings, Landing{Branch: branch, Tip: tips[i], Squashed: true})
		case extends[i] > 0:
			extended = append(extended, ExtendedPR{Branch: branch, PR: extends[i]})
		}
	}
	return landings, extended
}

// squashBase is where tip's own changes start given the landed branch tip
// below it: the point the two share, or "" (the merge base with trunk) when
// there is none or tip has since been rebased past it.
func squashBase(ctx context.Context, r Runner, trunk Trunk, below, tip string) string {
	if below == "" {
		return ""
	}
	shared, err := mergeBase(ctx, r, below, tip)
	if err != nil {
		return ""
	}
	if on, err := IsAncestor(ctx, r, shared, trunk.Ref()); err != nil || on {
		return ""
	}
	return shared
}

// SquashLandedBranches finds the local branches whose work was squashed onto
// trunk. merged names the branches already known to have landed by ancestry,
// which are skipped. Stacks are walked bottom to tip; every other branch
// stands alone.
func SquashLandedBranches(ctx context.Context, r Runner, trunk Trunk, merged []string,
) ([]Landing, []ExtendedPR, error) {
	locals, err := ListLocalBranches(ctx, r)
	if err != nil {
		return nil, nil, err
	}
	locals = slices.DeleteFunc(locals, func(b string) bool {
		return b == trunk.Branch || slices.Contains(merged, b)
	})
	stacks, err := ListStacks(ctx, r)
	if err != nil {
		return nil, nil, err
	}

	var chains [][]string
	seen := map[string]bool{}
	add := func(names ...string) {
		var chain []string
		for _, b := range names {
			if !seen[b] && slices.Contains(locals, b) {
				seen[b] = true
				chain = append(chain, b)
			}
		}
		if len(chain) > 0 {
			chains = append(chains, chain)
		}
	}
	for _, s := range stacks {
		names := make([]string, len(s.Layers))
		for i, l := range s.Layers {
			names[i] = l.Branch
		}
		add(names...)
	}
	for _, b := range locals {
		add(b)
	}

	var landings []Landing
	var extended []ExtendedPR
	for _, chain := range chains {
		l, e := squashLandedChain(ctx, r, trunk, chain)
		landings = append(landings, l...)
		extended = append(extended, e...)
	}
	return landings, extended, nil
}

// SquashLandedRemoteBranches lists remote's branches with no local counterpart
// whose combined patch is on trunk. Only the local check applies: these may be
// someone else's branches, so a name match on GitHub is not enough. Names are
// returned without the remote/ prefix.
func SquashLandedRemoteBranches(ctx context.Context, r Runner, remote string, trunk Trunk) ([]string, error) {
	locals, err := ListLocalBranches(ctx, r)
	if err != nil {
		return nil, err
	}
	prefix := "refs/remotes/" + remote + "/"
	out, err := r.Output(ctx, "git", "for-each-ref", "--format=%(refname)",
		"--no-merged="+trunk.Ref(), prefix)
	if err != nil {
		return nil, fmt.Errorf("list %s branches: %w", remote, err)
	}
	var landed []string
	for line := range strings.Lines(string(out)) {
		ref := strings.TrimSpace(line)
		name, ok := strings.CutPrefix(ref, prefix)
		if !ok || name == "HEAD" || name == trunk.Branch || slices.Contains(locals, name) {
			continue
		}
		base, err := mergeBase(ctx, r, trunk.Ref(), ref)
		if err != nil {
			continue // unrelated history
		}
		if ok, _, err := patchOnTrunk(ctx, r, trunk, base, ref); err == nil && ok {
			landed = append(landed, name)
		}
	}
	return landed, nil
}
