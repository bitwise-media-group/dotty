## dotty rex

Rex terminal integration.

### Synopsis

Set up Rex, the multiplexing terminal dotty offers beside (or instead of)
Ghostty and tmux. Keys, agent windows and status live in ~/.config/rex/init.lua,
which dotty init renders when the rex terminal is selected; the theme lives in
the Rex app itself, which rex setup drives.

Dev sessions are built with dotty session new.

### Examples

```
  dotty rex setup
```

### Options

```
  -h, --help[=true|false]   help for rex
```

### Options inherited from parent commands

```
      --profile string   profile to operate on (defaults to the active profile)
```

### SEE ALSO

* [dotty](dotty.md)	 - Utilities for a terminal-driven workflow and dotfiles.
* [dotty rex setup](dotty_rex_setup.md)	 - Set up Rex's terminfo and apply the cyberdream themes.

