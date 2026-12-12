<!--
  Copyright 2026 Bitwise Media Group Ltd
  SPDX-License-Identifier: MIT
-->

# Coding agents & hardening

dotty scaffolds configuration for five terminal coding agents — **Claude
Code**, **Codex**, **OpenCode**, **Grok**, and **Pi** — plus the Antigravity and
OpenClaude CLIs — and can confine all of them behind one consistent security
policy. Pick agents in the wizard or with `--agents=claude-code,codex,…`; each
selection adds the agent's locked tool to the profile's packages and renders
its config into your repo under `home/.config/<agent>/`.

## What `--harden` does

Hardening mirrors one policy into every agent's native config:

- **An OS-level sandbox** (macOS Seatbelt) restricting writes to your
  repos, worktrees, and tool caches. Pi, which has none of its own, runs its
  shell commands through Anthropic's `srt` behind a dotty policy extension.
- **Credential-read denies** — `~/.ssh`, `~/.aws`, `~/.azure`,
  `~/.config/gcloud`, `~/.gnupg`, and any `.env` file are unreadable, the
  macOS Keychain is unreachable, and `fnox` cannot be asked for a secret.
- **A network allowlist** (Claude Code, and Pi's shell commands) limited to
  code hosts and package registries.
- **Ask-first approvals** — only read-only inspection commands and safe
  git operations are pre-approved.

!!! warning "Hardening is opt-in at init"

    Without `--harden`, agents get theme, hooks, and marketplace config
    only — a stock install. The full per-agent policy, including how
    Codex, Grok, OpenCode, and Pi compensate for sandbox features they lack,
    is documented in [Agent sandboxing](../reference/agent-sandboxing.md).

## One memory doc for every agent

All selected agents share a single instructions file: it renders once (as
`CLAUDE.md` when Claude Code is selected) and the other agents'
`AGENTS.md` are hard links to it, so the rules can never drift apart. It
teaches the habits the sandbox assumes: temp files under `$TMPDIR`,
Conventional Commit messages, and the `commit.sh` hand-off for signed
commits (see [Agent worktrees & re-signing](../guides/worktrees.md)).

## Agent sessions in tmux or Rex

With the tmux addon or the Rex terminal,
[`dotty session new`](../cli/dotty_session_new.md) (`sts`) opens a
development session for a repo with a window per installed agent, in
whichever of the two you run it from — or launch one ad hoc with ++ctrl+a++
then ++shift+c++ (Claude Code), ++shift+g++ (Grok), ++shift+o++ (OpenCode),
++shift+p++ (Pi), or ++shift+x++ (Codex). In tmux, every agent reports into the
status bar via lifecycle hooks: a peach ● when it's finished and waiting, a
red 🔔 when it needs an approval. Rex shows the same states as tab badges and
notifications. Details in the [tmux](../reference/tmux.md) and
[Rex](../reference/rex.md) references.

## Worktrees, in one paragraph

Because hardened agents can't reach your signing key, dotty gives them git
worktrees (on `agent/*` branches, under `~/.local/share/dotty/worktrees`) where
signing is disabled, wired automatically into Claude Code's worktree hooks; when
the work is done you re-sign the branch with
[`dotty git resign`](../cli/dotty_git_resign.md), and
[`dotty git done`](../cli/dotty_git_done.md) clears away the worktrees of
merged branches. The full flow — including where worktrees live and the
`commit.sh` convention — is in
[Agent worktrees & re-signing](../guides/worktrees.md).

[Next: Daily workflow →](daily-workflow.md)
