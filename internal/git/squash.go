// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package git

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// SquashLayers rewrites each layer named in keep as a single commit and moves
// the layers above onto the result, so the stack stays one chain. keep maps a
// branch to the commits, oldest first, whose messages the new commit combines;
// every change in the layer is kept whatever keep leaves out.
//
// No layer's content changes, so moving the upper layers cannot conflict. A
// layer that no longer contained the one below it needed a rebase before the
// squash and still does: it stays where it is.
//
// It returns the stack, with squashed layers nominating their new commit, and
// the branches it rewrote, bottom-most first; nothing is saved or pushed. The
// worktree must be clean. On failure every branch is put back and HEAD returns
// to the branch it started on.
func SquashLayers(ctx context.Context, r Runner, s Stack, trunk Trunk, keep map[string][]Commit,
) (Stack, []string, error) {
	cur, err := CurrentBranch(ctx, r)
	if err != nil {
		return s, nil, err
	}
	orig := make([]string, len(s.Layers))
	for i, l := range s.Layers {
		if orig[i], err = RevParse(ctx, r, "refs/heads/"+l.Branch); err != nil {
			return s, nil, err
		}
	}

	out := Stack{ID: s.ID, Layers: slices.Clone(s.Layers)}
	tips := slices.Clone(orig)
	var rewritten []string
	for i := range out.Layers {
		moved, err := squashLayer(ctx, r, out, i, trunk, orig, tips, keep[out.Layers[i].Branch])
		if err != nil {
			return s, nil, errors.Join(err, restoreLayers(ctx, r, s, orig, cur))
		}
		if moved {
			rewritten = append(rewritten, out.Layers[i].Branch)
		}
	}
	if err := Checkout(ctx, r, cur); err != nil {
		return s, nil, errors.Join(err, restoreLayers(ctx, r, s, orig, cur))
	}
	return out, rewritten, nil
}

// squashLayer brings layer i up to date with the layers below it, already
// done, and squashes it when keep names commits. It updates tips[i] and the
// layer's nominated commit, and reports whether the branch was rewritten.
func squashLayer(ctx context.Context, r Runner, s Stack, i int, trunk Trunk,
	orig, tips []string, keep []Commit,
) (bool, error) {
	layer := &s.Layers[i]
	var oldParent, newParent string
	if i > 0 {
		oldParent, newParent = orig[i-1], tips[i-1]
	} else {
		fork, err := mergeBase(ctx, r, trunk.Ref(), orig[i])
		if err != nil {
			return false, err
		}
		oldParent, newParent = fork, fork
	}
	if len(keep) == 0 && oldParent == newParent {
		return false, nil
	}

	stacked, err := IsAncestor(ctx, r, oldParent, orig[i])
	if err != nil {
		return false, err
	}
	if !stacked {
		if len(keep) > 0 {
			return false, fmt.Errorf("%s does not contain the layer below it; run `dotty git sync` first", layer.Branch)
		}
		return false, RecordLayerBase(ctx, r, layer.Branch, oldParent)
	}

	if len(keep) > 0 {
		if err := squashOnto(ctx, r, layer.Branch, newParent, keep); err != nil {
			return false, err
		}
	} else if err := r.RunInteractive(ctx, "git", "rebase", "--onto", newParent, oldParent, layer.Branch); err != nil {
		return false, fmt.Errorf("move %s onto its squashed parent: %w", layer.Branch, err)
	}
	if tips[i], err = RevParse(ctx, r, "refs/heads/"+layer.Branch); err != nil {
		return false, err
	}
	if len(keep) > 0 {
		layer.TitleSHA, layer.TitleHint = tips[i], PrimaryCommit(keep).Subject
	}
	return true, nil
}

// squashOnto replaces branch's commits with one on top of parent, whose tree
// must equal that of the commit the branch sits on now. The commit keeps the
// author of the primary commit in keep and is made interactively so the
// signing program can prompt for the hardware key.
func squashOnto(ctx context.Context, r Runner, branch, parent string, keep []Commit) error {
	primary := PrimaryCommit(keep)
	out, err := r.Output(ctx, "git", "log", "-1", "--format=%an <%ae>%n%aI", primary.SHA)
	if err != nil {
		return fmt.Errorf("read author of %s: %w", primary.SHA, err)
	}
	author, date, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	path, cleanup, err := writeTempMessage(SquashMessage(keep))
	if err != nil {
		return err
	}
	defer cleanup()

	if err := Checkout(ctx, r, branch); err != nil {
		return err
	}
	if err := r.Run(ctx, "git", "reset", "--soft", parent); err != nil {
		return fmt.Errorf("reset %s to %s: %w", branch, parent, err)
	}
	// Whitespace cleanup keeps body lines that start with "#".
	if err := r.RunInteractive(ctx, "git", "commit", "--allow-empty", "--cleanup=whitespace",
		"--author", author, "--date", date, "-F", path); err != nil {
		return fmt.Errorf("squash commit for %s: %w", branch, err)
	}
	return nil
}

// restoreLayers puts every branch of s back on its original tip and checks out
// cur. It runs even when ctx was cancelled, since an interrupt at the signing
// prompt is a likely way to get here.
func restoreLayers(ctx context.Context, r Runner, s Stack, orig []string, cur string) error {
	ctx = context.WithoutCancel(ctx)
	// Fails harmlessly unless a rebase was cut short.
	_, _ = r.Output(ctx, "git", "rebase", "--abort")
	head, _ := CurrentBranch(ctx, r)
	var errs []error
	for i, l := range s.Layers {
		var err error
		if l.Branch == head {
			// The index already holds the original content; only the branch
			// moved.
			err = r.Run(ctx, "git", "reset", "--soft", orig[i])
		} else {
			err = r.Run(ctx, "git", "update-ref", "refs/heads/"+l.Branch, orig[i])
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("restore %s to %s: %w", l.Branch, orig[i], err))
		}
	}
	if err := Checkout(ctx, r, cur); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
