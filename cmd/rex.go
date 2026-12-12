// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"github.com/spf13/cobra"
)

var rexCmd = &cobra.Command{
	Use:   "rex <verb>",
	Short: "Rex terminal integration.",
	Long: `Set up Rex, the multiplexing terminal dotty offers beside (or instead of)
Ghostty and tmux. Keys, agent windows and status live in ~/.config/rex/init.lua,
which dotty init renders when the rex terminal is selected; the theme lives in
the Rex app itself, which rex setup drives.

Dev sessions are built with dotty session new.`,
	Example: `  dotty rex setup`,
}

func init() {
	rootCmd.AddCommand(rexCmd)
}
