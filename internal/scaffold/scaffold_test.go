// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package scaffold

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// everything selects every component the manifest knows.
func everything() Answers {
	return Answers{
		ProfileName:  "test",
		ReposDir:     "/repos",
		Terminals:    []string{"ghostty", "rex"},
		AddOns:       []string{"nvim", "btop", "kubernetes", "lazygit", "lsd", "tmux", "yazi"},
		Agents:       []string{"claude-code", "codex", "opencode", "antigravity", "grok", "openclaude", "pi"},
		SecurityKeys: true,
		HushLogin:    true,
	}
}

// TestManifestMatchesEmbed catches drift in both directions: manifest entries
// pointing at nothing, and embedded files no component claims.
func TestManifestMatchesEmbed(t *testing.T) {
	claimed := map[string]bool{sharedDoc: true}
	for _, c := range manifest {
		for _, prefix := range c.Prefixes {
			if _, err := fs.Stat(templateFS, prefix); err != nil {
				t.Errorf("component %s: prefix %s not embedded: %v", c.ID, prefix, err)
				continue
			}
			_ = fs.WalkDir(templateFS, prefix, func(path string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					claimed[path] = true
				}
				return nil
			})
		}
		for src := range c.Renames {
			if _, err := fs.Stat(templateFS, src); err != nil {
				t.Errorf("component %s: rename source %s not embedded: %v", c.ID, src, err)
			}
			claimed[src] = true
		}
		if c.Mise != "" {
			if _, err := fs.Stat(templateFS, c.Mise); err != nil {
				t.Errorf("component %s: mise fragment %s not embedded: %v", c.ID, c.Mise, err)
			}
			claimed[c.Mise] = true
		}
	}

	_ = fs.WalkDir(templateFS, "template", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !claimed[path] {
			t.Errorf("embedded file %s is not claimed by any component", path)
		}
		return nil
	})

	sets := map[string]map[string]bool{"templated": templated, "executable": executable, "per-profile": perProfile,
		"keep-existing": keepExisting}
	for name, set := range sets {
		for path := range set {
			if _, err := fs.Stat(templateFS, path); err != nil {
				t.Errorf("%s entry %s not embedded: %v", name, path, err)
			}
		}
	}
}

func TestPlanDestinationsAreUnique(t *testing.T) {
	ops, err := Plan(everything())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	seen := make(map[string]bool)
	for _, op := range ops {
		if seen[op.Dst] {
			t.Errorf("destination %s produced twice", op.Dst)
		}
		seen[op.Dst] = true
	}
}

func TestPlanRejectsUnknownSelection(t *testing.T) {
	if _, err := Plan(Answers{AddOns: []string{"emacs"}}); err == nil {
		t.Fatal("Plan accepted an unknown add-on")
	}
}

func TestRenderEverything(t *testing.T) {
	for _, marketplace := range []bool{false, true} {
		a := everything()
		a.Marketplace = marketplace
		a.Harden = marketplace // exercise both toggles across the two passes

		ops, err := Plan(a)
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}
		repo, machineDir := t.TempDir(), t.TempDir()
		v := NewVars(a, "/home/x", repo)
		if err := Render(ops, repo, machineDir, v); err != nil {
			t.Fatalf("Render(marketplace=%v): %v", marketplace, err)
		}

		assertRenderedOps(t, ops, repo, machineDir)

		// The strict-JSON agent config must parse in both marketplace branches,
		// and only carry the bitwise marketplace when asked for.
		data, err := os.ReadFile(filepath.Join(machineDir, "home/.config/claude/settings.json"))
		if err != nil {
			t.Fatal(err)
		}
		var settings map[string]any
		if err := json.Unmarshal(data, &settings); err != nil {
			t.Fatalf("claude settings.json (marketplace=%v) is not valid JSON: %v", marketplace, err)
		}
		if _, has := settings["extraKnownMarketplaces"]; has != marketplace {
			t.Errorf("extraKnownMarketplaces present=%v, want %v", has, marketplace)
		}
		assertOpenClaudeDefaults(t, machineDir, settings)
		grok, err := os.ReadFile(filepath.Join(machineDir, "home/.config/grok/config.toml"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(grok, []byte(`name = "bitwise"`)) != marketplace {
			t.Errorf("grok bitwise marketplace present != %v", marketplace)
		}

		assertHardenToggles(t, machineDir, settings, grok, marketplace)
		assertPiConfig(t, machineDir, v, settings, marketplace)

		// The machine env carries the per-machine values the repo no longer does.
		env, err := os.ReadFile(filepath.Join(machineDir, "env.zsh"))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			`REPOS_DIR="/repos"`, "EDITOR=nvim", "CODEX_HOME", `OPENCLAUDE_CONFIG_DIR="${XDG_CONFIG_HOME}/openclaude"`,
			`PI_CODING_AGENT_DIR="${XDG_CONFIG_HOME}/pi"`, "PI_SKIP_VERSION_CHECK=1",
		} {
			if !bytes.Contains(env, []byte(want)) {
				t.Errorf("env.zsh missing %s:\n%s", want, env)
			}
		}
		gitcfg, err := os.ReadFile(filepath.Join(machineDir, "security-keys.gitconfig"))
		if err != nil || !bytes.Contains(gitcfg, []byte("format = ssh")) {
			t.Errorf("security-keys.gitconfig missing signing block (securityKeys=true): %v", err)
		}
	}
}

// assertRenderedOps checks every planned op landed in the right root with
// the right mode, no template residue, and no machine-varying bytes in the
// shared repository.
func assertRenderedOps(t *testing.T, ops []FileOp, repo, machineDir string) {
	t.Helper()
	for _, op := range ops {
		root := repo
		if op.PerProfile {
			root = machineDir
		}
		path := filepath.Join(root, op.Dst)
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatalf("missing output %s: %v", op.Dst, err)
		}
		if op.LinkTo != "" {
			if info.Mode()&os.ModeSymlink == 0 {
				t.Errorf("%s: want symlink", op.Dst)
			}
			continue
		}
		if op.Mode == 0o755 && info.Mode().Perm() != 0o755 {
			t.Errorf("%s: mode %o, want 755", op.Dst, info.Mode().Perm())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if op.Templated && bytes.Contains(data, []byte("{{")) {
			t.Errorf("%s: unrendered template residue", op.Dst)
		}
		if bytes.Contains(data, []byte("/Users/deavon")) {
			t.Errorf("%s: machine-specific path leaked", op.Dst)
		}
		if !op.PerProfile && bytes.Contains(data, []byte("/repos")) {
			t.Errorf("%s: ReposDir rendered into the shared repository", op.Dst)
		}
	}
}

// assertOpenClaudeDefaults checks OpenClaude renders Claude's settings
// defaults, including hardening and marketplace toggles, minus Claude's model
// pick: Claude Code pins Opus over its own default, while OpenClaude leaves
// the model to its provider, where Claude's model aliases may not exist.
func assertOpenClaudeDefaults(t *testing.T, machineDir string, settings map[string]any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(machineDir, "home/.config/openclaude/settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var openClaudeSettings map[string]any
	if err := json.Unmarshal(data, &openClaudeSettings); err != nil {
		t.Fatalf("openclaude settings.json is not valid JSON: %v", err)
	}
	if got := settings["model"]; got != "opus" {
		t.Errorf("claude model = %v, want opus", got)
	}
	modelKeys := []string{"model", "modelSettings"}
	claudeDefaults := maps.Clone(settings)
	for _, key := range modelKeys {
		if _, has := openClaudeSettings[key]; has {
			t.Errorf("openclaude must leave %s to its provider", key)
		}
		delete(claudeDefaults, key)
	}
	claudeJSON, err := json.Marshal(claudeDefaults)
	if err != nil {
		t.Fatal(err)
	}
	openClaudeJSON, err := json.Marshal(openClaudeSettings)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(claudeJSON, openClaudeJSON) {
		t.Error("openclaude settings differ from Claude's defaults beyond the model pick")
	}
}

func TestAgentOf(t *testing.T) {
	cases := []struct {
		dst, want string
	}{
		{"home/.config/claude/settings.json", "claude"},
		{"home/.config/openclaude/settings.json", "openclaude"},
		{"home/.config/pi/dotty/sandbox.json", "pi"},
		{"home/.config/git", ""},
		{"env.zsh", ""},
		{"mise/conf.d/agent-pi.toml", ""},
	}
	for _, c := range cases {
		if got := agentOf(c.dst); got != c.want {
			t.Errorf("agentOf(%q) = %q, want %q", c.dst, got, c.want)
		}
	}
}

// assertHardenToggles checks that hardening gates each agent's confinement
// in its native config.
func assertHardenToggles(t *testing.T, machineDir string, settings map[string]any, grok []byte, harden bool) {
	t.Helper()
	if _, has := settings["sandbox"]; has != harden {
		t.Errorf("claude sandbox present=%v, want %v", has, harden)
	}
	if bytes.Contains(grok, []byte("\nprofile = \"dotfiles\"")) != harden {
		t.Errorf("grok sandbox profile present != %v", harden)
	}
	codex, err := os.ReadFile(filepath.Join(machineDir, "home/.config/codex/dotty.config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(codex, []byte("\n[sandbox_workspace_write]")) != harden {
		t.Errorf("codex sandbox_workspace_write present != %v", harden)
	}
	if bytes.Contains(codex, []byte("hooks.PreToolUse")) != harden {
		t.Errorf("codex PreToolUse hook present != %v", harden)
	}
	if !bytes.Contains(codex, []byte("approval_policy")) {
		t.Error("codex approval_policy missing in both branches")
	}
	opencode, err := os.ReadFile(filepath.Join(machineDir, "home/.config/opencode/opencode.jsonc"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(opencode, []byte(`"permission"`)) != harden {
		t.Errorf("opencode permission block present != %v", harden)
	}
}

// assertPiConfig checks Pi's rendered config: strict JSON in both branches, the
// policy gate listed only when hardened, and srt settings that carry the
// worktrees root, deny writes to the dotfiles repository the gate is linked
// from, and otherwise copy Claude's sandbox lists exactly.
func assertPiConfig(t *testing.T, machineDir string, v Vars, claude map[string]any, harden bool) {
	t.Helper()
	var settings struct {
		Extensions        []string `json:"extensions"`
		SelfUpdateCommand []string `json:"selfUpdateCommand"`
	}
	data := readRendered(t, machineDir, "home/.config/pi/settings.json")
	if err := json.Unmarshal([]byte(data), &settings); err != nil {
		t.Fatalf("pi settings.json (harden=%v) is not valid JSON: %v", harden, err)
	}
	if got := slices.Contains(settings.Extensions, "dotty/policy.ts"); got != harden {
		t.Errorf("pi policy extension listed = %v, want %v", got, harden)
	}
	if len(settings.SelfUpdateCommand) == 0 {
		t.Error("pi selfUpdateCommand missing")
	}

	var sandbox struct {
		Network struct {
			AllowedDomains []string `json:"allowedDomains"`
			DeniedDomains  []string `json:"deniedDomains"`
		} `json:"network"`
		Filesystem struct {
			AllowWrite []string `json:"allowWrite"`
			DenyRead   []string `json:"denyRead"`
			DenyWrite  []string `json:"denyWrite"`
		} `json:"filesystem"`
	}
	data = readRendered(t, machineDir, "home/.config/pi/dotty/sandbox.json")
	if err := json.Unmarshal([]byte(data), &sandbox); err != nil {
		t.Fatalf("pi dotty/sandbox.json is not valid JSON: %v", err)
	}
	if len(sandbox.Network.AllowedDomains) == 0 || sandbox.Network.DeniedDomains == nil {
		t.Error("pi sandbox.json lacks srt's required network lists")
	}
	if !slices.Contains(sandbox.Filesystem.AllowWrite, v.WorktreesAbs) {
		t.Errorf("pi sandbox allowWrite missing the worktrees root %s", v.WorktreesAbs)
	}
	for _, want := range []string{"~/.ssh", "**/.env*", "~/.config/pi", v.DotfilesDir} {
		if !slices.Contains(sandbox.Filesystem.DenyWrite, want) {
			t.Errorf("pi sandbox denyWrite missing %s", want)
		}
	}
	if !slices.Contains(sandbox.Filesystem.DenyRead, "~/.ssh") {
		t.Error("pi sandbox denyRead missing the credential set")
	}
	if harden {
		assertPiSandboxMatchesClaude(t, data, claude)
	}
}

// assertPiSandboxMatchesClaude pins Pi's srt settings to Claude's sandbox
// block, list for list, so an edit to one cannot silently skip the other.
// denyWrite is the exception: Pi's adds the paths that protect its gate.
func assertPiSandboxMatchesClaude(t *testing.T, piSandbox string, claude map[string]any) {
	t.Helper()
	var pi map[string]any
	if err := json.Unmarshal([]byte(piSandbox), &pi); err != nil {
		t.Fatal(err)
	}
	lists := func(root map[string]any, section string) map[string]any {
		m, _ := root[section].(map[string]any)
		return m
	}
	claudeSandbox, _ := claude["sandbox"].(map[string]any)
	for _, c := range []struct{ section, key string }{
		{"network", "allowedDomains"},
		{"network", "allowUnixSockets"},
		{"network", "allowMachLookup"},
		{"network", "allowLocalBinding"},
		{"filesystem", "allowWrite"},
		{"filesystem", "denyRead"},
		{"filesystem", "allowRead"},
	} {
		got, want := lists(pi, c.section)[c.key], lists(claudeSandbox, c.section)[c.key]
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		if want == nil || !bytes.Equal(gotJSON, wantJSON) {
			t.Errorf("pi sandbox %s.%s = %s, want Claude's %s", c.section, c.key, gotJSON, wantJSON)
		}
	}
	piDeny, _ := lists(pi, "filesystem")["denyWrite"].([]any)
	claudeDeny, _ := lists(claudeSandbox, "filesystem")["denyWrite"].([]any)
	for _, want := range claudeDeny {
		if !slices.Contains(piDeny, want) {
			t.Errorf("pi sandbox denyWrite missing Claude's %v", want)
		}
	}
}

func TestRenderSharedDocLinks(t *testing.T) {
	a := Answers{ProfileName: "t", ReposDir: "/r", Agents: []string{"codex", "grok", "claude-code", "openclaude", "pi"}}
	ops, err := Plan(a)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	repo := t.TempDir()
	if err := Render(ops, repo, t.TempDir(), NewVars(a, "/home/x", repo)); err != nil {
		t.Fatalf("Render: %v", err)
	}

	// claude is primary; the others resolve to its file through relative links.
	primary, err := os.ReadFile(filepath.Join(repo, "home/.config/claude/CLAUDE.md"))
	if err != nil {
		t.Fatalf("primary doc: %v", err)
	}
	for _, doc := range []string{
		"home/.config/codex/AGENTS.md", "home/.config/grok/AGENTS.md", "home/.config/openclaude/CLAUDE.md",
		"home/.config/pi/AGENTS.md",
	} {
		info, err := os.Lstat(filepath.Join(repo, doc))
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s: want symlink, got %v, %v", doc, info, err)
		}
		got, err := os.ReadFile(filepath.Join(repo, doc))
		if err != nil || !bytes.Equal(got, primary) {
			t.Fatalf("%s does not resolve to the primary doc: %v", doc, err)
		}
	}
}

func TestRenderOpenClaudeWithoutClaude(t *testing.T) {
	a := Answers{ProfileName: "t", ReposDir: "/r", Agents: []string{"openclaude"}, Harden: true, Marketplace: true}
	ops, err := Plan(a)
	if err != nil {
		t.Fatal(err)
	}
	repo, profile := t.TempDir(), t.TempDir()
	if err := Render(ops, repo, profile, NewVars(a, "/home/x", repo)); err != nil {
		t.Fatal(err)
	}
	assertRenderedOps(t, ops, repo, profile)
	for _, root := range []string{repo, profile} {
		if _, err := os.Stat(filepath.Join(root, "home/.config/claude")); !os.IsNotExist(err) {
			t.Errorf("OpenClaude-only selection created Claude config: %v", err)
		}
	}
	for _, rel := range []string{
		"home/.config/openclaude/CLAUDE.md",
		"home/.config/openclaude/themes/cyberdream.json",
		"home/.config/oh-my-posh/claude.yaml",
	} {
		if _, err := os.Stat(filepath.Join(repo, rel)); err != nil {
			t.Errorf("missing OpenClaude dependency %s: %v", rel, err)
		}
	}
	settings, err := os.ReadFile(filepath.Join(profile, "home/.config/openclaude/settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(settings, []byte(`"sandbox"`)) || !bytes.Contains(settings, []byte(`"extraKnownMarketplaces"`)) {
		t.Error("OpenClaude-only selection missing hardening or marketplace")
	}
	env, err := os.ReadFile(filepath.Join(profile, "env.zsh"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(env, []byte(`export OPENCLAUDE_CONFIG_DIR="${XDG_CONFIG_HOME}/openclaude"`)) ||
		bytes.Contains(env, []byte(`export CLAUDE_CONFIG_DIR=`)) {
		t.Error("OpenClaude-only selection has incorrect config environment")
	}
	dirs, err := Unfold(a)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(dirs, ".config/openclaude") {
		t.Error("OpenClaude config must remain a real directory for runtime state")
	}
}

// renderWorktrees renders everything (hardened, so the sandbox grants are
// present) with the given worktree setting and returns the repo and machine
// render roots.
func renderWorktrees(t *testing.T, worktrees string) (repo, machine string) {
	t.Helper()
	a := everything()
	a.Worktrees = worktrees
	a.Harden = true
	ops, err := Plan(a)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	repo, machine = t.TempDir(), t.TempDir()
	if err := Render(ops, repo, machine, NewVars(a, "/home/x", repo)); err != nil {
		t.Fatalf("Render: %v", err)
	}
	return repo, machine
}

// readRendered returns the rendered file root/rel.
func readRendered(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestRenderWorktreesAbsolute pins the shared-root layouts — the default and
// any other absolute root: explicit sandbox paths, a gitdir include for the
// root, and a gitignore listing only the legacy in-repo .worktrees/ (kept so
// leftovers from before the move do not surface as untracked).
func TestRenderWorktreesAbsolute(t *testing.T) {
	cases := []struct {
		name, setting, abs string
	}{
		{"default shared root", "", "/home/x/.local/share/dotty/worktrees"},
		{"custom absolute root", "~/.cache/agent/worktrees", "/home/x/.cache/agent/worktrees"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo, machine := renderWorktrees(t, c.setting)
			got := readRendered(t, machine, "worktrees.gitconfig")
			if !strings.Contains(got, "gitdir:"+c.abs+"/**") || !strings.Contains(got, "gitdir:**/.git/worktrees/**") {
				t.Errorf("worktrees.gitconfig:\n%s", got)
			}
			ignore := readRendered(t, repo, "home/.config/git/ignore")
			if !strings.Contains(ignore, "\n.worktrees/\n") || strings.Contains(ignore, c.abs) {
				t.Errorf("gitignore should list only the legacy .worktrees/:\n%s", ignore)
			}
			codexCfg := readRendered(t, machine, "home/.config/codex/dotty.config.toml")
			if !strings.Contains(codexCfg, `"`+c.abs+`",`) {
				t.Error("codex writable_roots missing the absolute root")
			}
			settings := readRendered(t, machine, "home/.config/claude/settings.json")
			if !strings.Contains(settings, `"`+c.abs+`",`) {
				t.Error("claude allowWrite missing the absolute root")
			}
		})
	}
}

// TestRenderWorktreesDefaultWiring pins what the default setting renders
// beyond the layout: the exported location and the claude hook commands.
func TestRenderWorktreesDefaultWiring(t *testing.T) {
	_, machine := renderWorktrees(t, "")
	got := readRendered(t, machine, "env.zsh")
	if !strings.Contains(got, `DOTTY_WORKTREES="~/.local/share/dotty/worktrees"`) {
		t.Errorf("env.zsh missing DOTTY_WORKTREES:\n%s", got)
	}
	settings := readRendered(t, machine, "home/.config/claude/settings.json")
	for _, hook := range []string{`"dotty git worktree add"`, `"dotty git worktree remove --yes"`} {
		if !strings.Contains(settings, hook) {
			t.Errorf("claude settings missing hook command %s", hook)
		}
	}
}

// TestRenderWorktreesRelative pins the repo-relative layout: it rides the
// ReposDir sandbox grants, so no explicit sandbox path, and lands in the
// shared gitignore exactly once.
func TestRenderWorktreesRelative(t *testing.T) {
	repo, machine := renderWorktrees(t, ".worktrees")
	got := readRendered(t, machine, "worktrees.gitconfig")
	if !strings.Contains(got, "gitdir:**/.git/worktrees/**") || strings.Contains(got, "includeIf \"gitdir:/") {
		t.Errorf("worktrees.gitconfig:\n%s", got)
	}
	if got := readRendered(t, repo, "home/.config/git/ignore"); strings.Count(got, "\n.worktrees/\n") != 1 {
		t.Errorf("gitignore should list .worktrees/ exactly once:\n%s", got)
	}
	codexCfg := readRendered(t, machine, "home/.config/codex/dotty.config.toml")
	if strings.Contains(codexCfg, `".worktrees`) || strings.Contains(codexCfg, "agent/worktrees") {
		t.Error("codex writable_roots should not carry a relative worktree path")
	}
	settings := readRendered(t, machine, "home/.config/claude/settings.json")
	if got := settings; !strings.Contains(got, `"Edit(**/.worktrees/**)"`) {
		t.Errorf("claude Edit rule missing:\n%.400s", got)
	}
	opencodeCfg := readRendered(t, machine, "home/.config/opencode/opencode.jsonc")
	if !strings.Contains(opencodeCfg, `"**/.worktrees": "allow"`) {
		t.Error("opencode matrix missing worktree allow")
	}
	if got := readRendered(t, machine, "env.zsh"); !strings.Contains(got, `DOTTY_WORKTREES=".worktrees"`) {
		t.Errorf("env.zsh missing DOTTY_WORKTREES:\n%s", got)
	}

	repo, _ = renderWorktrees(t, "wt")
	if got := readRendered(t, repo, "home/.config/git/ignore"); !strings.Contains(got, "\n.worktrees/\n") ||
		!strings.Contains(got, "\nwt/\n") {
		t.Errorf("gitignore should list the legacy and configured dirs:\n%s", got)
	}
}

// TestPrunePerProfileRemovesOrphans pins the re-render cleanup: renders left
// at destinations the plan no longer produces — a template relocation like
// ~/.claude/settings.json → ~/.config/claude/settings.json, or a deselected
// agent — are removed along with the directories they emptied, while planned
// renders survive.
func TestPrunePerProfileRemovesOrphans(t *testing.T) {
	a := everything()
	ops, err := Plan(a)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	repo, profileDir := t.TempDir(), t.TempDir()
	if err := Render(ops, repo, profileDir, NewVars(a, "/home/x", repo)); err != nil {
		t.Fatalf("Render: %v", err)
	}

	orphans := []string{
		filepath.Join("home", ".claude", "settings.json"), // pre-XDG location
		filepath.Join("home", ".grok", "sandbox.toml"),
		"git.gitconfig", // retired: now security-keys.gitconfig
	}
	for _, rel := range orphans {
		path := filepath.Join(profileDir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("stale render"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	pruned, err := PrunePerProfile(profileDir, ops)
	if err != nil {
		t.Fatalf("PrunePerProfile: %v", err)
	}
	slices.Sort(pruned)
	want := []string{"git.gitconfig", "home/.claude/settings.json", "home/.grok/sandbox.toml"}
	if !slices.Equal(pruned, want) {
		t.Errorf("pruned = %v, want %v", pruned, want)
	}
	for _, gone := range []string{
		filepath.Join(profileDir, "home", ".claude"), // emptied directory goes too
		filepath.Join(profileDir, "home", ".grok"),
		filepath.Join(profileDir, "git.gitconfig"),
	} {
		if _, err := os.Lstat(gone); err == nil {
			t.Errorf("%s survived the prune", gone)
		}
	}
	for _, op := range ops {
		if !op.PerProfile {
			continue
		}
		if _, err := os.Lstat(filepath.Join(profileDir, op.Dst)); err != nil {
			t.Errorf("planned render %s pruned: %v", op.Dst, err)
		}
	}

	// A second pass over the now-clean tree is a no-op, and a profile with no
	// home tree yet prunes nothing.
	if pruned, err := PrunePerProfile(profileDir, ops); err != nil || len(pruned) != 0 {
		t.Errorf("re-prune = %v, %v; want none", pruned, err)
	}
	if pruned, err := PrunePerProfile(t.TempDir(), ops); err != nil || len(pruned) != 0 {
		t.Errorf("prune without a home tree = %v, %v; want none", pruned, err)
	}
}

func TestAnswersRoundTrip(t *testing.T) {
	repo := t.TempDir()
	want := everything()
	if err := SaveAnswers(repo, want); err != nil {
		t.Fatalf("SaveAnswers: %v", err)
	}
	got, err := LoadAnswers(repo)
	if err != nil {
		t.Fatalf("LoadAnswers: %v", err)
	}
	if got.ProfileName != want.ProfileName || len(got.AddOns) != len(want.AddOns) ||
		len(got.Agents) != len(want.Agents) || got.SecurityKeys != want.SecurityKeys {
		t.Fatalf("round trip mismatch: %+v != %+v", got, want)
	}
}

// TestAnswerKeysSurviveFalsyAnswers is the --yes contract: a saved "no" or an
// answered-empty pick counts as answered after the round trip, while slices
// that were never collected (nil) do not.
func TestAnswerKeysSurviveFalsyAnswers(t *testing.T) {
	dir := t.TempDir()
	a := Answers{
		ProfileName: "test",
		ReposDir:    "~/Repos",
		AddOns:      []string{},
		Agents:      []string{},
		// Harden, ImportPackages, HushLogin, PIV stay zero: answered "no".
		// MacOSDefaults, DockApps, LockfilePlatforms and AllowedSerials stay
		// nil: never asked.
	}
	if err := SaveAnswers(dir, a); err != nil {
		t.Fatalf("SaveAnswers: %v", err)
	}
	_, keys, err := LoadAnswersWithKeys(dir)
	if err != nil {
		t.Fatalf("LoadAnswersWithKeys: %v", err)
	}
	answered := []struct {
		name string
		got  bool
	}{
		{"ReposDir", keys.ReposDir}, {"Repo", keys.Repo},
		{"AddOns", keys.AddOns}, {"Agents", keys.Agents},
		{"ImportPackages", keys.ImportPackages}, {"SecurityKeys", keys.SecurityKeys},
		{"Harden", keys.Harden}, {"Marketplace", keys.Marketplace},
		{"HushLogin", keys.HushLogin}, {"PIV", keys.PIV},
	}
	for _, k := range answered {
		if !k.got {
			t.Errorf("key %s: answered falsy value not reported as answered", k.name)
		}
	}
	if keys.MacOSDefaults || keys.DockApps || keys.LockfilePlatforms {
		t.Error("keys MacOSDefaults/DockApps/LockfilePlatforms: nil slice reported as answered")
	}
}

// TestAnswerKeysAbsentInLegacyDocument pins the other half of the contract: a
// document written before a question existed — or carrying an explicit null —
// does not answer it, so a --yes re-run still asks.
func TestAnswerKeysAbsentInLegacyDocument(t *testing.T) {
	dir := t.TempDir()
	// wallpaper is a retired question; documents carrying it still load.
	doc := `{"profile":"test","reposDir":"~/Repos","addons":["tmux"],"macosDefaults":null,"wallpaper":""}`
	if err := os.WriteFile(filepath.Join(dir, AnswersFile), []byte(doc), 0o644); err != nil {
		t.Fatalf("write %s: %v", AnswersFile, err)
	}
	got, keys, err := LoadAnswersWithKeys(dir)
	if err != nil {
		t.Fatalf("LoadAnswersWithKeys: %v", err)
	}
	if !keys.ReposDir || !keys.AddOns {
		t.Errorf("stored keys not reported as answered: %+v", keys)
	}
	if keys.Harden || keys.SecurityKeys || keys.DockApps || keys.PIV {
		t.Errorf("missing keys reported as answered: %+v", keys)
	}
	if keys.MacOSDefaults {
		t.Error("key MacOSDefaults: null value reported as answered")
	}
	if !slices.Equal(got.AddOns, []string{"tmux"}) {
		t.Errorf("answers not loaded alongside keys: %+v", got)
	}
	// Ghostty was core before terminals became a question, so a document
	// that predates it keeps Ghostty while still reporting it unanswered.
	if keys.Terminals || !slices.Equal(got.Terminals, []string{"ghostty"}) {
		t.Errorf("legacy document: Terminals = %v (answered %v), want [ghostty] (unanswered)",
			got.Terminals, keys.Terminals)
	}
	// Hush login defaults on, so a document that predates the question reads
	// as yes while still reporting it unanswered.
	if keys.HushLogin || !got.HushLogin {
		t.Errorf("legacy document: HushLogin = %v (answered %v), want true (unanswered)", got.HushLogin, keys.HushLogin)
	}
}

// TestPlanHushLoginPerProfile pins where ~/.hushlogin comes from: the
// profile's own home tree, and only when the profile answers yes — the
// shared tree would hand it to every profile of the repository.
func TestPlanHushLoginPerProfile(t *testing.T) {
	for _, hush := range []bool{false, true} {
		a := Answers{ProfileName: "test", ReposDir: "/repos", HushLogin: hush}
		ops, err := Plan(a)
		if err != nil {
			t.Fatalf("Plan(hushLogin=%v): %v", hush, err)
		}
		i := slices.IndexFunc(ops, func(op FileOp) bool { return op.Dst == "home/.hushlogin" })
		if (i >= 0) != hush {
			t.Fatalf("Plan(hushLogin=%v) renders home/.hushlogin = %v", hush, i >= 0)
		}
		if hush && !ops[i].PerProfile {
			t.Error("home/.hushlogin renders into the shared repository, want the profile")
		}
	}
}

func TestUnfoldCoversAgentStateDirs(t *testing.T) {
	dirs, err := Unfold(everything())
	if err != nil {
		t.Fatalf("Unfold: %v", err)
	}
	for _, want := range []string{
		".config", ".config/claude", ".config/grok", ".config/codex", ".config/pi", ".config/pi/dotty", ".ssh",
	} {
		if !slices.Contains(dirs, want) {
			t.Errorf("Unfold missing %s (got %v)", want, dirs)
		}
	}
}

// TestRenderKeepsProfileGitconfig pins the profile's git overrides as
// user-owned: the first render seeds profile.gitconfig, a re-render leaves
// the user's edits alone, while security-keys.gitconfig is rewritten.
func TestRenderKeepsProfileGitconfig(t *testing.T) {
	a := Answers{ProfileName: "t", ReposDir: "/r"}
	ops, err := Plan(a)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	repo, profileDir := t.TempDir(), t.TempDir()
	vars := NewVars(a, "/home/x", repo)
	if err := Render(ops, repo, profileDir, vars); err != nil {
		t.Fatalf("Render: %v", err)
	}

	overrides := filepath.Join(profileDir, "profile.gitconfig")
	signing := filepath.Join(profileDir, "security-keys.gitconfig")
	if _, err := os.Stat(overrides); err != nil {
		t.Fatalf("profile.gitconfig not seeded: %v", err)
	}
	const custom = "[user]\n\tsigningKey = mine\n"
	for _, path := range []string{overrides, signing} {
		if err := os.WriteFile(path, []byte(custom), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := Render(ops, repo, profileDir, vars); err != nil {
		t.Fatalf("re-Render: %v", err)
	}
	if got, err := os.ReadFile(overrides); err != nil || string(got) != custom {
		t.Errorf("profile.gitconfig = %q, %v; want the user's edit kept", got, err)
	}
	if got, err := os.ReadFile(signing); err != nil || string(got) == custom {
		t.Errorf("security-keys.gitconfig = %q, %v; want it re-rendered", got, err)
	}
}
