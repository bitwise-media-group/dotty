// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package mise

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DotfileTargets returns configured targets, including long-form tables mise
// may write after a user edits a declaration.
func (c *Client) DotfileTargets() (map[string]bool, error) {
	fragments, err := Fragments(c.Dir)
	if err != nil {
		return nil, err
	}
	files := append([]string{ConfigPath(c.Dir)}, fragments...)
	targets := make(map[string]bool)
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		table := ""
		for line := range strings.Lines(string(data)) {
			trimmed := strings.TrimSpace(line)
			if header, ok := tableHeader(trimmed); ok {
				table = header
				if target, ok := strings.CutPrefix(header, "dotfiles."); ok {
					targets[target] = true
				}
			} else if table == "dotfiles" {
				if target, ok := entryKey(trimmed); ok {
					targets[target] = true
				}
			}
		}
	}
	return targets, nil
}

// RegisterDotfiles adds repository deployments without replacing user-edited
// entries, and preserves the config's permissions and unrelated content.
func (c *Client) RegisterDotfiles(lines []string) error {
	path := ConfigPath(c.Dir)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	data, n := MergeEntries(data, "dotfiles", lines, "dotty: registered home tree")
	if n == 0 {
		return nil
	}
	return writeConfig(path, data)
}

// PruneMissingDotfiles removes the one-line [dotfiles] entries whose source
// lies under one of roots — the trees dotty renders and registers — but no
// longer exists, such as a render that moved from the shared tree into the
// profile. mise refuses to apply anything while one configured source is
// missing, so these must go before the next apply. Entries outside roots are
// the user's and stay, as do long-form [dotfiles."<target>"] tables, which
// mise writes when a user edits an entry. It returns the pruned targets.
func (c *Client) PruneMissingDotfiles(roots ...string) ([]string, error) {
	path := ConfigPath(c.Dir)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}
	data, pruned := dropMissingSources(data, roots, home)
	if len(pruned) == 0 {
		return nil, nil
	}
	return pruned, writeConfig(path, data)
}

// dropMissingSources removes the one-line [dotfiles] entries whose source
// sits under one of roots and does not exist, and returns the document with
// the targets removed.
func dropMissingSources(data []byte, roots []string, home string) ([]byte, []string) {
	var out bytes.Buffer
	var pruned []string
	table := ""
	for line := range strings.Lines(string(data)) {
		trimmed := strings.TrimSpace(line)
		if header, ok := tableHeader(trimmed); ok {
			table = header
		} else if key, ok := entryKey(trimmed); ok && table == "dotfiles" {
			if source, ok := entrySource(trimmed); ok {
				source = expandHome(source, home)
				if within(source, roots) && !exists(source) {
					pruned = append(pruned, key)
					continue
				}
			}
		}
		out.WriteString(line)
	}
	if len(pruned) == 0 {
		return data, nil
	}
	return out.Bytes(), pruned
}

// within reports whether path is one of roots or lies below one.
func within(path string, roots []string) bool {
	for _, root := range roots {
		if path == root || strings.HasPrefix(path, root+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// entrySource returns the source of a one-line dotfiles entry, written either
// `"<target>" = "<source>"` or `"<target>" = { source = "<source>", … }`.
func entrySource(trimmed string) (string, bool) {
	_, rest, ok := readKey(trimmed)
	if !ok {
		return "", false
	}
	rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rest), "="))
	if inline, ok := strings.CutPrefix(rest, "{"); ok {
		_, after, found := strings.Cut(inline, "source")
		if !found {
			return "", false
		}
		rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(after), "="))
	}
	quoted, err := strconv.QuotedPrefix(rest)
	if err != nil {
		return "", false
	}
	source, err := strconv.Unquote(quoted)
	if err != nil {
		return "", false
	}
	return source, true
}

// expandHome resolves a leading ~/ against home, the way mise reads sources.
func expandHome(path, home string) string {
	if rel, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(home, rel)
	}
	return path
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// DotfilesRoot sets the capture root for new files to the repository's home
// tree. A home-relative root is portable and gives mise an absolute source
// after expansion, so newly captured symlinks resolve from any directory.
func (c *Client) DotfilesRoot(root string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve dotfiles root: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home directory: %w", err)
	}
	if rel, ok := strings.CutPrefix(root, home+string(filepath.Separator)); ok {
		root = "~/" + filepath.ToSlash(rel)
	}
	path := ConfigPath(c.Dir)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	data, _ = MergeEntries(data, "settings.dotfiles", []string{fmt.Sprintf("root = %q", root)},
		"dotty: capture new dotfiles in the repository")
	return writeConfig(path, data)
}
