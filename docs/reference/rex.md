<!--
  Copyright 2026 Bitwise Media Group Ltd
  SPDX-License-Identifier: MIT
-->

<!-- Source of truth: internal/scaffold/template/home/.config/rex/init.lua,
     internal/rex, and cmd/{session_new,rex_setup,tmux_setstatus}.go — update
     this page when those change. -->

# Rex

[Rex](https://www.superlogical.com/rex/) is a terminal built on libghostty with
a persistent multiplexer of its own: sessions, tabs (Rex calls them windows) and
split panes (blocks) live on a Rex server and survive the app closing. dotty
offers it as a terminal beside or instead of Ghostty, and as an alternative to
the tmux add-on.

## Install

Pick it in the wizard's "Which terminals do you want?" question, or pass
`--terminals`:

```sh
dotty init --terminals=rex          # Rex instead of Ghostty
dotty init --terminals=ghostty,rex  # both
```

The `terminal:rex` component installs the `rex-app@snapshot` cask (which links
the `rex` CLI into Homebrew's bin), renders `~/.config/rex/init.lua` and the
cyberdream themes under `~/.config/rex/themes/`, and links the compiled
`xterm-rex` terminfo entry into `~/.terminfo`. `~/.config/rex` stays a real directory,
because Rex writes runtime files (its ssh guard) beside `init.lua`. With
[security keys](../getting-started/signing.md) on, dotty owns `~/.ssh/config`,
so it includes Rex's guard (`~/.config/rex/ssh_config`) at the top itself. The
include names the guard by absolute path, since `rex terminfo setup` finds it by
reading the file and expands neither `~` nor relative paths, so the ssh config
renders per profile. Profiles from before the question keep Ghostty.

The snapshot cask follows Rex's snapshot channel, which matches the Lua API
documented at [superlogical.com/rex/docs](https://www.superlogical.com/rex/docs)
that the rendered `init.lua` uses; the stable `rex-app` cask lags behind it. The
two casks conflict, and dotty doesn't uninstall packages, so a machine that
already has the stable cask needs it removed before the next bootstrap:

```sh
brew uninstall --cask rex-app   # keeps sessions in ~/Library/Application Support/rex
```

With Rex selected, `env.zsh` exports `DOTTY_MULTIPLEXER=rex`, so
[`dotty session new`](../cli/dotty_session_new.md) builds Rex sessions even when
run from another terminal. It also defaults `REX_SERVER` to the app's socket
(`~/Library/Application Support/rex/server.sock`): with `XDG_RUNTIME_DIR` set,
`rex` would otherwise look under it and start an empty server of its own. Rex
sets `REX_SERVER` in its own terminals, and that value wins. Only Ghostty, when
also selected, keeps the [default-terminal](macos-defaults.md#default-terminal)
handlers; a Rex-only profile points them at Rex.

After `init`, check and apply the config, then finish the setup:

```sh
rex config check
rex config reload
rex keymap          # the merged keymap, with each binding's source line
dotty rex setup     # terminfo + ssh guard, then the theme (needs Remote Control)
```

Rex terminals claim `TERM=xterm-rex` only once both the terminfo entry and the
ssh guard are in place; until then they report `xterm-256color`. The guard keeps
ssh sending `xterm-256color` to hosts without the entry.

Don't run `rex skill setup`: it rewrites `~/.claude/settings.json`, which dotty
renders and links per profile.

## Keys

The prefix is ++ctrl+a++, as in the [tmux add-on](tmux.md). Rex has no prefix
setting: every binding below is a key sequence (`ctrl+a>c`) in `init.lua`.
Pressing ++ctrl+a++ twice sends a real ++ctrl+a++ to the terminal.

| Keys after ++ctrl+a++         | Action                                    |
| ----------------------------- | ----------------------------------------- |
| ++bar++                       | Split right                               |
| ++minus++                     | Split down                                |
| ++c++                         | New tab                                   |
| ++ctrl+p++ / ++ctrl+n++       | Previous / next tab                       |
| ++1++ … ++9++                 | Go to that tab                            |
| ++h++ / ++j++ / ++k++ / ++l++ | Resize the pane by 5 (repeats, below)     |
| ++m++                         | Toggle pane zoom (repeats, below)         |
| ++s++                         | Toggle Rex's session sidebar              |
| ++backspace++ or ++f++        | Close the session                         |
| ++shift+enter++ _(root)_      | Sends ++ctrl+j++, the agents' newline key |

The resize and zoom keys repeat the way tmux's `bind -r` does: after
++ctrl+a++ ++j++, a bare ++j++ resizes again until half a second (tmux's default
`repeat-time`) passes without a press. Rex has no key timer, so each press
enters a non-exclusive `resize` mode and starts a detached sleep that leaves it
through `rex do client.mode.exit_all` unless a newer press came first. Every
other key, ++ctrl+a++ sequences included, works as usual meanwhile; ++esc++
leaves early.

## Tab labels

Tabs are labelled `[index] <process> · <title>` (`[3] claude · Claude Code`),
like tmux's automatic-rename with the position added, so the ++ctrl+a++ digit
for each tab is visible. The process is the focused pane's foreground program;
the title is the one that program set, left out when it set none or it repeats
the process name, with agents' working spinners stripped.

Rex sends events only to scripts run with `rex do`, never to `init.lua`, so the
labelling lives in `~/.config/rex/tab-labels.lua` and `init.lua` starts it
(`rex do --all`) detached each time it loads, replacing the copy the previous
load started. It relabels a session shortly after any title, foreground-process
or layout change, and touches only labels that differ.

++ctrl+h++/++ctrl+j++/++ctrl+k++/++ctrl+l++ _(root)_ move between Rex panes. In
a terminal running Neovim the key goes to Neovim instead, whose
[vim-tmux-navigator](neovim.md) config moves between splits and runs
`rex focus <direction>` at an edge, so one set of motions crosses both.

Rex's own client defaults with ++ctrl++ or ++alt++ chords can shadow keys that
shells, Neovim and the agents read. `init.lua` keeps a `shadowing_defaults` list
that it unbinds; add any `rex keymap` shows with a client source. The ++cmd++
macOS defaults stay.

## Coding agents

++ctrl+a++ then ++shift++ plus a letter opens an agent in a new tab at the
focused pane's directory, the same letters as tmux, and switches to that tab.
++ctrl+a++ then ++alt+shift++ plus the letter opens it with its OS sandbox off,
and its tab label keeps a warning glyph; permission prompts still apply (see [Agent sandboxing](agent-sandboxing.md)).

| Letter | Agent       | Without the sandbox                                 |
| ------ | ----------- | --------------------------------------------------- |
| ++a++  | OpenClaude  | —                                                   |
| ++c++  | Claude Code | `claude --settings '{"sandbox":{"enabled":false}}'` |
| ++g++  | Grok        | `grok --sandbox off`                                |
| ++o++  | OpenCode    | —                                                   |
| ++p++  | Pi          | `pi --no-sandbox`                                   |
| ++x++  | Codex       | `codex --sandbox danger-full-access`                |

Each is a custom action (`dotty_agent_claude`, `dotty_agent_claude_unsandboxed`,
…), so it also shows in the command palette and runs with `rex do`. An agent
that isn't installed leaves a "not found in PATH" message in its tab. The tab
starts in the directory the focused shell last reported, else the directory of
the focused pane's foreground program. Rex consumes the whole chord itself, so
tmux's extended-keys caveat for ++alt+shift++ does not apply.

## Sessions

[`dotty session new`](../cli/dotty_session_new.md) (aliased to `sts`) picks a
repository and builds its dev session in Rex when run inside a Rex terminal:

- a first tab with the editor over a 10% shell split,
- a `zsh` tab,
- one tab per installed agent: claude, codex, grok, opencode, pi.

Each tab starts labelled with the repository (`claude · dotty`) until the
[tab labeller](#tab-labels) renames it; the session's own label already names
the repository. Labels carry no program glyph: Rex draws each program's own icon
beside the label. Running it again for the same repository switches to the existing
session instead of building another; the switch is a client action, so it needs
Remote Control on.

The backend is whichever multiplexer you are in (tmux, even inside a Rex
terminal, else Rex), then `$DOTTY_MULTIPLEXER`, then tmux.
[`dotty tmux new`](../cli/dotty_tmux_new.md) always uses tmux.

## Agent status

Rex shows
[program status](https://www.superlogical.com/rex/docs/build/program-status)
(OSC 7501) reports as tab badges, session-picker indicators, notifications and a
Dock badge. Claude Code, Grok and Pi send these reports themselves, so their
dotty hooks — which drive the tmux status bar — do nothing in Rex rather than
doubling the badge.

Codex sends none, so its hooks pass `--app codex`, and in Rex
`dotty tmux set-status` writes the report for it:

| `set-status` | OSC 7501                                  | Shown as          |
| ------------ | ----------------------------------------- | ----------------- |
| `waiting`    | `state=done:app=codex`                    | Turn finished     |
| `attention`  | `state=blocked:kind=permission:app=codex` | Needs an approval |
| `clear`      | `state=clear:app=codex`                   | —                 |

Inside tmux, `--app` is ignored and the tmux indicator works as before.

## Theme

Rex keeps its theme in the app, not in `init.lua`.
[`dotty rex setup`](../cli/dotty_rex_setup.md) first runs `rex terminfo setup`,
then drives the running app:

1. Imports `cyberdream-light` and `cyberdream` from `~/.config/rex/themes`
   (copies of the Ghostty palettes; a test keeps them identical). Rex makes each
   the light or dark palette to match its appearance, and importing a theme it
   already has reuses it.
2. Sets the colour scheme to follow the system appearance, and the interface
   tint on.
3. Reloads the config.

It is safe to rerun. With Remote Control off, or no Rex app running, it prints
these steps to do by hand and exits 0.

Codex and Grok use the terminal's ANSI palette, so they follow Rex's theme.
Claude Code, OpenCode, Pi and Neovim carry their own cyberdream themes.

## Known gaps

- The Neovim session picker and `dotty git worktree remove`'s session cleanup
  are still tmux-only.
- `shadowing_defaults` in `init.lua` starts empty: `rex keymap` can't show the
  app's built-in shortcuts, so add any ++ctrl++/++alt++ chord you find taking a
  key from a terminal program.
- A Rex app launched from a shell with `XDG_RUNTIME_DIR` set (`open -a Rex`)
  starts its server under that directory instead of the default socket, and
  `rex` outside Rex then sees an empty server. Quit Rex fully and reopen it from
  the Dock or Finder.
- tmux still runs inside a Rex terminal, but its ++ctrl+a++ prefix is shadowed
  by Rex's until you unbind Rex's.
