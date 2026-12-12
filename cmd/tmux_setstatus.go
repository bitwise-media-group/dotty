// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/bitwise-media-group/dotty/internal/cli"
	"github.com/bitwise-media-group/dotty/internal/rex"
	"github.com/bitwise-media-group/dotty/internal/tmux"
)

// tmuxSetStatusCmd is the coding-agent status indicator agent lifecycle hooks
// invoke (Claude Code / Codex: Stop→waiting, Notification/PermissionRequest→
// attention, everything else→clear), never a user at the prompt, hence
// hidden. Hooks treat a non-zero exit as a failure, so the command is
// no-op-safe: unknown flags parse, every branch swallows errors, and RunE
// always returns nil.
var tmuxSetStatusCmd = &cobra.Command{
	Use:   "set-status [waiting|attention|clear]",
	Short: "Set the coding-agent status indicator (internal).",
	Long: `Set the coding-agent status indicator for the agent running in this terminal.

Inside tmux it flags the window for the status bar and the session sidebar.
Inside Rex it writes an OSC 7501 program-status report — but only with --app,
because Claude Code, Grok and Pi already report their own status there and a
second report would double the badge; the hooks of agents that do not (Codex)
pass --app. Anywhere else it titles the terminal with the state's glyph.`,
	Example: `  dotty tmux set-status waiting
  dotty tmux set-status attention --app codex`,
	Hidden:             true,
	Args:               cobra.ArbitraryArgs, // never fail on argv shape
	FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
	SilenceErrors:      true,
	RunE: func(cmd *cobra.Command, args []string) error {
		state := "clear"
		if len(args) > 0 {
			state = args[0]
		}
		if os.Getenv("TMUX") != "" {
			tmux.SetStatus(cmd.Context(), newRunner(cli.System()), os.Getenv("TMUX_PANE"), state)
			return nil
		}
		app, _ := cmd.Flags().GetString("app")
		if seq := terminalStatus(os.Getenv, state, app); seq != "" {
			tmux.WriteTTY(seq)
		}
		return nil
	},
}

func init() {
	tmuxSetStatusCmd.Flags().String("app", "",
		"agent id for Rex's program status (only agents without native OSC 7501 reports pass it)")
	tmuxCmd.AddCommand(tmuxSetStatusCmd)
}

// terminalStatus is the escape sequence set-status writes to the terminal
// outside tmux: in Rex an OSC 7501 report for app, or nothing when no app is
// named (the agent reports natively); elsewhere an OSC 0 title for the
// working directory.
func terminalStatus(getenv func(string) string, state, app string) string {
	if getenv("REX_BLOCK") != "" {
		if app == "" {
			return ""
		}
		return rex.StatusSequence(app, state)
	}
	dir := getenv("PWD")
	if dir == "" {
		dir, _ = os.Getwd()
	}
	return tmux.Title(state, dir)
}
