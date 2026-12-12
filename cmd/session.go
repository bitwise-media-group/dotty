// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"github.com/spf13/cobra"
)

var sessionCmd = &cobra.Command{
	Use:   "session <verb>",
	Short: "Dev sessions for agent-driven development, in tmux or Rex.",
	Long: `Start and switch dev sessions laid out for coding agents: an editor window
with a small shell split, a shell window, and one window per installed agent,
all named after the repository.

The multiplexer is whichever one you are in — Rex inside a Rex terminal,
tmux inside tmux — and otherwise $DOTTY_MULTIPLEXER, which dotty init sets
from the profile's terminals and add-ons (rex when Rex is selected, else
tmux).`,
	Example: `  dotty session new
  dotty session new dotty`,
}

func init() {
	rootCmd.AddCommand(sessionCmd)
}
