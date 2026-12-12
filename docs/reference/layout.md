<!--
  Copyright 2026 Bitwise Media Group Ltd
  SPDX-License-Identifier: MIT
-->

# Where things live

dotty splits state across three places with three different privacy levels: your
**dotfiles repository** (shareable), **public config** under `$XDG_CONFIG_HOME`
(safe to commit, safe to show), and **private data** under `$XDG_DATA_HOME`
(secrets and personal state, never in a repo). Knowing which is which is most of
the mental model.

## The repository

`dotty init` scaffolds (or adopts) a dotfiles repository — by default
`<repos-dir>/dotfiles`, recognised later by its `.dotty-version` marker:

```text
dotfiles/
├── .dotty-version            # marks this repo as dotty-managed
├── profiles/                 # one directory per profile
│   ├── personal/
│   │   ├── profile.json      # metadata + the profile's stored init answers
│   │   ├── mise/             # packages + dotfiles: config.toml (yours),
│   │   │                     #   conf.d/<component>.toml (rendered), mise.lock
│   │   ├── env.zsh           # profile-varying files (also
│   │   │                     #   security-keys.gitconfig, worktrees.gitconfig,
│   │   │                     #   profile.gitconfig — the last one is yours)
│   │   └── home/             # profile-varying $HOME entries (such as
│   │                         #   .ssh/config, when security keys are enabled)
│   └── work/
└── home/                     # everything below maps into $HOME
    └── .config/
        └── zsh/  git/  ghostty/  tmux/  nvim/  …
```

[`dotty dotfiles link`](../cli/dotty_dotfiles_link.md) symlinks the `home` tree
into `$HOME` through mise using folded links. Grok configuration is deployed as
regular copies; [`dotty dotfiles status`](../cli/dotty_dotfiles_status.md) shows
mise deployment and history status. `link` also tracks the repository source
trees in mise history. New captures with `dotty dotfiles add` land in this
repository's `home/` tree. Save live copy edits back with
`dotty dotfiles add --changed` before running `link` or `apply` again. `untrack`
stops checkpoint tracking; `unapply` (also `remove`) removes deployed targets
while retaining their sources and configuration. See
[mise dotfiles](https://mise.jdx.dev/dotfiles.html) for watcher and
synchronization configuration.

Profiles travel **with the repo** — they describe machine classes (personal,
work), not individual machines. See [Profiles](../guides/profiles.md).

## Public config — `$XDG_CONFIG_HOME/dotty`

| Path                             | Purpose                                                                                          |
| -------------------------------- | ------------------------------------------------------------------------------------------------ |
| `~/.config/dotty/<profile>/`     | Symlinks into the repo's `profiles/<name>` directories                                           |
| `~/.config/dotty/active-profile` | Symlink to the active profile — the **only** machine-local piece of profile state                |
| `~/.config/mise`                 | Symlink to `active-profile/mise`: mise's global config is the active profile's package directory |

Nothing here is secret: it is symlinks into your dotfiles repo plus one more.
Retargeting `active-profile`
([`dotty profile activate`](../cli/dotty_profile_activate.md)) atomically swaps
symlinked per-profile configuration and the machine's package declarations.
Activation also reapplies copied Grok settings from the new profile.

## Private data — `$XDG_DATA_HOME/dotty`

Created `0700`, contents `0600`. This is personal, per-machine state that must
never land in a repository:

| Path                                        | Purpose                                                                                                                                           |
| ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `~/.local/share/dotty/`                     | Signing-key stubs (the non-secret halves of YubiKey-resident SSH keys)                                                                            |
| `~/.local/share/dotty/backups/<timestamp>/` | Timestamped backups taken when linking with `--on-conflict=backup` — recover with [`dotty dotfiles restore`](../cli/dotty_dotfiles_restore.md)    |
| `~/.local/share/dotty/dotty-ssh-askpass`    | The askpass applet symlink that routes OpenSSH PIN prompts to pinentry-mac                                                                        |
| `~/.local/share/dotty/private/<profile>/`   | Decrypted plaintext of the [encrypted private repository](../guides/private.md), linked into `$HOME` through the `private/active-profile` symlink |

Security-key serial→alias mappings also live on the private side — key serials
identify your hardware and stay out of the public repo.

## PII — `~/.config/private/git/config`

Your git `user.name` / `user.email` (and the `commit.gpgSign` default) are
written **once** by `dotty init` to `~/.config/private/git/config`, which the
shared git config includes. It is never overwritten on re-runs and never part of
the dotfiles repo — so the repo can be public without leaking who you are.

The scalable form of this is the
[encrypted private repository](../guides/private.md): a second repo, marked by
`.dotty-private`, whose per-profile trees hold git identities, ssh host blocks,
and the rest of your PII as age ciphertext keyed to your YubiKeys. When a
profile records one (`privateRepo` in its answers), `dotty private link`
provides `~/.config/private/git/config` per profile and init skips its own
write.

## Secrets

[fnox](../guides/credentials.md) keeps secrets age-encrypted in
`~/.config/fnox/config.toml` (tracked with the dotfiles) and per-project
`fnox.toml` files; the decryption key is an item in the macOS login Keychain, so
nothing on disk is plaintext.
