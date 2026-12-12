// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"github.com/spf13/cobra"
)

var tmuxNewCmd = &cobra.Command{
	Use:   "new [query]",
	Short: "Start (or attach to) a repository's tmux dev session.",
	Long: `Pick a repository and create-or-attach its tmux session: the editor on the
first window over a small shell split, a shell window, and one window per
installed coding agent (claude, codex, grok, opencode, pi). The session is
named after the repository, so rerunning the command attaches to the existing
session.

Repositories are discovered up to four levels deep under $REPOS_DIR (default
~/Repos). A query narrows the picklist and auto-selects a single match; the
query "." searches from the current directory instead, which resolves to the
enclosing repository.

dotty session new builds the same layout in whichever multiplexer you are
in (tmux or Rex); this command always uses tmux.`,
	Example: `  dotty tmux new
  dotty tmux new dotty
  dotty tmux new .`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSessionNew(cmd, args, backendTmux)
	},
}

func init() {
	tmuxCmd.AddCommand(tmuxNewCmd)
}
