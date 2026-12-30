// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package git

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Layer is one branch in a stack, ordered bottom (nearest trunk) to tip.
type Layer struct {
	Branch string
	PR     int // 0 if none
	// TitleSHA is the commit chosen for the PR title and body, or
	// SummaryTitleSHA for all of them; empty if unset.
	TitleSHA  string
	TitleHint string // cached subject for status/viz; may be stale
}

// Stack is a linear chain of layers with a stable id.
type Stack struct {
	ID     string
	Layers []Layer // index 0 = bottom
}

// IndexOf returns the index of branch in the stack, or -1.
func (s Stack) IndexOf(branch string) int {
	return slices.IndexFunc(s.Layers, func(l Layer) bool { return l.Branch == branch })
}

// Tip is the topmost layer branch name.
func (s Stack) Tip() string {
	if len(s.Layers) == 0 {
		return ""
	}
	return s.Layers[len(s.Layers)-1].Branch
}

// Bottom is the first layer branch name.
func (s Stack) Bottom() string {
	if len(s.Layers) == 0 {
		return ""
	}
	return s.Layers[0].Branch
}

// ErrNotInStack reports a branch with no stack lineage recorded. Callers
// branch on it with errors.Is — to fall back to discovery, or to tell the
// user to run `dotty git start`.
var ErrNotInStack = errors.New("not in a stack")

// LoadStack reads stack id for branch and returns the full stack, or an error
// wrapping ErrNotInStack if the branch is not part of a stack.
func LoadStack(ctx context.Context, r Runner, branch string) (Stack, error) {
	id, err := configGet(ctx, r, branchStackKey(branch))
	if err != nil {
		return Stack{}, fmt.Errorf("read stack lineage for %s: %w", branch, err)
	}
	if id == "" {
		return Stack{}, fmt.Errorf("branch %q is %w (use `dotty git start`)", branch, ErrNotInStack)
	}
	return loadStackByID(ctx, r, id)
}

// LoadStackForHEAD loads the stack containing the current branch.
func LoadStackForHEAD(ctx context.Context, r Runner) (Stack, error) {
	b, err := CurrentBranch(ctx, r)
	if err != nil {
		return Stack{}, err
	}
	return LoadStack(ctx, r, b)
}

func loadStackByID(ctx context.Context, r Runner, id string) (Stack, error) {
	raw, err := configGet(ctx, r, stackLayersKey(id))
	if err != nil {
		return Stack{}, fmt.Errorf("read layers for stack %s: %w", id, err)
	}
	if raw == "" {
		return Stack{}, fmt.Errorf("stack %s has no layers: %w", id, ErrNotInStack)
	}
	names := splitCSV(raw)
	s := Stack{ID: id, Layers: make([]Layer, 0, len(names))}
	for _, name := range names {
		l := Layer{Branch: name}
		if pr, err := configGet(ctx, r, branchPRKey(name)); err == nil && pr != "" {
			if n, err := strconv.Atoi(pr); err == nil {
				l.PR = n
			}
		}
		if sha, err := configGet(ctx, r, branchTitleSHAKey(name)); err == nil {
			l.TitleSHA = sha
		}
		if hint, err := configGet(ctx, r, branchTitleHintKey(name)); err == nil {
			l.TitleHint = hint
		}
		s.Layers = append(s.Layers, l)
	}
	return s, nil
}

// Start creates a new branch from trunk and registers it as a one-layer stack.
func Start(ctx context.Context, r Runner, trunk Trunk, branch string) (Stack, error) {
	if branch == "" {
		return Stack{}, errors.New("branch name is required")
	}
	if err := ensureBranchName(branch); err != nil {
		return Stack{}, err
	}
	// A failed fetch is tolerated (offline) as long as the trunk ref still
	// resolves locally.
	if err := FetchTrunk(ctx, r, trunk); err != nil {
		if _, e := RevParse(ctx, r, trunk.Ref()); e != nil {
			return Stack{}, fmt.Errorf("fetch %s: %w", trunk.Ref(), err)
		}
	}
	// Lineage left behind by a deleted branch of the same name would hand this
	// one its old pull request, so a failure to clear it is fatal.
	if _, err := PruneStaleLineage(ctx, r, branch); err != nil {
		return Stack{}, err
	}
	if err := r.Run(ctx, "git", "checkout", "-b", branch, trunk.Ref()); err != nil {
		return Stack{}, fmt.Errorf("create branch %s from %s: %w", branch, trunk.Ref(), err)
	}
	// Track origin/<branch> from birth so a bare `git push` / `git pull`
	// targets the push remote before the first push creates it. A repo with
	// no origin (nothing to push to yet) just skips this.
	if remote, rerr := PushRemote(ctx, r); rerr == nil {
		if err := SetUpstream(ctx, r, remote, branch); err != nil {
			return Stack{}, err
		}
	}
	id, err := newStackID()
	if err != nil {
		return Stack{}, err
	}
	s := Stack{ID: id, Layers: []Layer{{Branch: branch}}}
	if err := saveStack(ctx, r, s); err != nil {
		return Stack{}, err
	}
	return s, nil
}

// AdoptBranch registers an existing branch that has no recorded lineage as a
// new single-layer stack, so single-branch workflows can use stack commands
// (propose, sync) without having started the branch via `dotty git start`.
func AdoptBranch(ctx context.Context, r Runner, branch string) (Stack, error) {
	if branch == "" {
		return Stack{}, errors.New("branch name is required")
	}
	if err := ensureBranchName(branch); err != nil {
		return Stack{}, err
	}
	id, err := newStackID()
	if err != nil {
		return Stack{}, err
	}
	s := Stack{ID: id, Layers: []Layer{{Branch: branch}}}
	if err := saveStack(ctx, r, s); err != nil {
		return Stack{}, err
	}
	return s, nil
}

// Append creates a child branch from HEAD and adds it as the new tip of the
// stack that contains the current branch.
func Append(ctx context.Context, r Runner, child string) (Stack, error) {
	if child == "" {
		return Stack{}, errors.New("branch name is required")
	}
	if err := ensureBranchName(child); err != nil {
		return Stack{}, err
	}
	cur, err := CurrentBranch(ctx, r)
	if err != nil {
		return Stack{}, err
	}
	// As in Start: a deleted branch's lineage must not pass to its namesake.
	// The stack loads afterwards because the dead branch may be one of its
	// layers.
	if _, err := PruneStaleLineage(ctx, r, child); err != nil {
		return Stack{}, err
	}
	s, err := LoadStack(ctx, r, cur)
	if err != nil {
		return Stack{}, err
	}
	if s.IndexOf(child) >= 0 {
		return Stack{}, fmt.Errorf("branch %q is already in this stack", child)
	}
	// Current must be the tip to append (keep lineage linear and simple).
	if cur != s.Tip() {
		return Stack{}, fmt.Errorf("check out the stack tip %q before appending (or use `dotty git up`)", s.Tip())
	}
	if err := r.Run(ctx, "git", "checkout", "-b", child); err != nil {
		return Stack{}, fmt.Errorf("create branch %s: %w", child, err)
	}
	// Track origin/<child> from birth so a bare `git push` / `git pull`
	// targets the push remote before the first push creates it. A repo with
	// no origin (nothing to push to yet) just skips this.
	if remote, rerr := PushRemote(ctx, r); rerr == nil {
		if err := SetUpstream(ctx, r, remote, child); err != nil {
			return Stack{}, err
		}
	}
	s.Layers = append(s.Layers, Layer{Branch: child})
	if err := saveStack(ctx, r, s); err != nil {
		return Stack{}, err
	}
	return s, nil
}

// SaveStack writes the full stack metadata to local git config.
func SaveStack(ctx context.Context, r Runner, s Stack) error {
	return saveStack(ctx, r, s)
}

func saveStack(ctx context.Context, r Runner, s Stack) error {
	if s.ID == "" {
		return errors.New("stack id is empty")
	}
	names := make([]string, len(s.Layers))
	for i, l := range s.Layers {
		names[i] = l.Branch
		if err := configSet(ctx, r, branchStackKey(l.Branch), s.ID); err != nil {
			return err
		}
		if l.PR > 0 {
			if err := configSet(ctx, r, branchPRKey(l.Branch), strconv.Itoa(l.PR)); err != nil {
				return err
			}
		}
		if l.TitleSHA != "" {
			if err := configSet(ctx, r, branchTitleSHAKey(l.Branch), l.TitleSHA); err != nil {
				return err
			}
		}
		if l.TitleHint != "" {
			if err := configSet(ctx, r, branchTitleHintKey(l.Branch), l.TitleHint); err != nil {
				return err
			}
		}
	}
	return configSet(ctx, r, stackLayersKey(s.ID), strings.Join(names, ","))
}

// RemoveLandedLayer is RemoveLayer for a branch whose work reached trunk: it
// first records on the layer above where that layer's own commits start. A
// squash leaves the landed commits themselves off trunk, so a plain rebase of
// the layer above would replay them and conflict with their own result.
func RemoveLandedLayer(ctx context.Context, r Runner, s Stack, branch string) (Stack, error) {
	if i := s.IndexOf(branch); i >= 0 && i+1 < len(s.Layers) {
		if tip, err := RevParse(ctx, r, branch); err == nil {
			if err := RecordLayerBase(ctx, r, s.Layers[i+1].Branch, tip); err != nil {
				return s, err
			}
		}
	}
	return RemoveLayer(ctx, r, s, branch)
}

// RecordLayerBase notes where branch's own commits start, given the tip of the
// layer it was cut from, for RebaseOnto to replay only those. Call it before
// that layer is rewritten or removed. The recorded commit is the point the two
// share, so it holds for a layer cut before the one below gained commits. A
// base already recorded further up the branch is kept.
func RecordLayerBase(ctx context.Context, r Runner, branch, below string) error {
	shared, err := mergeBase(ctx, r, below, branch)
	if err != nil {
		return nil // unrelated history: nothing useful to record
	}
	if old, ok := layerBase(ctx, r, branch); ok {
		if further, err := IsAncestor(ctx, r, shared, old); err == nil && further {
			return nil
		}
	}
	if err := configSet(ctx, r, branchBaseKey(branch), shared); err != nil {
		return fmt.Errorf("record base of %s: %w", branch, err)
	}
	return nil
}

// layerBase returns the recorded start of branch's own commits. One that is no
// longer an ancestor of branch is left over from before a rebase and does not
// count.
func layerBase(ctx context.Context, r Runner, branch string) (string, bool) {
	base, err := configGet(ctx, r, branchBaseKey(branch))
	if err != nil || base == "" {
		return "", false
	}
	in, err := IsAncestor(ctx, r, base, branch)
	return base, err == nil && in
}

// RemoveLayer drops a branch from the stack metadata.
func RemoveLayer(ctx context.Context, r Runner, s Stack, branch string) (Stack, error) {
	idx := s.IndexOf(branch)
	if idx < 0 {
		return s, nil
	}
	s.Layers = slices.Delete(s.Layers, idx, idx+1)
	configUnset(ctx, r, branchStackKey(branch))
	configUnset(ctx, r, branchPRKey(branch))
	configUnset(ctx, r, branchTitleSHAKey(branch))
	configUnset(ctx, r, branchTitleHintKey(branch))
	configUnset(ctx, r, branchBaseKey(branch))
	if len(s.Layers) == 0 {
		configUnset(ctx, r, stackLayersKey(s.ID))
		return Stack{}, nil
	}
	if err := saveStack(ctx, r, s); err != nil {
		return Stack{}, err
	}
	return s, nil
}

// PruneStaleLineage forgets branches that no longer exist locally: their
// dotty.branch.<b> sections go, they leave every stack that lists them, and a
// stack left with no layers goes too. Naming branches in only limits the prune
// to those. Branches that still exist are never touched. It returns the
// branches it cleared, sorted.
func PruneStaleLineage(ctx context.Context, r Runner, only ...string) ([]string, error) {
	lin, err := readLineage(ctx, r)
	if err != nil {
		return nil, err
	}
	existing, err := ListLocalBranches(ctx, r)
	if err != nil {
		return nil, err
	}
	stale := func(b string) bool {
		return !slices.Contains(existing, b) && (len(only) == 0 || slices.Contains(only, b))
	}

	cleared := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(lin.stacks)) {
		layers := lin.stacks[id]
		kept := slices.DeleteFunc(slices.Clone(layers), stale)
		if len(kept) == len(layers) {
			continue
		}
		for _, b := range layers {
			if stale(b) {
				cleared[b] = true
			}
		}
		if len(kept) == 0 {
			err = configRemoveSection(ctx, r, "dotty.stack."+id)
		} else {
			err = configSet(ctx, r, stackLayersKey(id), strings.Join(kept, ","))
		}
		if err != nil {
			return nil, fmt.Errorf("drop deleted branches from stack %s: %w", id, err)
		}
	}
	for _, b := range slices.Sorted(maps.Keys(lin.branches)) {
		if !stale(b) {
			continue
		}
		if err := configRemoveSection(ctx, r, "dotty.branch."+b); err != nil {
			return nil, fmt.Errorf("clear lineage of deleted branch %s: %w", b, err)
		}
		cleared[b] = true
	}
	return slices.Sorted(maps.Keys(cleared)), nil
}

// lineage is every stack record in local git config: the layers of each stack
// by id, and the branches that have a section of their own.
type lineage struct {
	stacks   map[string][]string
	branches map[string]bool
}

// readLineage reads all recorded lineage in one query. Keys are NUL-separated
// from each other and newline-separated from their values, so no branch name
// can be misread. The pattern requires a subsection, which leaves settings
// such as dotty.stack.cleanup out.
func readLineage(ctx context.Context, r Runner) (lineage, error) {
	lin := lineage{stacks: map[string][]string{}, branches: map[string]bool{}}
	out, err := r.Output(ctx, "git", "config", "--local", "-z",
		"--get-regexp", `^dotty\.(stack|branch)\..+\..+$`)
	if err != nil {
		// git config --get-regexp exits 1 when nothing matches.
		if exitCode(err) == 1 {
			return lin, nil
		}
		return lin, fmt.Errorf("read stack lineage: %w", err)
	}
	for rec := range strings.SplitSeq(string(out), "\x00") {
		key, value, _ := strings.Cut(rec, "\n")
		if rest, ok := strings.CutPrefix(key, "dotty.stack."); ok {
			if id, ok := strings.CutSuffix(rest, ".layers"); ok {
				lin.stacks[id] = splitCSV(value)
			}
			continue
		}
		// The variable name holds no dots; the branch name may.
		if rest, ok := strings.CutPrefix(key, "dotty.branch."); ok {
			if i := strings.LastIndexByte(rest, '.'); i > 0 {
				lin.branches[rest[:i]] = true
			}
		}
	}
	return lin, nil
}

// Checkout moves HEAD to branch.
func Checkout(ctx context.Context, r Runner, branch string) error {
	if err := r.Run(ctx, "git", "checkout", branch); err != nil {
		return fmt.Errorf("checkout %s: %w", branch, err)
	}
	return nil
}

// Up moves num layers toward the tip from current branch.
func Up(ctx context.Context, r Runner, num int) (string, error) {
	return move(ctx, r, max(num, 1))
}

// Down moves num layers toward the trunk from current branch.
func Down(ctx context.Context, r Runner, num int) (string, error) {
	return move(ctx, r, -max(num, 1))
}

// move checks out the layer delta positions from the current branch,
// clamped to the stack bounds.
func move(ctx context.Context, r Runner, delta int) (string, error) {
	cur, err := CurrentBranch(ctx, r)
	if err != nil {
		return "", err
	}
	s, err := LoadStack(ctx, r, cur)
	if err != nil {
		return "", err
	}
	i := s.IndexOf(cur)
	if i < 0 {
		return "", fmt.Errorf("current branch %q is %w", cur, ErrNotInStack)
	}
	i = min(max(i+delta, 0), len(s.Layers)-1)
	dest := s.Layers[i].Branch
	return dest, Checkout(ctx, r, dest)
}

func branchStackKey(branch string) string     { return "dotty.branch." + branch + ".stack" }
func branchPRKey(branch string) string        { return "dotty.branch." + branch + ".pr" }
func branchTitleSHAKey(branch string) string  { return "dotty.branch." + branch + ".titlesha" }
func branchTitleHintKey(branch string) string { return "dotty.branch." + branch + ".titlehint" }
func branchBaseKey(branch string) string      { return "dotty.branch." + branch + ".base" }
func stackLayersKey(id string) string         { return "dotty.stack." + id + ".layers" }

// configGet reads a --local config value. An unset key is not an error: it
// yields "" (--default "" keeps git's exit status zero for the unset case, so
// a non-nil error is always a genuine git failure).
func configGet(ctx context.Context, r Runner, key string) (string, error) {
	out, err := r.Output(ctx, "git", "config", "--local", "--default", "", "--get", key)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func configSet(ctx context.Context, r Runner, key, value string) error {
	return r.Run(ctx, "git", "config", "--local", key, value)
}

// configUnset removes a key, ignoring failure when it is already missing.
func configUnset(ctx context.Context, r Runner, key string) {
	_ = r.Run(ctx, "git", "config", "--local", "--unset", key)
}

// configRemoveSection removes a whole section, such as dotty.branch.feat-1.
func configRemoveSection(ctx context.Context, r Runner, section string) error {
	return r.Run(ctx, "git", "config", "--local", "--remove-section", section)
}

func newStackID() (string, error) {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func splitCSV(s string) []string {
	var out []string
	for p := range strings.SplitSeq(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func ensureBranchName(name string) error {
	if strings.ContainsAny(name, " \t\n~^:?*[\\") {
		return fmt.Errorf("invalid branch name %q", name)
	}
	if name == "main" || name == "master" || name == "HEAD" {
		return fmt.Errorf("refusing to use %q as a stack branch", name)
	}
	return nil
}
