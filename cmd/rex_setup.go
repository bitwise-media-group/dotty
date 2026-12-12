// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/bitwise-media-group/dotty/internal/cli"
	"github.com/bitwise-media-group/dotty/internal/rex"
	"github.com/bitwise-media-group/dotty/internal/tui"
)

var rexSetupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Set up Rex's terminfo and apply the cyberdream themes.",
	Long: `Finish setting Rex up after dotty init. First run "rex terminfo setup",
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
it is safe to script. Re-running it converges.`,
	Example: `  dotty rex setup`,
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ios := cli.System()
		configDir, err := cli.ConfigDir()
		if err != nil {
			return err
		}
		themesDir := filepath.Join(filepath.Dir(configDir), "rex", "themes")
		runner := newRunner(ios)
		if err := rex.SetupTerminfo(cmd.Context(), runner); err != nil {
			tui.Warnf(ios, "Could not set up Rex's terminfo: %v", err)
		} else {
			tui.Successf(ios, "Rex terminals use TERM=xterm-rex, with an ssh guard for hosts without it")
		}
		if err := rex.Setup(cmd.Context(), runner, themesDir); err != nil {
			tui.Warnf(ios, "Could not drive the Rex app: %v", err)
			tui.Infof(ios, "Turn on Remote Control in Rex > Settings > General and rerun dotty rex setup, or by hand:")
			tui.Infof(ios, "  1. Command palette > Import Theme File: %s, then %s",
				filepath.Join(themesDir, rex.LightTheme), filepath.Join(themesDir, rex.DarkTheme))
			tui.Infof(ios, "  2. Settings > Interface: color scheme Auto, Tint with Theme on")
			return nil
		}
		tui.Successf(ios, "Rex uses %s (dark) and %s (light), following the system appearance",
			rex.DarkTheme, rex.LightTheme)
		return nil
	},
}

func init() {
	rexCmd.AddCommand(rexSetupCmd)
}
