// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package rex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/bitwise-media-group/dotty/internal/devsession"
)

// Bin is the Rex CLI. Inside a Rex terminal it is first on PATH; the
// rex-app cask links it into Homebrew's bin for everywhere else.
const Bin = "rex"

// Runner runs the rex CLI. Output captures stdout for the JSON replies the
// layout steps read; LookPath probes for installed agents.
type Runner interface {
	Output(ctx context.Context, name string, args ...string) ([]byte, error)
	LookPath(name string) (string, error)
}

// ErrNoSession reports that no Rex session carries the label asked for.
var ErrNoSession = errors.New("no rex session")

// SessionLabel derives the Rex session label from a repository path: its
// basename. Rex labels are free text, so unlike tmux names nothing needs
// escaping.
func SessionLabel(dir string) string {
	return filepath.Base(dir)
}

// session is the part of a `rex ls --json` record dotty reads.
type session struct {
	SessionID string `json:"session_id"`
	Label     string `json:"label"`
}

// created is the part of the `rex new --json` reply dotty reads: the session
// and the block its first window starts with.
type created struct {
	SessionID      string `json:"session_id"`
	InitialWindows []struct {
		BlockIDs []string `json:"block_ids"`
	} `json:"initial_windows"`
}

// editorBlock is the first window's first block, or "" when the reply
// names none.
func (c created) editorBlock() string {
	if len(c.InitialWindows) == 0 || len(c.InitialWindows[0].BlockIDs) == 0 {
		return ""
	}
	return c.InitialWindows[0].BlockIDs[0]
}

// SessionID returns the id of the first session labelled label, or
// ErrNoSession when none is.
func SessionID(ctx context.Context, r Runner, label string) (string, error) {
	out, err := r.Output(ctx, Bin, "ls", "--json")
	if err != nil {
		return "", fmt.Errorf("list rex sessions: %w", err)
	}
	var list struct {
		Sessions []session `json:"sessions"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return "", fmt.Errorf("parse rex sessions: %w", err)
	}
	i := slices.IndexFunc(list.Sessions, func(s session) bool { return s.Label == label })
	if i < 0 {
		return "", fmt.Errorf("%w labelled %q", ErrNoSession, label)
	}
	return list.Sessions[i].SessionID, nil
}

// NewSession creates the dev-session layout rooted at dir and returns the
// session's id: the editor in the first window over a 10% shell split, then
// a shell window and one window per installed coding agent, each labelled
// with the repository so tabs stay identifiable across sessions. Only
// creating the session can fail it; a missed split or window degrades the
// session rather than aborting it, as with tmux.
func NewSession(ctx context.Context, r Runner, label, dir, editor string, editorArgs ...string) (string, error) {
	window := devsession.Label(filepath.Base(editor), dir)
	argv := slices.Concat(
		[]string{"new", label, "--cwd", dir, "--window", window, "--json", "--", editor},
		editorArgs,
		[]string{"."},
	)
	out, err := r.Output(ctx, Bin, argv...)
	if err != nil {
		return "", fmt.Errorf("create rex session %s: %w", label, err)
	}
	var reply created
	if err := json.Unmarshal(out, &reply); err != nil || reply.SessionID == "" {
		return "", fmt.Errorf("create rex session %s: unexpected reply %q", label, out)
	}
	id := reply.SessionID

	split := []string{"split", "-s", id}
	if block := reply.editorBlock(); block != "" {
		split = append(split, "-b", block)
	}
	split = append(split, "--split", "below", "--ratio", "10", "--focus=false", "--cwd", dir)
	_, _ = r.Output(ctx, Bin, split...)

	_, _ = r.Output(ctx, Bin, "window", "new", "-s", id, devsession.Label("zsh", dir),
		"--cwd", dir, "--focus=false")
	for _, a := range devsession.Agents {
		path, err := r.LookPath(a.Bin)
		if err != nil {
			continue // agent not installed
		}
		argv := slices.Concat(
			[]string{"window", "new", "-s", id, devsession.Label(a.Bin, dir), "--cwd", dir, "--focus=false", "--", path},
			a.Args,
		)
		_, _ = r.Output(ctx, Bin, argv...)
	}
	return id, nil
}

// Attach switches a Rex client to the session. client names the client to
// drive ($REX_CLIENT when Rex set it); empty targets the first connected app
// (MacClient), or leaves the choice to Rex when none is listed. The Mac app
// accepts the action only with Remote Control turned on.
func Attach(ctx context.Context, r Runner, client, sessionID string) error {
	if client == "" {
		client, _ = MacClient(ctx, r) // unlisted: let rex pick
	}
	var argv []string
	if client != "" {
		argv = append(argv, "-C", client)
	}
	argv = append(argv, "do", "session.select", "session_id="+sessionID)
	if _, err := r.Output(ctx, Bin, argv...); err != nil {
		return fmt.Errorf("switch rex to session %s: %w (turn on Remote Control in Rex's General settings, "+
			"or pick the session in Rex's session picker)", sessionID, err)
	}
	return nil
}
