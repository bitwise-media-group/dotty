## dotty git propose

Open or update trunk-based PRs for the stack.

### Synopsis

Push stack branches and open pull requests against upstream/main
(or origin/main). Default: layers from the trunk through the current branch.
With --all, propose every layer in the stack.

A branch without stack lineage works too: propose adopts it first — as a
discovered chain when the local branch topology makes one obvious, otherwise
as a new single-layer stack.

Before anything is pushed the stack is reconciled with the remote: any layer
whose PR has already landed is dropped, its local and origin branches deleted
— `dotty git done`'s cleanup, scoped to this stack and without leaving
your branch. Keep the branches with `git config set dotty.stack.cleanup false`.

Every layer that remains must then be up to date with trunk
(fast-forwardable) and with the layers below it; if the stack has diverged or
a lower layer gained commits, you are prompted to rebase + resign, as
`dotty git sync` does.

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
continues. --auto-merge=comment instead posts a `/auto-merge` comment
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
default via git configuration: `git config set dotty.propose.browse true`
(and dotty.propose.copy, dotty.propose.auto-merge, dotty.propose.draft,
dotty.propose.squash).

```
dotty git propose [--all] [--auto-merge=merge|rebase|squash|comment] [--browse] [--copy] [--draft] [--squash] [flags]
```

### Examples

```
  dotty git propose
  dotty git propose --all
  dotty git propose --auto-merge=rebase
  dotty git propose --auto-merge=comment
  dotty git propose --squash --auto-merge=comment
  dotty git propose --draft
  dotty git propose --browse --copy
```

### Options

```
      --all[=true|false]      propose every layer in the stack, not only through the current branch
      --auto-merge mode       auto-merge each proposed pull request with the given method (merge, rebase, or squash); mode comment posts a /auto-merge comment for a merge bot instead
      --browse[=true|false]   open each proposed pull request in the browser
      --copy[=true|false]     copy the proposed pull request URL(s) to the clipboard
      --draft[=true|false]    open each pull request as a draft; proposing again without it readies them
  -h, --help[=true|false]     help for propose
      --squash[=true|false]   squash each proposed layer into one commit first, choosing which messages to keep; implied by --auto-merge=squash
```

### Options inherited from parent commands

```
      --profile string   profile to operate on (defaults to the active profile)
```

### SEE ALSO

* [dotty git](dotty_git.md)	 - Git helpers built on dotty's commit signing.

