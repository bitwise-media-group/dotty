## dotty session

Dev sessions for agent-driven development, in tmux or Rex.

### Synopsis

Start and switch dev sessions laid out for coding agents: an editor window
with a small shell split, a shell window, and one window per installed agent,
all named after the repository.

The multiplexer is whichever one you are in — Rex inside a Rex terminal,
tmux inside tmux — and otherwise $DOTTY_MULTIPLEXER, which dotty init sets
from the profile's terminals and add-ons (rex when Rex is selected, else
tmux).

### Examples

```
  dotty session new
  dotty session new dotty
```

### Options

```
  -h, --help[=true|false]   help for session
```

### Options inherited from parent commands

```
      --profile string   profile to operate on (defaults to the active profile)
```

### SEE ALSO

* [dotty](dotty.md)	 - Utilities for a terminal-driven workflow and dotfiles.
* [dotty session new](dotty_session_new.md)	 - Start (or switch to) a repository's dev session.

