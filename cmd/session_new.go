// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bitwise-media-group/dotty/internal/cli"
	"github.com/bitwise-media-group/dotty/internal/rex"
	"github.com/bitwise-media-group/dotty/internal/tmux"
	"github.com/bitwise-media-group/dotty/internal/tui"
)

var sessionNewCmd = &cobra.Command{
	Use:   "new [query]",
	Short: "Start (or switch to) a repository's dev session.",
	Long: `Pick a repository and create-or-switch-to its dev session: the editor on the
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
enclosing repository.`,
	Example: `  dotty session new
  dotty session new dotty
  dotty session new .`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSessionNew(cmd, args, sessionBackendName(os.Getenv))
	},
}

func init() {
	sessionCmd.AddCommand(sessionNewCmd)
}

// Backend names, as $DOTTY_MULTIPLEXER spells them.
const (
	backendTmux = "tmux"
	backendRex  = "rex"
)

// sessionBackendName picks the multiplexer a dev session is built in: the
// one the caller is inside wins — tmux before Rex, since tmux running inside
// a Rex terminal inherits $REX_BLOCK, while Rex never runs inside tmux — then
// the profile's $DOTTY_MULTIPLEXER, then tmux.
func sessionBackendName(getenv func(string) string) string {
	switch {
	case getenv("TMUX") != "":
		return backendTmux
	case getenv("REX_BLOCK") != "":
		return backendRex
	case getenv("DOTTY_MULTIPLEXER") == backendRex:
		return backendRex
	default:
		return backendTmux
	}
}

// sessionBackend is what runSessionNew needs from a multiplexer: whether the
// repository's session exists, how to build it, and how to hand it to the
// user.
type sessionBackend interface {
	Exists(ctx context.Context, dir string) bool
	Create(ctx context.Context, dir, editor string, editorArgs ...string) error
	Attach(ctx context.Context, dir string) error
}

// runSessionNew resolves the repository and creates-or-attaches its dev
// session in the named backend.
func runSessionNew(cmd *cobra.Command, args []string, backend string) error {
	ios := cli.System()
	var query string
	if len(args) > 0 {
		query = args[0]
	}
	dir, err := pickRepo(ios, query)
	if err != nil || dir == "" {
		return err
	}

	runner := newRunner(ios)
	var b sessionBackend = &tmuxBackend{r: runner, out: ios.Out, insideTmux: os.Getenv("TMUX") != ""}
	if backend == backendRex {
		b = &rexBackend{r: runner, client: os.Getenv("REX_CLIENT")}
	}

	ctx := cmd.Context()
	if !b.Exists(ctx, dir) {
		editor, editorArgs := cli.EditorCommand()
		if err := b.Create(ctx, dir, editor, editorArgs...); err != nil {
			return err
		}
	}
	return b.Attach(ctx, dir)
}

// tmuxBackend builds dev sessions in tmux.
type tmuxBackend struct {
	r          tmux.SessionRunner
	out        io.Writer
	insideTmux bool
}

func (b *tmuxBackend) Exists(ctx context.Context, dir string) bool {
	return tmux.HasSession(ctx, b.r, tmux.SessionName(dir))
}

func (b *tmuxBackend) Create(ctx context.Context, dir, editor string, editorArgs ...string) error {
	return tmux.NewSession(ctx, b.r, tmux.SessionName(dir), dir, editor, editorArgs...)
}

func (b *tmuxBackend) Attach(ctx context.Context, dir string) error {
	name := tmux.SessionName(dir)
	// Title the tab (OSC 0) with the session, not the launcher invocation.
	_, _ = fmt.Fprintf(b.out, "\033]0;%s\007", name)
	return tmux.Attach(ctx, b.r, name, dir, b.insideTmux)
}

// rexBackend builds dev sessions in Rex. Exists and Create record the
// session id Attach switches to, since Rex labels are not unique handles.
type rexBackend struct {
	r      rex.Runner
	client string
	id     string
}

func (b *rexBackend) Exists(ctx context.Context, dir string) bool {
	id, err := rex.SessionID(ctx, b.r, rex.SessionLabel(dir))
	if err != nil {
		return false
	}
	b.id = id
	return true
}

func (b *rexBackend) Create(ctx context.Context, dir, editor string, editorArgs ...string) error {
	id, err := rex.NewSession(ctx, b.r, rex.SessionLabel(dir), dir, editor, editorArgs...)
	if err != nil {
		return err
	}
	b.id = id
	return nil
}

func (b *rexBackend) Attach(ctx context.Context, _ string) error {
	return rex.Attach(ctx, b.r, b.client, b.id)
}

// pickRepo resolves the repository to open: the repos under $REPOS_DIR
// (default ~/Repos, falling back to the current directory when absent),
// narrowed by query. A single candidate is returned without prompting;
// several prompt with a fuzzy picklist. Backing out of the prompt returns ""
// and no error.
func pickRepo(ios cli.IOStreams, query string) (string, error) {
	root := os.Getenv("REPOS_DIR")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home: %w", err)
		}
		root = filepath.Join(home, "Repos")
	}
	if query == "." {
		wd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("resolve working directory: %w", err)
		}
		root, query = wd, ""
	} else if _, err := os.Stat(root); err != nil {
		root = "."
	}

	repos := tmux.FindRepos(root, 4)
	if query != "" {
		q := strings.ToLower(query)
		repos = slices.DeleteFunc(repos, func(p string) bool {
			return !strings.Contains(strings.ToLower(p), q)
		})
	}
	switch len(repos) {
	case 0:
		if query != "" {
			return "", fmt.Errorf("no repository matching %q under %s", query, root)
		}
		return "", fmt.Errorf("no repositories under %s", root)
	case 1:
		return repos[0], nil
	}

	options := make([]tui.Option, len(repos))
	for i, p := range repos {
		label := p
		if rel, err := filepath.Rel(root, p); err == nil {
			label = rel
		}
		options[i] = tui.Option{Label: label, Value: p}
	}
	selected, err := tui.FuzzySelect(ios, "Start a session for which repository?", options)
	if errors.Is(err, tui.ErrAborted) {
		return "", nil // esc backs out without starting anything
	}
	if errors.Is(err, tui.ErrNotInteractive) {
		return "", errors.New("several repositories match; pass a query that narrows to one")
	}
	return selected, err
}
