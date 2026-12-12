<!--
  Copyright 2026 Bitwise Media Group Ltd
  SPDX-License-Identifier: MIT
-->

# Initialise a dotfiles repo

[`dotty init`](../cli/dotty_init.md) creates a dotfiles repository from the
template embedded in dotty and sets the machine up around it. The order is
deliberate: **every question comes before the first write**, and nothing at all
is written until you confirm a summary. After confirmation it renders the
repository, stages it with git (the first commit is left for you to
[sign](signing.md)), links the home tree into `$HOME`, and activates the
profile. It then installs the profile's tools and packages through mise, makes
the brewed zsh your login shell, and on macOS applies the
[defaults groups](../reference/macos-defaults.md) you picked. Last, it writes
your private git identity, enrols security keys, installs the glyph font, and
enforces smart-card login if you asked for it.

Setting the login shell adds the brewed zsh to `/etc/shells` and runs `chsh`, so
expect a sudo prompt and a password prompt. If the install fails, init warns and
carries on; run [`dotty packages sync`](../cli/dotty_packages_sync.md)
afterwards to finish it.

## Run the wizard

=== "Interactive"

    ```sh
    dotty init
    ```

    The wizard asks each question below in turn and ends with a summary;
    ++esc++ backs out at any point with nothing written.

=== "Non-interactive"

    ```sh
    dotty init \
      --profile-name=personal \
      --terminals=ghostty \
      --addons=tmux,nvim,lsd \
      --agents=claude-code,codex \
      --harden \
      --security-keys \
      --git-name="Ada Lovelace" --git-email=ada@example.com \
      --macos-defaults=keyboard,finder,dock \
      --yes
    ```

    Flags answer questions up front; `--yes` skips the confirmation
    summary. See [`dotty init`](../cli/dotty_init.md) for the full list.

## The decisions it asks for

### Where things go

Repositories directory (default `~/Repos`) and the repo path (default
`<repos-dir>/dotfiles`). To adopt an **existing** repository — say, a fresh
clone on a second machine — run `init` from inside it or point `--repo` at it;
dotty recognises its own repos by the `.dotty-version` marker. Re-running `init`
on a repository with the legacy layout migrates it in place.

### Profile name

The machine class this machine belongs to — `personal`, `work` — not the
machine's name. Answers are stored in the profile, so re-running `init` later
walks the same interview with your previous answers as defaults. See
[Profiles](../guides/profiles.md).

### Terminals

Which terminal emulators to install and configure: `ghostty` (the default) and
`rex`, a terminal with its own persistent multiplexer that can stand in for tmux
— see the [Rex reference](../reference/rex.md). Pick either or both; profiles
from before the question keep Ghostty.

### Addons

Optional tools, each rendering its config into the repo: `nvim`, `btop`,
`kubernetes` (k9s plus kubectl, flux, colima and docker; formerly `k9s`, which
still selects it), `lazygit`, `lsd`, `tmux`, `yazi`. zsh, oh-my-posh, vivid, and
git config are always included. The [reference section](../reference/tmux.md)
documents what each config contains.

### Coding agents

`claude-code`, `codex`, `opencode`, `grok`, `antigravity`, `openclaude`, `pi` —
plus whether to **harden** them and whether to add the bitwise skills
marketplace. Covered on the [next page but one](agents.md).

### Lockfile platforms

Which platforms the profile's `mise.lock` resolves tools for — `macos-arm64`,
`macos-x64`, `linux-x64`, `linux-arm64`, their `-musl` variants, and
`windows-x64`/`windows-arm64` (`--lockfile-platforms`). The machine running init
is always included: it is ticked and cannot be unticked, and a
`--lockfile-platforms` list without it gains it, so a profile shared across
machines accumulates each one's platform. The picks are stored in
`profile.json`, so a re-run or a reinstall offers them again, and they render as
`lockfile_platforms` in the profile's `mise/conf.d/core.toml`. A
`lockfile_platforms` you set in the profile's `config.toml` takes precedence
over the pick.

### Git identity

Your name and email go to `~/.config/private/git/config` — outside the repo,
written only if it doesn't already exist, so the repo itself never contains PII.
Whether commits sign by default follows your security-keys answer.

### Security keys

Whether this machine class signs with hardware keys, and optionally which key
serials the profile allows (`--allowed-serials`). The [signing page](signing.md)
walks the enrolment that follows.

### Login banner

Whether to silence the `Last login: …` line and message of the day that
`login(1)` prints in every new terminal. On by default: the profile renders a
`~/.hushlogin` (its presence is all `login` checks), linked through the active
profile, so a profile that declines it (`--hush-login=false`) keeps the banner
even on a shared repository.

### Agent worktrees

Where sandboxed agents' git worktrees live: one shared root outside every
repository (default `~/.local/share/dotty/worktrees`) or a directory name inside
each repo. A re-run moves a profile still on the old `.worktrees` default to the
shared root. See [Agent worktrees & re-signing](../guides/worktrees.md).

### macOS

Which [defaults groups](../reference/macos-defaults.md) to apply, which optional
apps the Dock pins when you pick the dock group (the terminals you chose, plus
Claude and ChatGPT when you chose those agents; `--dock-apps`), and optional
system-wide smart-card (PIV) login enforcement.

### Conflicts

What to do when a real file already exists where a symlink should go:

!!! tip "The default, `backup`, is the safe one"

    Existing files are moved to a timestamped set under
    `$XDG_DATA_HOME/dotty/backups/` before linking, and
    [`dotty dotfiles restore`](../cli/dotty_dotfiles_restore.md) puts them
    back wholesale. `adopt` pulls the existing file's contents into the
    repo instead; `skip` leaves it alone; `fail` stops.

## What gets created

```text
dotfiles/
├── .dotty-version
├── profiles/<profile>/   # profile.json (answers), mise/ (packages + lockfile), env.zsh, home/
└── home/                 # linked into $HOME
    └── .config/{zsh,git,ghostty,tmux,nvim,claude,…}/
```

[Where things live](../reference/layout.md) has the full map, including what
stays _out_ of the repo.

## Verify

```sh
dotty dotfiles status
```

[`status`](../cli/dotty_dotfiles_status.md) shows every link the repo defines
and its state — the plan view you'll also use after future edits.

!!! note "Your repo is staged, not committed"

    init deliberately stops short of the first commit so it can be
    **signed** with your hardware key. That's the next step.

[Next: Signing keys & first commit →](signing.md)
