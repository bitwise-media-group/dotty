## dotty rex setup

Set up Rex's terminfo and apply the cyberdream themes.

### Synopsis

Finish setting Rex up after dotty init. First run "rex terminfo setup",
which writes Rex's ssh guard to ~/.config/rex/ssh_config (the profile's ssh
config already includes it) so Rex terminals can claim TERM=xterm-rex without
breaking ssh to hosts that lack the entry.

Then drive the running Rex app to match the rest of the profile: import the
cyberdream and cyberdream-light themes from ~/.config/rex/themes (Rex makes
each the dark or light palette to match its appearance, and reuses a theme it
already has), follow the system appearance, tint the interface with the
theme, and reload the config.

Rex keeps its theme in the app rather than in init.lua, and the app accepts
these actions only with Remote Control on (Rex > Settings > General). When no
app is reachable, setup prints the steps to do by hand and still exits 0, so
it is safe to script. Re-running it converges.

```
dotty rex setup [flags]
```

### Examples

```
  dotty rex setup
```

### Options

```
  -h, --help[=true|false]   help for setup
```

### Options inherited from parent commands

```
      --profile string   profile to operate on (defaults to the active profile)
```

### SEE ALSO

* [dotty rex](dotty_rex.md)	 - Rex terminal integration.

