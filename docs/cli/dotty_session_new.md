## dotty session new

Start (or switch to) a repository's dev session.

### Synopsis

Pick a repository and create-or-switch-to its dev session: the editor on the
first window over a small shell split, a shell window, and one window per
installed coding agent (claude, codex, grok, opencode, pi). The session is
named after the repository, so rerunning the command switches to the existing
session instead of building another.

The backend is the multiplexer you are in: tmux when $TMUX is set (even
inside a Rex terminal), Rex when $REX_BLOCK is. Outside both it is
$DOTTY_MULTIPLEXER (rex or tmux), falling back to tmux. In Rex, every window
label carries the repository ("claude · dotty"), since Rex's tab bar and
session picker span sessions; switching needs Remote Control on in Rex's
General settings.

Repositories are discovered up to four levels deep under $REPOS_DIR (default
~/Repos). A query narrows the picklist and auto-selects a single match; the
query "." searches from the current directory instead, which resolves to the
enclosing repository.

```
dotty session new [query] [flags]
```

### Examples

```
  dotty session new
  dotty session new dotty
  dotty session new .
```

### Options

```
  -h, --help[=true|false]   help for new
```

### Options inherited from parent commands

```
      --profile string   profile to operate on (defaults to the active profile)
```

### SEE ALSO

* [dotty session](dotty_session.md)	 - Dev sessions for agent-driven development, in tmux or Rex.

