<!--
  Copyright 2026 Bitwise Media Group Ltd
  SPDX-License-Identifier: MIT
-->

# Signature-preserving stacks

Stacked work with **fork-only** remotes, **required signatures**, and a
**fast-forward merge strategy** — without rebase-on-land or Graphite.

## Model

Every stack PR targets **`upstream/main`** (or `origin/main` when there is no
upstream). Diffs are **cumulative** from trunk through that layer. The stack map
in each PR body is the navigation surface; GitHub base-branch chaining is not
used (parent branches cannot live on the org repo under fork-only).

```text
main
  \
   b1  ── PR → main   (layer 1 commits)
    \
     b2 ── PR → main   (layer 1+2 commits)
```

Landing is always a **fast-forward merge**: a ref move of `main` to the PR head,
so the signed commits land byte-for-byte. Merging a higher layer lands every
signed commit below it; lower PRs close when their tips become ancestors of
`main`. Stacks need no special support on the landing side — any fast-forward
mechanism works.

## Commands

```sh
dotty git start feat-api            # branch off trunk; new stack
# … commits (resign if they were agent-unsigned) …
dotty git append feat-ui            # child of tip
dotty git status                    # status of the stack vs trunk
dotty git propose                   # PRs for trunk..current
dotty git propose --all             # every layer
dotty git propose --squash          # one commit per layer first
dotty git sync                      # cleanup merged; refresh maps; rebase+resign if diverged

# If you never ran start/append but already have a local chain
# main ← feat-a ← feat-b (3+ nodes), `dotty git status` discovers it and
# writes lineage into git config. A lone branch off main is not a stack.

dotty git up [n]                    # toward tip
dotty git down [n]                  # toward trunk
dotty git switch                    # fuzzy pick a layer (alias: stack)
dotty git browse                    # open upstream (else origin) in a browser
dotty git resign main               # re-sign after agent work or post-rebase
```

### `start` and `append`

Reusing the name of a deleted branch starts clean: the old branch's stack
record, including its pull request number, is cleared first.

### `propose`

- Pushes to `origin` (fork).
- Opens/updates PRs against trunk on the base remote.
- Multi-commit layers: pick what supplies title + body. The default summarises
  all commits: the title of the most significant one (first breaking, else first
  `feat`, else first `fix`, else the oldest) over every commit body, without
  trailers.
- Body layout: stack map (dotty-owned markers) then `---` then commit body.

With `--squash`, each layer in scope that has several commits becomes one commit
before it is pushed. A checklist asks which commit messages to keep:

- Unticking a message drops only the message; its changes stay.
- Breaking changes cannot be unticked, so the major version bump is not lost.
- The most significant commit kept supplies the title and author. The others
  follow in the body, and trailers such as `Co-authored-by` are merged into one
  block.

Commits are signed as your git configuration says. Layers above are moved onto
the result, and every rewritten branch is pushed with `--force-with-lease`.
Backing out of the checklist, or a failed signature, leaves the stack as it was.

Default scope is **current layer down to trunk**. Mid-stack `propose` does not
open unfinished upper layers unless `--all`.

### `sync`

1. Fetch trunk and origin.
2. Layers already on trunk, squash-merged ones included: drop from lineage; by
   default **delete local + origin** branches
   (`git config dotty.stack.cleanup false` to keep them). A layer that gained
   commits after its PR merged is kept, with a warning.
3. If any open layer **diverged** from trunk: prompt, then rebase the whole open
   stack bottom→tip and **re-sign** each layer. Only each layer's own commits
   are replayed, so a squash-merged layer below does not conflict. Conflicts:
   `dotty git sync --continue` or `--abort`.
4. Refresh stack maps on open PRs (merged rows checked off / removed).

Silent rebase without resign is forbidden — unsigned tips cannot land under
`required_signatures`.

### `done`

Returns to trunk, deletes the branches that have landed (with their worktrees),
fast-forwards, and clears the stack records of branches that no longer exist.

A squash-merged branch counts as landed. It is recognised in one of two ways:

- its combined change matches a commit on trunk, which works offline;
- otherwise, GitHub has a merged PR from it that contained all of its commits.

A branch that gained commits after its PR merged is kept, with a warning. An
origin branch is kept when it holds commits the landed local branch does not.

## Land

Land stack PRs with a **true fast-forward**. GitHub's built-in merge methods
(merge commit, squash, rebase) all create new commits, which breaks the chain's
signatures — so the repository needs some fast-forward mechanism: a bot or
GitHub Action that moves `main` to the PR head, or a maintainer pushing the
fast-forward manually.

One implementation is the
[ff-merge GitHub Action](https://github.com/bitwise-media-group/ff-merge), where
you comment `/merge` on a ready PR or arm `/auto-merge` to land it when checks
pass.

A repository that lands by **squash merge** works too: `sync` and `done`
recognise a squash-merged layer and rebase only what is above it. GitHub signs
the squash commit, not you. To keep control of its message, use
`dotty git propose --auto-merge=squash`, which:

- squashes each layer locally first, as `--squash` does (`--squash=false` leaves
  the commits alone);
- arms only the lowest open layer, since squashing a higher one would fold the
  layers below into it — propose again after each layer lands;
- gives GitHub the layer's own message, whatever the repository's default is.

Whatever the mechanism, prefer the lowest ready layer for an incremental land,
or a higher layer to land the whole chain at once.

## With agent worktrees

1. `dotty git worktree add` / agent commits (unsigned).
2. `dotty git resign <trunk>` (or layer parent) before propose.
3. append/propose as above.
4. Once the layers land, `dotty git done` removes their worktrees along with the
   merged branches.

## Config

| Key                        | Default | Meaning                                            |
| -------------------------- | ------- | -------------------------------------------------- |
| `dotty.stack.cleanup`      | true    | Delete local+origin when a layer is on trunk       |
| `dotty.propose.squash`     | false   | Squash each layer into one commit before proposing |
| `dotty.propose.auto-merge` | unset   | `merge`, `rebase`, `squash`, or `comment`          |
