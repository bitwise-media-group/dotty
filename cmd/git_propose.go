// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bitwise-media-group/dotty/internal/cli"
	"github.com/bitwise-media-group/dotty/internal/git"
	"github.com/bitwise-media-group/dotty/internal/tui"
)

var gitProposeFlags struct {
	All       bool
	AutoMerge autoMergeMode
	Browse    bool
	Copy      bool
	Draft     bool
	Squash    bool
}

// autoMergeMode is the --auto-merge value: a GitHub merge method ("merge",
// "rebase", "squash") for the native auto-merge feature, or "comment" for
// repositories where a merge bot watches for /auto-merge comments instead.
// The zero value means auto-merge was not requested. It implements
// pflag.Value; git-config defaults (dotty.propose.auto-merge) reach Set as
// the raw stored string, so Set is the single validation point.
type autoMergeMode string

const (
	autoMergeOff     autoMergeMode = ""
	autoMergeComment autoMergeMode = "comment"
	autoMergeSquash  autoMergeMode = "squash"
)

// mergeMethod returns the gh merge method to enable, or "" when auto-merge is
// off or requested via comment.
func (m autoMergeMode) mergeMethod() string {
	if m == autoMergeOff || m == autoMergeComment {
		return ""
	}
	return string(m)
}

func (m *autoMergeMode) String() string { return string(*m) }

func (m *autoMergeMode) Type() string { return "mode" }

func (m *autoMergeMode) Set(v string) error {
	switch v := strings.ToLower(v); v {
	case "merge", "rebase", "squash", "comment":
		*m = autoMergeMode(v)
	default:
		return fmt.Errorf("invalid auto-merge mode %q: must be merge, rebase, squash, or comment", v)
	}
	return nil
}

var gitProposeCmd = &cobra.Command{
	Use:   "propose [--all] [--auto-merge=merge|rebase|squash|comment] [--browse] [--copy] [--draft] [--squash]",
	Short: "Open or update trunk-based PRs for the stack.",
	Long: `Push stack branches and open pull requests against upstream/main
(or origin/main). Default: layers from the trunk through the current branch.
With --all, propose every layer in the stack.

A branch without stack lineage works too: propose adopts it first — as a
discovered chain when the local branch topology makes one obvious, otherwise
as a new single-layer stack.

Before anything is pushed the stack is reconciled with the remote: any layer
whose PR has already landed is dropped, its local and origin branches deleted
— ` + "`dotty git done`" + `'s cleanup, scoped to this stack and without leaving
your branch. Keep the branches with ` + "`git config set dotty.stack.cleanup false`" + `.

Every layer that remains must then be up to date with trunk
(fast-forwardable) and with the layers below it; if the stack has diverged or
a lower layer gained commits, you are prompted to rebase + resign, as
` + "`dotty git sync`" + ` does.

Each PR body includes a stack map with links. For multi-commit layers you pick
what supplies the title and description: a summary of all the commits, or one
of them. The summary takes its title from the most significant commit (the
first breaking change, else the first feat, else the first fix, else the
oldest) and its body from every commit body, oldest first, without trailers.

A stacked layer owns its PR's title and body: both are rewritten from its
commits on every run, so change a description by amending a commit, not by
editing the PR on GitHub. A layer whose PR dotty does not know about — opened
by hand, or before the branch joined a stack — adopts the open PR for that
branch instead of colliding with it, and that PR is dotty's from then on.

With --auto-merge=<merge|rebase|squash>, each proposed PR is flagged to merge
automatically with that method once its requirements pass. If the repository
has auto-merge switched off, or disallows the chosen method, propose warns and
continues. --auto-merge=comment instead posts a ` + "`/auto-merge`" + ` comment
on each PR, for repositories where a merge bot watches for it.

With --squash, each proposed layer that has several commits is squashed into
one before it is pushed. You choose which commit messages to keep; dropping a
message never drops its changes, and the message of a breaking change cannot be
dropped. The most significant commit kept supplies the title and author, the
other messages follow, and trailers are merged into one block. New commits are
signed as your git configuration says, layers above are moved onto the result,
and every rewritten branch is force-pushed with a lease. The worktree must be
clean. --squash works with any auto-merge mode and with --draft.

--auto-merge=squash implies --squash (pass --squash=false to leave the commits
alone). It flags only the lowest open layer, because squashing a higher one
would fold the layers below into it: propose again after each layer lands.
GitHub is given the layer's own message with the PR number added, whatever the
repository's default squash message is.

With --draft, each PR opens as a draft. Drafts cannot merge, so --draft and
--auto-merge are mutually exclusive and a configured auto-merge default is
ignored for the run. --draft applies when a PR is opened; an existing PR keeps
its draft state. Proposing again without --draft takes any draft PR out of
draft first, then applies auto-merge to it as usual.

With --browse, each proposed PR opens in your browser afterwards; with --copy,
the PR URLs (one per line) land on your clipboard. Make any of these the
default via git configuration: ` + "`git config set dotty.propose.browse true`" + `
(and dotty.propose.copy, dotty.propose.auto-merge, dotty.propose.draft,
dotty.propose.squash).`,
	Example: `  dotty git propose
  dotty git propose --all
  dotty git propose --auto-merge=rebase
  dotty git propose --auto-merge=comment
  dotty git propose --squash --auto-merge=comment
  dotty git propose --draft
  dotty git propose --browse --copy`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		ios := cli.System()
		r := newRunner(ios)
		ctx := cmd.Context()

		cur, err := git.CurrentBranch(ctx, r)
		if err != nil {
			return err
		}
		trunk, err := git.ResolveTrunk(ctx, r)
		if err != nil {
			return err
		}
		_ = git.FetchTrunk(ctx, r, trunk)

		s, err := git.LoadStack(ctx, r, cur)
		if errors.Is(err, git.ErrNotInStack) {
			s, err = adoptCurrentBranch(ctx, ios, r, trunk, cur)
		}
		if err != nil {
			return err
		}

		baseRemote, baseBranch, err := git.PRTarget(ctx, r)
		if err != nil {
			return err
		}
		prURL := git.PRURLBuilder(ctx, r, baseRemote)

		// The remote decides what is still worth proposing: a landed layer has
		// no commits left of its own, so it is dropped before the scope is
		// resolved rather than pushed and then rejected as empty.
		s, cur, err = pruneLandedLayers(ctx, ios, r, s, trunk, cur)
		if err != nil {
			return err
		}
		if len(s.Layers) == 0 {
			tui.Successf(ios, "Stack fully merged; nothing left to propose")
			return nil
		}

		through, err := git.ResolveProposeScope(s, cur, gitProposeFlags.All)
		if err != nil {
			return err
		}

		// A draft cannot merge, so --draft switches auto-merge off. Only a
		// configured default can reach here alongside it — the two flags are
		// mutually exclusive on the command line.
		autoMerge := gitProposeFlags.AutoMerge
		if gitProposeFlags.Draft && autoMerge != autoMergeOff {
			tui.Infof(ios, "Ignoring auto-merge (%s): draft pull requests do not merge", autoMerge)
			autoMerge = autoMergeOff
		}
		// Auto-merge support is repo-wide, so validate the chosen method once;
		// a repo that cannot honor it degrades to a warning, not a failure.
		if method := autoMerge.mergeMethod(); method != "" {
			err := git.CheckAutoMerge(ctx, r, baseRemote, method)
			switch {
			case errors.Is(err, git.ErrAutoMergeUnavailable):
				tui.Warnf(ios, "Auto-merge is not enabled for this repository; "+
					"enable it in the repository settings or use --auto-merge=comment")
				autoMerge = autoMergeOff
			case err != nil:
				tui.Warnf(ios, "Auto-merge unavailable: %v", err)
				autoMerge = autoMergeOff
			}
		}

		for i := range s.Layers {
			if s.Layers[i].TitleHint == "" {
				if subj, err := git.CommitSubject(ctx, r, s.Layers[i].Branch); err == nil {
					s.Layers[i].TitleHint = subj
				}
			}
		}

		rows := git.Status(ctx, r, s, trunk, cur)
		merged := git.MergeMap(rows)

		// PRs land by fast-forward, so every proposed layer must descend from
		// the trunk tip — and from the layer below it, which a mid-stack
		// commit breaks without any tip diverging from trunk. A stale or
		// diverged stack is rebased (and re-signed) first.
		scoped := rows[:through+1]
		if git.AnyDiverged(scoped) || git.AnyStale(ctx, r, scoped) {
			ok, cerr := tui.ConfirmDefault(ios,
				"Stack needs a rebase before proposing. Rebase + resign now?",
				"PRs must fast-forward onto "+trunk.Ref()+"; rewrites SHAs and re-signs with your hardware key.",
				true)
			if cerr != nil {
				if errors.Is(cerr, tui.ErrNotInteractive) {
					return errors.New("stack needs a rebase; run `dotty git sync --yes` first")
				}
				return cerr
			}
			if !ok {
				return errors.New("stack needs a rebase; PRs must be fast-forwardable (run `dotty git sync`)")
			}
			// rebaseResignStack returns HEAD to cur when it finishes.
			if err := rebaseResignStack(ctx, ios, r, s, trunk); err != nil {
				return err
			}
			rows = git.Status(ctx, r, s, trunk, cur)
			merged = git.MergeMap(rows)
		}

		// Asking for a GitHub squash asks for squashed layers too, unless
		// --squash=false says otherwise.
		squash := gitProposeFlags.Squash ||
			(autoMerge == autoMergeSquash && !cmd.Flags().Changed("squash"))
		if squash {
			ask := func(branch string, commits []git.Commit) ([]git.Commit, error) {
				return askMessagesToKeep(ios, branch, commits)
			}
			if s, err = squashLayers(ctx, ios, r, s, trunk, through, merged, ask); err != nil {
				return err
			}
		}

		var proposedURLs, unarmed []string
		armed := "" // the one layer flagged for a GitHub squash
		for i := 0; i <= through; i++ {
			layer := &s.Layers[i]
			if merged[layer.Branch] {
				tui.Infof(ios, "Skipping %s (already on trunk)", layer.Branch)
				continue
			}
			if err := git.PushBranch(ctx, r, layer.Branch); err != nil {
				return fmt.Errorf("push %s: %w", layer.Branch, err)
			}

			parent := git.ParentRevForLayer(s, i, trunk)
			commits, err := git.LayerCommits(ctx, r, parent, layer.Branch)
			if err != nil {
				return err
			}
			if len(commits) == 0 {
				return fmt.Errorf("layer %s has no commits of its own: commit something, "+
					"or run `dotty git sync` if its pull request has landed", layer.Branch)
			}

			chosen := commits[0]
			if len(commits) > 1 {
				value, err := tui.FuzzySelect(ios,
					fmt.Sprintf("PR title/body for %s", layer.Branch), titleOptions(commits))
				if err != nil {
					return err
				}
				chosen = titleChoice(commits, value)
			}

			layer.TitleSHA = chosen.SHA
			layer.TitleHint = chosen.Subject

			existingPR := layer.PR
			if existingPR == 0 {
				// A PR opened outside dotty — or before this branch joined a
				// stack — is invisible in local config, and GitHub refuses a
				// second one for the same head. Adopt it instead of colliding.
				found, ferr := git.FindOpenPR(ctx, r, baseRemote, layer.Branch, baseBranch)
				switch {
				case ferr != nil:
					tui.Warnf(ios, "Could not look for an existing PR on %s: %v", layer.Branch, ferr)
				case found > 0:
					tui.Infof(ios, "Adopted untracked PR#%d for %s", found, layer.Branch)
					existingPR = found
				}
			}

			stackMD := git.FormatStackMap(s, layer.Branch, prURL, merged)
			title := chosen.Subject
			body := git.BuildPRBody(s.ID, stackMD, chosen.Body)

			n, err := git.CreateOrUpdatePR(ctx, r, git.PROptions{
				Branch:     layer.Branch,
				ExistingPR: existingPR,
				Title:      title,
				Body:       body,
				BaseRemote: baseRemote,
				BaseBranch: baseBranch,
				Draft:      gitProposeFlags.Draft,
			})
			if err != nil {
				return err
			}
			layer.PR = n
			kind := "PR"
			if gitProposeFlags.Draft && existingPR == 0 {
				kind = "draft PR"
			}
			tui.Successf(ios, "Proposed %s → %s#%d (%s)", layer.Branch, kind, n, title)

			// Only a PR that already existed can be a draft to clear — one just
			// opened without --draft is ready already. This precedes auto-merge:
			// GitHub will not flag a draft to merge.
			if existingPR > 0 && !gitProposeFlags.Draft {
				switched, err := git.MarkPRReady(ctx, r, baseRemote, n)
				switch {
				case err != nil:
					tui.Warnf(ios, "Could not take PR#%d out of draft: %v", n, err)
				case switched:
					tui.Infof(ios, "PR#%d is out of draft and ready for review", n)
				}
			}

			if autoMerge == autoMergeComment {
				added, err := git.AddAutoMergeComment(ctx, r, baseRemote, n)
				switch {
				case err != nil:
					tui.Warnf(ios, "Could not comment /auto-merge on PR#%d: %v", n, err)
				case added:
					tui.Infof(ios, "Requested auto-merge on PR#%d via /auto-merge comment", n)
				}
			} else if autoMerge == autoMergeSquash && armed != "" {
				// Diffs are cumulative, so an upper PR squashed first would
				// fold every layer below it into one commit.
				unarmed = append(unarmed, layer.Branch)
			} else if method := autoMerge.mergeMethod(); method != "" {
				armed = layer.Branch
				already, err := git.EnableAutoMerge(ctx, r, baseRemote, n, git.AutoMergeOptions{
					Method:  method,
					Subject: fmt.Sprintf("%s (#%d)", title, n),
					Body:    chosen.Body,
				})
				switch {
				case err != nil:
					tui.Warnf(ios, "Could not set PR#%d to auto-merge: %v", n, err)
				case !already:
					tui.Infof(ios, "PR#%d will auto-merge (%s) once requirements pass", n, method)
				}
			}

			if u := prURL(n); u != "" {
				proposedURLs = append(proposedURLs, u)
			}
		}

		if len(unarmed) > 0 {
			tui.Infof(ios, "Not set to auto-merge: %s. A squash lands one layer at a time; "+
				"propose again once %s has landed", strings.Join(unarmed, ", "), armed)
		}

		if err := git.SaveStack(ctx, r, s); err != nil {
			return err
		}
		// Second pass: every stack map now knows every layer's PR number.
		if err := refreshOpenPRBodies(ctx, ios, r, s, trunk); err != nil {
			return err
		}

		if (gitProposeFlags.Browse || gitProposeFlags.Copy) && len(proposedURLs) == 0 {
			tui.Warnf(ios, "No PR URLs to open or copy")
			return nil
		}
		if gitProposeFlags.Copy {
			if err := cli.CopyToClipboard(ctx, strings.Join(proposedURLs, "\n")); err != nil {
				return err
			}
			tui.Infof(ios, "Copied %d PR URL(s) to the clipboard", len(proposedURLs))
		}
		if gitProposeFlags.Browse {
			for _, u := range proposedURLs {
				if err := git.OpenBrowser(u); err != nil {
					return err
				}
			}
		}
		return nil
	},
}

// squashLayers turns every multi-commit layer up to and including through into
// one commit and force-pushes what that rewrote. ask chooses the commits whose
// messages a layer keeps. Every question comes before the first change, so
// backing out of any of them leaves the repository as it was.
func squashLayers(ctx context.Context, ios cli.IOStreams, r *cli.ExecRunner,
	s git.Stack, trunk git.Trunk, through int, merged map[string]bool,
	ask func(branch string, commits []git.Commit) ([]git.Commit, error),
) (git.Stack, error) {
	multi := map[string][]git.Commit{}
	for i, l := range s.Layers[:through+1] {
		if merged[l.Branch] {
			continue
		}
		commits, err := git.LayerCommits(ctx, r, git.ParentRevForLayer(s, i, trunk), l.Branch)
		if err != nil {
			return s, err
		}
		if len(commits) > 1 {
			multi[l.Branch] = commits
		}
	}
	if len(multi) == 0 {
		return s, nil
	}
	clean, err := git.IsWorktreeClean(ctx, r)
	if err != nil {
		return s, err
	}
	if !clean {
		return s, errors.New("squashing rewrites commits; commit or stash your changes first")
	}

	keep := map[string][]git.Commit{}
	for _, l := range s.Layers[:through+1] {
		commits, ok := multi[l.Branch]
		if !ok {
			continue
		}
		if keep[l.Branch], err = ask(l.Branch, commits); err != nil {
			return s, err
		}
	}

	s, rewritten, err := git.SquashLayers(ctx, r, s, trunk, keep)
	if err != nil {
		return s, err
	}
	// Saved before pushing: the nominated commits exist either way.
	if err := git.SaveStack(ctx, r, s); err != nil {
		return s, err
	}
	for _, l := range s.Layers[:through+1] {
		if commits, ok := multi[l.Branch]; ok {
			tui.Successf(ios, "Squashed %d commits on %s: %s", len(commits), l.Branch, l.TitleHint)
		}
	}
	// start and append publish each branch, so origin holds the old commits
	// and refuses a plain push.
	for _, b := range rewritten {
		tui.Infof(ios, "Pushing %s", b)
		if err := git.ForcePushBranch(ctx, r, b); err != nil {
			return s, fmt.Errorf("push squashed %s: %w (the squash is done locally; "+
				"push it with `git push --force-with-lease origin %s`)", b, err, strings.Join(rewritten, " "))
		}
	}
	return s, nil
}

// askMessagesToKeep asks which commit messages go into a layer's squash,
// asking again when none are ticked.
func askMessagesToKeep(ios cli.IOStreams, branch string, commits []git.Commit) ([]git.Commit, error) {
	title := fmt.Sprintf("Squash %s: messages to keep (every change is kept)", branch)
	for {
		values, err := tui.MultiSelect(ios, title, squashOptions(commits))
		if err != nil {
			return nil, err
		}
		if len(values) > 0 {
			return keptCommits(commits, values), nil
		}
		tui.Warnf(ios, "Keep at least one message")
	}
}

// squashOptions lists a layer's commits, all ticked. A breaking change cannot
// be unticked.
func squashOptions(commits []git.Commit) []tui.Option {
	opts := make([]tui.Option, len(commits))
	for i, c := range commits {
		opts[i] = tui.Option{
			Label:    commitLabel(c),
			Value:    c.SHA,
			Selected: true,
			Locked:   git.MustKeepMessage(c),
		}
	}
	return opts
}

// keptCommits returns the commits whose SHAs are in values, in commit order.
func keptCommits(commits []git.Commit, values []string) []git.Commit {
	var kept []git.Commit
	for _, c := range commits {
		if slices.Contains(values, c.SHA) {
			kept = append(kept, c)
		}
	}
	return kept
}

// titleOptions lists what can supply a multi-commit layer's PR title and
// body: a summary of every commit, preselected, or any single one.
func titleOptions(commits []git.Commit) []tui.Option {
	opts := make([]tui.Option, 0, len(commits)+1)
	opts = append(opts, tui.Option{
		Label:    fmt.Sprintf("Summarise all %d commits", len(commits)),
		Value:    git.SummaryTitleSHA,
		Selected: true,
	})
	for _, c := range commits {
		opts = append(opts, tui.Option{Label: commitLabel(c), Value: c.SHA})
	}
	return opts
}

// titleChoice resolves a titleOptions value back to the text it stands for.
func titleChoice(commits []git.Commit, value string) git.Commit {
	if i := slices.IndexFunc(commits, func(c git.Commit) bool { return c.SHA == value }); i >= 0 {
		return commits[i]
	}
	return git.SummariseCommits(commits)
}

// commitLabel is a commit's picklist row.
func commitLabel(c git.Commit) string {
	return c.SHA[:min(len(c.SHA), 7)] + " " + c.Subject
}

// adoptCurrentBranch gives a branch with no recorded lineage a stack to
// propose from: an obvious local chain when discovery finds one, otherwise a
// new single-layer stack holding just this branch.
func adoptCurrentBranch(ctx context.Context, ios cli.IOStreams, r *cli.ExecRunner,
	trunk git.Trunk, branch string,
) (git.Stack, error) {
	if branch == trunk.Branch {
		return git.Stack{}, fmt.Errorf("refusing to propose trunk branch %q", branch)
	}
	s, ok, err := git.DiscoverStack(ctx, r, trunk, branch)
	if err != nil {
		return git.Stack{}, err
	}
	if ok {
		if err := git.SaveStack(ctx, r, s); err != nil {
			return git.Stack{}, fmt.Errorf("save discovered stack: %w", err)
		}
		tui.Infof(ios, "Discovered a stack of %d layers containing %s", len(s.Layers), branch)
		return s, nil
	}
	s, err = git.AdoptBranch(ctx, r, branch)
	if err != nil {
		return git.Stack{}, err
	}
	tui.Infof(ios, "Registered %s as a single-layer stack", branch)
	return s, nil
}

func init() {
	gitProposeCmd.Flags().BoolVar(&gitProposeFlags.All, "all", false,
		"propose every layer in the stack, not only through the current branch")
	gitProposeCmd.Flags().Var(&gitProposeFlags.AutoMerge, "auto-merge",
		"auto-merge each proposed pull request with the given method (merge, rebase, or squash); "+
			"mode comment posts a /auto-merge comment for a merge bot instead")
	gitProposeCmd.Flags().BoolVar(&gitProposeFlags.Browse, "browse", false,
		"open each proposed pull request in the browser")
	gitProposeCmd.Flags().BoolVar(&gitProposeFlags.Copy, "copy", false,
		"copy the proposed pull request URL(s) to the clipboard")
	gitProposeCmd.Flags().BoolVar(&gitProposeFlags.Draft, "draft", false,
		"open each pull request as a draft; proposing again without it readies them")
	gitProposeCmd.Flags().BoolVar(&gitProposeFlags.Squash, "squash", false,
		"squash each proposed layer into one commit first, choosing which messages to keep; "+
			"implied by --auto-merge=squash")
	// A draft cannot merge. Configured defaults never mark a flag as changed,
	// so this refuses the pair on the command line only — dotty.propose.draft
	// alongside dotty.propose.auto-merge is resolved in favour of the draft.
	gitProposeCmd.MarkFlagsMutuallyExclusive("draft", "auto-merge")
	gitCmd.AddCommand(gitProposeCmd)
}
