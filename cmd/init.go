// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/bitwise-media-group/dotty/internal/cli"
	"github.com/bitwise-media-group/dotty/internal/fnox"
	"github.com/bitwise-media-group/dotty/internal/fonts"
	"github.com/bitwise-media-group/dotty/internal/git"
	"github.com/bitwise-media-group/dotty/internal/linker"
	"github.com/bitwise-media-group/dotty/internal/macos"
	"github.com/bitwise-media-group/dotty/internal/mise"
	"github.com/bitwise-media-group/dotty/internal/privdot"
	"github.com/bitwise-media-group/dotty/internal/profile"
	"github.com/bitwise-media-group/dotty/internal/scaffold"
	"github.com/bitwise-media-group/dotty/internal/signingkey"
	"github.com/bitwise-media-group/dotty/internal/tui"
	"github.com/bitwise-media-group/dotty/internal/wizard"
)

var initFlags = wizard.Flags{}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Scaffold a new dotfiles repository and set up this machine.",
	Long: `Create a dotfiles repository from the template embedded in dotty, driven by
a short wizard: where repositories live, which optional tools and coding
agents to include, which terminals (ghostty, rex) to install, and whether to
seed the packages from what is installed. oh-my-posh, vivid, zsh, and git
config are always included.

Nothing is written until a summary is confirmed. init then renders the
repository — including the profile (answers, the mise package directory,
and the per-profile renders of anything machine-class-specific) under
profiles/<name>, so
profiles travel with the repo and are shared across machines of the same
class — stages it with git (the first commit is left for you to sign), links
the home/ tree into your home directory and ~/.config/mise to the profile's
packages, activates the profile (the active-profile symlink is the only
machine-local state), installs mise into ~/.local/bin when the machine has
none, installs the profile's tools and packages through mise, makes the
brewed zsh the login shell, applies the chosen macOS defaults groups (on
macOS), and installs the lobe-icons glyph font. Files already in the way of a link are resolved per
--on-conflict, and legacy files that shadow the rendered configuration from
outside any link site (~/.gitconfig, ~/.zshrc and the other bare zsh startup
files) are retired; backups land under $XDG_DATA_HOME/dotty/backups and are
restorable with dotty dotfiles restore.

Re-running init against an existing repository and profile walks the same
interview again with the stored answers as the defaults, so a machine class
can be extended (or trimmed) later; keeping every answer re-renders and
re-links idempotently, and a repository in the legacy layout is migrated to
the current one. Without a terminal the stored answers are taken as-is, so
scripted re-runs never prompt. With --yes a re-run reuses every stored
answer and skips the confirmation summary, asking only which profile to use
plus any question the stored profile predates. A new machine adopts a fresh
clone the same way — run init from inside it, or point --repo at it.`,
	Example: `  dotty init
  dotty init --repo ~/Repos/dotfiles --terminals=ghostty,rex --addons=tmux,lsd --agents=claude-code --yes`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		flags := interviewFlags(cmd, initFlags)
		if flags.ProfileName == "" {
			flags.ProfileName = rootFlags.Profile
		}
		return runInit(cmd.Context(), cli.System(), flags)
	},
}

func init() {
	initCmd.Flags().StringVar(&initFlags.ProfileName, "profile-name", "",
		"dotty profile to create (default machine name)")
	registerInterviewFlags(initCmd, &initFlags)
	rootCmd.AddCommand(initCmd)
}

// registerInterviewFlags binds the interview's flags — one per wizard
// question, plus the ones steering the steps that follow it — onto cmd. init
// and `dotty profile new` share the set because they run the same interview;
// only the profile name differs (--profile-name against --name), so each
// command registers that one itself.
func registerInterviewFlags(cmd *cobra.Command, flags *wizard.Flags) {
	cmd.Flags().StringVar(&flags.Repo, "repo", "",
		"dotfiles repository path (default <repos-dir>/dotfiles)")
	cmd.Flags().StringVar(&flags.ReposDir, "repos-dir", "",
		"directory your repositories live in (default ~/Repos)")
	cmd.Flags().StringVar(&flags.Description, "description", "", "short description of the profile")
	cmd.Flags().StringSliceVar(&flags.Terminals, "terminals", nil,
		"terminal emulators: ghostty,rex (default ghostty; empty for none)")
	cmd.Flags().StringSliceVar(&flags.AddOns, "addons", nil,
		"optional add-ons: nvim,btop,kubernetes,lazygit,lsd,tmux,yazi")
	cmd.Flags().StringSliceVar(&flags.Agents, "agents", nil,
		"coding agents: claude-code,codex,opencode,antigravity,grok,openclaude,pi")
	cmd.Flags().BoolVar(&flags.ImportPackages, "import-packages", false,
		"seed the profile's packages from the installed Homebrew formulae")
	cmd.Flags().StringSliceVar(&flags.LockfilePlatforms, "lockfile-platforms", nil,
		"platforms mise.lock covers: "+strings.Join(mise.Platforms, ",")+" (this machine's is always included)")
	cmd.Flags().BoolVar(&flags.Marketplace, "marketplace", false,
		"add the bitwise skills marketplace to the selected agents")
	cmd.Flags().BoolVar(&flags.Harden, "harden", false,
		"confine the coding agents: sandbox, credential-read denies, ask-first permissions")
	cmd.Flags().BoolVar(&flags.SecurityKeys, "security-keys", false,
		"this machine class signs with hardware security keys")
	cmd.Flags().BoolVar(&flags.HushLogin, "hush-login", true,
		"render ~/.hushlogin to silence the login banner (--hush-login=false to keep it)")
	cmd.Flags().StringVar(&flags.GitName, "git-name", "", "git identity name for the private git config")
	cmd.Flags().StringVar(&flags.GitEmail, "git-email", "", "git identity email for the private git config")
	cmd.Flags().StringSliceVar(&flags.AllowedSerials, "allowed-serials", nil,
		"restrict the profile to these security-key serials")
	cmd.Flags().StringVar(&flags.Worktrees, "worktrees", "",
		"agent worktree location: an absolute path for one shared root (default ~/.local/share/dotty/worktrees) "+
			"or a directory name inside each repo")
	cmd.Flags().StringVar(&flags.PrivateRepo, "private-repo", "",
		"encrypted private dotfiles repository path (empty for none)")
	cmd.Flags().StringSliceVar(&flags.MacOSDefaults, "macos-defaults", nil,
		"macOS defaults groups to apply (see the wizard picklist; empty for none)")
	cmd.Flags().StringSliceVar(&flags.DockApps, "dock-apps", nil,
		"optional apps the dock defaults group pins: ghostty,rex,claude-code,codex (empty for none)")
	cmd.Flags().BoolVar(&flags.PIV, "piv", false, "require smart-card (PIV) login system-wide")
	cmd.Flags().BoolVar(&flags.SkipKeys, "skip-keys", false, "skip hardware key enrollment")
	cmd.Flags().StringVar(&flags.OnConflict, "on-conflict", "backup",
		"existing-file resolution: backup, adopt, skip, or fail")
	cmd.Flags().BoolVar(&flags.Yes, "yes", false,
		"skip the confirmation summary and reuse stored answers; only unanswered questions are asked")
	cmd.Flags().BoolVar(&flags.SkipFont, "skip-font", false, "skip the lobe-icons font download")
	cmd.Flags().BoolVar(&flags.SkipGit, "skip-git", false, "skip git init")
	cmd.Flags().BoolVar(&flags.SkipInstall, "skip-install", false,
		"skip installing the profile's tools and packages, the login shell, the Codex system config, "+
			"and the macOS defaults")
	for _, hidden := range []string{"skip-keys", "skip-font", "skip-git", "skip-install"} {
		_ = cmd.Flags().MarkHidden(hidden)
	}
}

// interviewFlags copies the command's flags for one run: --on-conflict keeps
// its documented default only when it was actually passed, so an interactive
// run that leaves it alone is asked about each conflicting file instead, and
// --hush-login (on by default) records whether it was passed so an unset
// flag leaves the question to the interview. The copy keeps a run's
// adjustments out of the package-level flag values.
func interviewFlags(cmd *cobra.Command, flags wizard.Flags) wizard.Flags {
	if !cmd.Flags().Changed("on-conflict") {
		flags.OnConflict = ""
	}
	flags.HushLoginSet = cmd.Flags().Changed("hush-login")
	return flags
}

// runInit is the whole init flow: the interview (every question, ending in
// the confirmation), then the actions — render, git, link, activate,
// install, identity, keys, font, PIV. Nothing is written before the confirmation,
// so backing out of any question leaves the machine untouched.
func runInit(ctx context.Context, ios cli.IOStreams, flags wizard.Flags) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home directory: %w", err)
	}
	iv, ok, err := collectInterview(ctx, ios, flags, home)
	if err != nil || !ok {
		return err
	}
	answers, repo := iv.answers, iv.repo

	configDir, err := cli.ConfigDir()
	if err != nil {
		return err
	}
	// Migrate before rendering: the prune below deletes the old per-profile
	// codex config.toml — the very content the legacy live symlink
	// dereferences to.
	if err := linker.MigrateCodexConfig(ios, home, configDir); err != nil {
		return err
	}

	runner := newRunner(ios)
	// mise first: the render imports packages through it, and a fresh
	// machine has no mise until dotty installs one.
	miseBin, err := mise.EnsureInstalled(ctx, runner, exec.LookPath, mise.Fetch, home)
	if err != nil {
		return err
	}
	pruned, err := scaffold.RenderRepository(ctx, ios, runner, answers, repo, home)
	if err != nil {
		return err
	}

	if !flags.SkipGit {
		if err := git.InitRepo(ctx, runner, repo); err != nil {
			return err
		}
	}

	// Link before activating: the live profile path is a symlink into the
	// repository, and Activate needs to see it.
	dotfilesClient := mise.New(runner, miseBin, mise.Dir(filepath.Join(scaffold.ProfilesDir(repo), answers.ProfileName)))
	report, backupDir, err := linker.LinkHomeMise(ctx, ios, answers, repo, home, flags.OnConflict, dotfilesClient)
	if err != nil {
		return err
	}
	linker.Summarize(ios, report, backupDir)
	linker.PruneSites(ios, home, pruned)

	if _, err := profile.Activate(configDir, answers.ProfileName); err != nil {
		return err
	}
	tui.Successf(ios, "Profile %s active", answers.ProfileName)
	if !flags.SkipInstall {
		// Before the fnox setup, so fnox — a core tool — is installed by then.
		client := mise.New(runner, miseBin, mise.Dir(profile.Dir(configDir, answers.ProfileName)))
		installProfileBestEffort(ctx, ios, client, answers, home)
		linkCodexSystemConfig(ctx, ios, home, configDir)
	}
	bootstrapFnoxBestEffort(ctx, ios, runner, answers, home)
	if !iv.hadAllowlist && len(answers.AllowedSerials) > 0 {
		tui.Successf(ios, "Profile %s allows only these security keys: %s",
			answers.ProfileName, strings.Join(answers.AllowedSerials, ", "))
	}

	// The private link runs before the identity write: when the private repo
	// provides ~/.config/private/git/config, the re-check sees it and skips
	// the write. Like the key plan, a failure here must not strand init.
	linkPrivateBestEffort(ctx, ios, answers, flags.OnConflict, home)
	if err := writeIdentityIfStillNeeded(ios, iv.identity, answers, home); err != nil {
		return err
	}
	if answers.SecurityKeys {
		// A canceled or failed hardware step must not strand init midway —
		// the machine is already rendered, linked, and active, and the key
		// verbs can finish the job later.
		if err := applyKeyPlan(ctx, ios, iv.plan, home); err != nil {
			tui.Warnf(ios, "Signing-key setup did not finish: %v (retry with dotty signing-key new / import)", err)
		}
	}

	if !flags.SkipFont {
		fonts.Install(ctx, ios, home)
	}

	macos.FinishSelections(ctx, ios, runner, answers.MacOSDefaults, answers.PIV)

	if slices.Contains(answers.EffectiveTerminals(), scaffold.TerminalRex) {
		tui.Infof(ios, "Rex: turn on Remote Control in Rex's General settings, then run dotty rex setup "+
			"to install its terminfo and ssh guard and apply the cyberdream themes.")
	}

	tui.Infof(ios, "Next: cd %s && git commit -m %q, then restart your terminal.", repo, "chore: initial dotfiles")
	return nil
}

// initInterview is everything the interview collects before init acts: the
// wizard answers, the resolved repository, the git identity, and the
// security-key plan.
type initInterview struct {
	answers      scaffold.Answers
	repo         string
	rerun        bool
	identity     gitIdentity
	plan         keyPlan
	hadAllowlist bool // the allowlist question was answered before this run
}

// collectInterview runs the whole interview — the wizard, the git identity,
// the security-key plan, and the confirmation summary as its last stop.
// Questions only, so ok=false (esc, or a declined summary) backs out with
// nothing written.
func collectInterview(ctx context.Context, ios cli.IOStreams, flags wizard.Flags,
	home string) (initInterview, bool, error) {
	var iv initInterview
	var err error
	if iv.answers, iv.repo, iv.rerun, err = wizard.Collect(ios, flags, home); err != nil {
		return iv, false, ignoreAborted(err)
	}
	if iv.identity, err = collectGitIdentity(ios, flags, iv.answers, home); err != nil {
		return iv, false, ignoreAborted(err)
	}
	iv.hadAllowlist = iv.answers.AllowedSerials != nil
	if iv.plan, err = collectKeyPlan(ctx, ios, flags, &iv.answers); err != nil {
		return iv, false, ignoreAborted(err)
	}
	if flags.Yes {
		return iv, true, nil
	}
	ok, err := wizard.ConfirmSummary(ios, iv.answers, iv.repo, iv.rerun)
	return iv, ok, err
}

// ignoreAborted turns esc during the interview into a clean back-out —
// nothing has been written yet — and keeps every other failure an error.
func ignoreAborted(err error) error {
	if errors.Is(err, tui.ErrAborted) {
		return nil
	}
	return err
}

// gitIdentity is the interview's git-identity answer; write is false when
// the private identity file already exists (it is never touched) or the
// user left the question unanswered.
type gitIdentity struct {
	name, email string
	write       bool
}

// collectGitIdentity asks for the git identity when the private identity
// file is missing and the flags leave it open; the write happens only after
// the summary is confirmed. A private repository that already carries the
// profile's git config makes the question moot — the link step provides the
// file. No terminal or a blank answer skips the file with a warning; esc
// backs out of init.
func collectGitIdentity(ios cli.IOStreams, flags wizard.Flags, answers scaffold.Answers,
	home string) (gitIdentity, error) {
	needed, err := git.NeedsIdentity(home)
	if err != nil || !needed {
		return gitIdentity{}, err
	}
	if privateRepoHasIdentity(answers, home) {
		tui.Infof(ios, "Git identity comes from the private repository (profile %s)", answers.ProfileName)
		return gitIdentity{}, nil
	}
	id := gitIdentity{name: flags.GitName, email: flags.GitEmail, write: true}
	if id.name == "" {
		if id.name, err = askIdentity(ios, "Git identity: your name?", "Ada Lovelace"); err != nil {
			return gitIdentity{}, err
		}
	}
	if id.name != "" && id.email == "" {
		if id.email, err = askIdentity(ios, "Git identity: your email?", "ada@example.com"); err != nil {
			return gitIdentity{}, err
		}
	}
	if id.name == "" || id.email == "" {
		tui.Warnf(ios, "No git identity configured; commits need %s (or pass --git-name/--git-email)",
			git.IdentityPath(home))
		id.write = false
	}
	return id, nil
}

// linkPrivateBestEffort links the profile's private repository during init,
// warning instead of failing — the machine is already rendered, linked, and
// active, and dotty private link finishes the job later.
func linkPrivateBestEffort(ctx context.Context, ios cli.IOStreams, answers scaffold.Answers,
	onConflict, home string) {
	repo := privateRepoFromAnswers(answers, home)
	if repo == "" {
		return
	}
	if !privdot.IsRepo(repo) {
		tui.Warnf(ios, "%s is not scaffolded yet; run dotty private init", repo)
		return
	}
	if err := runPrivateLink(ctx, ios, repo, answers.ProfileName, onConflict, false); err != nil {
		tui.Warnf(ios, "Private dotfiles not linked: %v (retry with dotty private link)", err)
	}
}

// writeIdentityIfStillNeeded writes the interview's git identity unless the
// private link just provided the identity file — the private copy wins.
func writeIdentityIfStillNeeded(ios cli.IOStreams, id gitIdentity, answers scaffold.Answers, home string) error {
	if !id.write {
		return nil
	}
	needed, err := git.NeedsIdentity(home)
	if err != nil || !needed {
		return err
	}
	return git.WriteIdentityFile(ios, id.name, id.email, answers.SecurityKeys, home)
}

// privateRepoHasIdentity reports whether the answers' private repository
// carries the profile's private git config (ciphertext or plaintext) — the
// file `dotty private link` provides at the identity path.
func privateRepoHasIdentity(answers scaffold.Answers, home string) bool {
	repo := privateRepoFromAnswers(answers, home)
	if repo == "" || !privdot.IsRepo(repo) {
		return false
	}
	rel, err := filepath.Rel(home, git.IdentityPath(home))
	if err != nil {
		return false
	}
	base := filepath.Join(privdot.HomeDir(repo, answers.ProfileName), rel)
	for _, path := range []string{base + privdot.CipherExt, base} {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

// askIdentity prompts for one identity field; no terminal means no answer,
// which the caller turns into a skip.
func askIdentity(ios cli.IOStreams, title, placeholder string) (string, error) {
	got, err := tui.Input(ios, title, placeholder, nil)
	if errors.Is(err, tui.ErrNotInteractive) {
		return "", nil
	}
	return got, err
}

// keyPlan is the security-key portion of the interview: which signing-key
// action applyKeyPlan runs once the summary is confirmed, and its input.
type keyPlan struct {
	action     string // "existing", "import", "new", or "" for none
	importPath string
	existing   []signingkey.KeyRef
}

// collectKeyPlan asks the security-key questions — how to set up a signing
// key, and whether to restrict the profile to specific keys — without doing
// any of it. Keys enrolled earlier (stubs in the private data dir, from a
// previous init, the legacy tooling, or a synced private repo) beat
// re-importing, filtered by the allowlist the profile will enforce; --yes
// reuses that enrollment the way a scripted re-run does, while with nothing
// on disk the question has no stored answer, so it is asked.
func collectKeyPlan(ctx context.Context, ios cli.IOStreams, flags wizard.Flags,
	answers *scaffold.Answers) (keyPlan, error) {
	var plan keyPlan
	if !answers.SecurityKeys || flags.SkipKeys {
		return plan, nil
	}
	dataDir, err := cli.DataDir()
	if err != nil {
		return plan, err
	}
	existing, err := existingKeyRefs(dataDir)
	if err != nil {
		return plan, err
	}
	if len(answers.AllowedSerials) > 0 {
		existing = slices.DeleteFunc(existing, func(ref signingkey.KeyRef) bool {
			return !slices.Contains(answers.AllowedSerials, ref.Serial)
		})
	}
	plan.existing = existing

	switch {
	case !ios.IsInteractive():
		if len(existing) > 0 {
			plan.action = "existing"
		}
		return plan, nil
	case flags.Yes && len(existing) > 0:
		plan.action = "existing"
	default:
		options := make([]tui.Option, 0, 4)
		if len(existing) > 0 {
			options = append(options, tui.Option{
				Label: fmt.Sprintf("use the profile's existing keys (%d on disk)", len(existing)),
				Value: "existing",
			})
		}
		options = append(options,
			tui.Option{Label: "import an existing resident-key stub", Value: "import"},
			tui.Option{Label: "create a new key on a YubiKey", Value: "new"},
			tui.Option{Label: "later (dotty signing-key new / import)", Value: "later"},
		)
		picked, err := tui.FuzzySelect(ios, "Set up a signing key on this machine?", options)
		if err != nil {
			return plan, err
		}
		switch picked {
		case "existing", "new":
			plan.action = picked
		case "import":
			path, err := tui.Input(ios, "Where are the key stubs?", "~/keys or a stub file", nil)
			if err != nil {
				return plan, err
			}
			if path == "" {
				break // no path, nothing to import
			}
			if path, err = cli.ExpandHome(path); err != nil {
				return plan, err
			}
			plan.action = "import"
			plan.importPath = path
		}
	}
	return plan, collectAllowlistAnswer(ctx, ios, answers)
}

// collectAllowlistAnswer asks whether to restrict the profile to specific
// security-key serials. The answer lands in answers.AllowedSerials, which
// the render persists with the rest of the profile; a non-nil list —
// including the answered-empty one a declined offer stores — means the
// question was answered before, so only a profile that has never been asked
// gets the offer.
func collectAllowlistAnswer(ctx context.Context, ios cli.IOStreams, answers *scaffold.Answers) error {
	if answers.AllowedSerials != nil {
		return nil
	}
	prompt := fmt.Sprintf("Restrict profile %s to specific security keys?", answers.ProfileName)
	ok, err := tui.Confirm(ios, prompt,
		"other keys are refused for signing, linking, enrollment, and import on this machine class")
	if err != nil {
		return err
	}
	if !ok {
		// Remember the "no" as an answered-empty allowlist (empty means
		// unrestricted) so re-runs stop asking; dotty security-key allow
		// can still restrict the profile later.
		answers.AllowedSerials = []string{}
		return nil
	}
	store, err := keyStore()
	if err != nil {
		return err
	}
	serials, err := pickAllowSerials(ctx, ios, store, *answers)
	if err != nil || len(serials) == 0 {
		return err
	}
	slices.Sort(serials)
	answers.AllowedSerials = serials
	return nil
}

// applyKeyPlan wires the hardware-key plumbing chosen during the interview:
// the dotty-ssh-askpass applet symlink OpenSSH PIN prompts route through
// (its basename is how dispatchArgs recognizes the invocation), then the
// planned signing-key action — existing stubs, an import, or a fresh
// enrollment — via the same flows the signing-key verbs run. It stays in
// cmd because those flows (enroll, import, trust) live with the signing-key
// verbs.
func applyKeyPlan(ctx context.Context, ios cli.IOStreams, plan keyPlan, home string) error {
	dataDir, err := cli.DataDir()
	if err != nil {
		return err
	}
	if err := linkAskpassApplet(ios, dataDir); err != nil {
		return err
	}
	switch plan.action {
	case "existing":
		return useExistingKeys(ctx, ios, home, plan.existing)
	case "import":
		return importSigningKeys(ctx, ios, plan.importPath, "", false)
	case "new":
		return enrollSigningKey(ctx, ios, "ed25519", "", "")
	}
	return nil
}

// linkAskpassApplet points the dotty-ssh-askpass applet symlink at the
// running binary; the basename is how dispatchArgs recognizes OpenSSH PIN
// prompts and routes them to pinentry-mac for keychain caching.
func linkAskpassApplet(ios cli.IOStreams, dataDir string) error {
	if err := cli.EnsureDir(dataDir, 0o700); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate dotty binary: %w", err)
	}
	askpass := filepath.Join(dataDir, "dotty-ssh-askpass")
	if existing, err := os.Readlink(askpass); err == nil && existing == self {
		return nil
	}
	if err := os.Remove(askpass); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("replace %s: %w", askpass, err)
	}
	if err := os.Symlink(self, askpass); err != nil {
		return fmt.Errorf("link %s: %w", askpass, err)
	}
	tui.Successf(ios, "Linked %s so pinentry-mac caches YubiKey PINs", askpass)
	return nil
}

// existingKeyRefs returns every signing-key stub on disk, filtered by the
// active profile's allowlist — the keys this machine can use without
// importing or enrolling anything.
func existingKeyRefs(dataDir string) ([]signingkey.KeyRef, error) {
	refs, err := signingkey.Scan(dataDir, nil, "")
	if err != nil {
		return nil, err
	}
	return filterAllowedRefs(refs)
}

// useExistingKeys wires the already-enrolled keys in: trust them so git can
// verify what they sign (best-effort — identity may still be missing), and
// link the stable ssh identity path at the preferred stub.
func useExistingKeys(ctx context.Context, ios cli.IOStreams, home string, refs []signingkey.KeyRef) error {
	runner := newRunner(ios)
	if err := trustKeys(ctx, ios, runner, "", refs); err != nil {
		tui.Warnf(ios, "could not update allowed_signers: %v", err)
	}

	preferDefaultKeyType(refs)
	linkPath := signingkey.DefaultLinkPath(home)
	if err := signingkey.Link(linkPath, refs[0]); err != nil {
		return err
	}
	tui.Successf(ios, "Using %d existing signing key(s); %s -> YubiKey %s", len(refs), linkPath, refs[0].Serial)
	return nil
}

// installProfileBestEffort installs what the freshly activated profile
// declares — the tools, then the bootstrap packages — makes the brewed zsh
// the login shell, and on macOS applies the selected defaults groups, whose
// fragment hooks restart the affected apps. Packages go first because the
// login shell is one and mise refuses to pin Dock apps that are not
// installed, so a failed install skips the rest. Like the key plan, a
// failure here must not strand init: the machine is already rendered,
// linked, and active, and dotty packages sync finishes the job later.
func installProfileBestEffort(ctx context.Context, ios cli.IOStreams, client *mise.Client,
	answers scaffold.Answers, home string) {
	if err := client.Install(ctx); err != nil {
		tui.Warnf(ios, "Install did not finish: %v (retry with dotty packages sync)", err)
		return
	}
	tui.Successf(ios, "Installed the profile's tools and packages")
	// This process started before mise installed anything; put the shims on
	// PATH so the steps that follow find the tools (fnox, age-keygen).
	shims := mise.ShimsDir(home)
	if info, err := os.Stat(shims); err == nil && info.IsDir() &&
		!slices.Contains(filepath.SplitList(os.Getenv("PATH")), shims) {
		_ = os.Setenv("PATH", shims+string(os.PathListSeparator)+os.Getenv("PATH"))
	}

	if err := client.ApplyUser(ctx); err != nil {
		tui.Warnf(ios, "Could not set the login shell: %v (retry with mise bootstrap --only user)", err)
	}

	if runtime.GOOS != "darwin" || len(answers.MacOSDefaults) == 0 {
		return
	}
	if err := client.ApplyMacOSDefaults(ctx); err != nil {
		tui.Warnf(ios, "Could not apply the macOS defaults: %v (retry with mise bootstrap --only macos-defaults)", err)
		return
	}
	tui.Successf(ios, "Applied %d macOS defaults groups", len(answers.MacOSDefaults))
}

// bootstrapFnoxBestEffort sets up fnox's provider pair when fnox is already
// on PATH; a fresh machine gets it from packages sync and finishes the job
// with dotty env migrate. Like the key plan, a failure here must not strand
// init.
func bootstrapFnoxBestEffort(
	ctx context.Context, ios cli.IOStreams, runner *cli.ExecRunner, answers scaffold.Answers, home string,
) {
	if _, err := exec.LookPath(fnox.Bin); err != nil {
		tui.Infof(ios, "After dotty packages sync, run dotty env migrate to set up fnox")
		return
	}
	globalConfig, err := fnox.GlobalConfigPath()
	if err != nil {
		tui.Warnf(ios, "fnox setup did not finish: %v (retry with dotty env migrate)", err)
		return
	}
	var recovery []string
	if repo := privateRepoFromAnswers(answers, home); repo != "" {
		recovery = recoveryRecipients(ios, repo, answers.ProfileName)
	}
	if err := fnox.Bootstrap(ctx, ios, fnox.New(runner, globalConfig), recovery); err != nil {
		tui.Warnf(ios, "fnox setup did not finish: %v (retry with dotty env migrate)", err)
	}
}
