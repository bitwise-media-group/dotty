// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package rex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
)

// Theme names: the Ghostty theme files dotty ships under
// ~/.config/rex/themes, which Rex imports under their file names.
const (
	DarkTheme  = "cyberdream"
	LightTheme = "cyberdream-light"
)

// ErrNoClient reports that no Rex app is connected to the server, so there
// is no client to apply the theme to.
var ErrNoClient = errors.New("no rex app connected")

// Setup applies dotty's appearance to the Rex app: it imports the cyberdream
// themes from themesDir (Rex puts each in the palette slot matching its
// appearance, and importing a theme it already has reuses it, so a re-run
// converges), follows the system appearance, and tints the interface with
// the theme. The Mac app accepts these client actions only with Remote
// Control on; failures come back wrapped for the caller to turn into manual
// steps.
func Setup(ctx context.Context, r Runner, themesDir string) error {
	client, err := MacClient(ctx, r)
	if err != nil {
		return err
	}
	steps := [][]string{
		{"client.theme.import", "path=" + filepath.Join(themesDir, LightTheme)},
		{"client.theme.import", "path=" + filepath.Join(themesDir, DarkTheme)},
		{"client.setting.interface.appearance.scheme", "value=auto"},
		{"client.setting.interface.appearance.tint", "value=true"},
	}
	for _, step := range steps {
		argv := append([]string{"-C", client, "do"}, step...)
		if _, err := r.Output(ctx, Bin, argv...); err != nil {
			return fmt.Errorf("rex %s: %w", step[0], err)
		}
	}
	if _, err := r.Output(ctx, Bin, "config", "reload"); err != nil {
		return fmt.Errorf("rex config reload: %w", err)
	}
	return nil
}

// SetupTerminfo runs `rex terminfo setup`: it installs the xterm-rex entry
// (the same bytes the profile links into ~/.terminfo, so linked copies stay
// unchanged) and writes Rex's ssh guard to ~/.config/rex/ssh_config, which
// the profile's ssh config includes. Rex terminals claim TERM=xterm-rex only
// once both are in place. It needs no app and no Remote Control.
func SetupTerminfo(ctx context.Context, r Runner) error {
	if _, err := r.Output(ctx, Bin, "terminfo", "setup"); err != nil {
		return fmt.Errorf("rex terminfo setup: %w", err)
	}
	return nil
}

// MacClient returns the id of the first app client connected to the Rex
// server. The quiet listing also carries the app's info-less control
// connection, so the JSON listing is read for the client that says it is an
// app.
func MacClient(ctx context.Context, r Runner) (string, error) {
	out, err := r.Output(ctx, Bin, "client", "ls", "--json")
	if err != nil {
		return "", fmt.Errorf("list rex clients: %w", err)
	}
	var list struct {
		Clients []struct {
			ClientID string `json:"client_id"`
			Info     struct {
				Kind string `json:"kind"`
			} `json:"info"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(out, &list); err != nil {
		return "", fmt.Errorf("parse rex clients: %w", err)
	}
	for _, c := range list.Clients {
		if c.Info.Kind == "app" {
			return c.ClientID, nil
		}
	}
	return "", ErrNoClient
}
