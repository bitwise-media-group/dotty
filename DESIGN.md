Represents a GoLang CLI that enables common utilities for operating a
terminal-driven workflow and dotfiles with the following commands. Use cobra,
huh, and bubbletea. Make the CLI visually pleasing when prompting the user.

# Ergonomics

ALL commands should take the following form:

```text
dotty <noun> <verb>
```

ALL state should be saved in `$XDG_DATA_HOME/dotty/<area>`

Flags should allow either a space or equals separator. For example:

```sh
dotty something --key=value
dotty something --key hello
```

For any command that proxies to another program, ensure that `--help` is always
handled by `dotty`.

# File Layout

```text
./go.mod
./cmd/main.go # main entry point and rootcmd
./cmd/<noun>.go # area command
./cmd/<noun>_<verb>.go # area verb command

./internal/<area>/... # contains any helper functions, structs, tools, etc. that are required to support exactly one area
./internal/cli/... # contains common cli-related options like IOStreams, Exec helpers, Path helpers, etc.
./internal/tui/... # contains supporting huh/bubbletea code for selections, prompts, etc.
```

If there are cross-area concerns, create a new package in the ./internal with a
clear but concise package name.

# Architecture

Commands should be a var within the package and the flags / subcommands attached
in the `init()`, for example:

```go
type RootFlags struct {
  ...
}

var rootFlags = NewRootFlags()
var rootCmd = &cobra.Command{}

init() {
    rootCmd.PersistentFlags().DurationVar(&rootArgs.timeout, "timeout", 30*time.Second, "timeout for the cli")
    rootCmd.PersistentFlags().BoolVar(&rootArgs.verbose, "verbose", false, "enable verbose logging")
    rootCmd.AddCmd(someAreaCmd)
}
```

The root command should have a `--profile=<name>` global flag, which selects the
profile the `packages` and `profile` verbs operate on (the active profile when
unset).

# System Profiles

Comand: profile

Manage profiles that are unique configurations to use across machines. These
include the profile's mise package directory, the per-profile renders of
anything machine-class-specific, and the init answers.

## Create a profile

Command: new

Create a system-level profile that can be copied across machines. A profile is
`profiles/<name>` in the dotfiles repository, exposed on the machine as a
`${XDG_CONFIG_HOME}/dotty/<name>` symlink into it — and a profile directory with
nothing in it is a machine class that configures nothing, so this verb is a
proxy for `dotty init` with the profile name settled in advance: it runs the
same interview, renders the profile into the repository, links the home tree,
and activates it. Without `--name`, prompt for one; the name must be free, since
re-rendering an existing profile is what `dotty init` does and switching to one
is what `dotty profile activate` does.

Every `dotty init` flag is accepted here too, so a profile can be created
unattended.

```text
dotty profile new [--name=<name>] [--description=<description>] [<init flags>]
```

## Activate a profile

Command: activate

Activate an existing profile. If no profile name is specified, present a
fuzzy-finding picklist to allow the user to select a profile. If the name flag
is specified and the profile does not exist, ask the user if they wish to create
a new profile. Upon confirmation, invoke the cmd for
`dotty profile new --name=<name>`, which ends with the new profile active.

To activate a profile, update the `${XDG_CONFIG_HOME}/dotty/active-profile`
symlink to point to the profile path. Everything reached through the link —
including `~/.config/mise`, which names the active profile's mise directory —
swaps with it; converging the machine's packages is `dotty packages sync`'s job,
so activation itself never installs or removes anything.

```text
dotty profile activate [--name=<name>]
```

## List the profiles

Command: list Alias: ls

List every profile under `${XDG_CONFIG_HOME}/dotty` as a table — name,
description, creation date — marking the active one with `*`. This verb never
prompts, so its output is the same piped as on a terminal.

```text
dotty profile list
```

## Get a profile

Command: get

Print one profile's metadata alongside the state only the machine knows: the
profile directory, the repository directory it links to, whether it is active,
and how many packages it declares (and how many of those come from component
fragments). Without a name, describe the active profile — or the one the global
`--profile` names. `--format=json` prints `profile.json` verbatim instead,
answers included.

```text
dotty profile get [<name>] [--format=<text|json>]
```

## Delete a profile

Command: delete Alias: rm

Delete the named profile, or the active one when no name is given. A profile's
content lives in the dotfiles repository and the config directory only links to
it, so the delete removes both the `${XDG_CONFIG_HOME}/dotty/<name>` entry and
the `profiles/<name>` directory it resolves to — removing only the link would
leave the next `dotty dotfiles link` to restore it.

The last profile cannot be deleted. Deleting the active one requires naming its
replacement, which is activated first so the `active-profile` symlink never
dangles: `--activate` names it, and without it present a fuzzy-finding picklist
asks. Confirm before removing anything on a terminal; `--yes` skips the prompt.

```text
dotty profile delete [<name>] [--activate=<name>] [--yes]
```

# Command: Security Keys

Command: security-key Alias: sk

Manage hardware security keys.

## Add a security key alias

Command: add

Add a named alias for a signing key based on its serial number. The
serial-to-alias mapping is profile content: it lives in the profile directory
(security-keys.json), travels with the dotfiles repository, and activating
another profile swaps it — only the key stubs themselves stay in the private
data directory. If no name is specified, prompt the user for a name. Ensure that
the provided name is unique. Offer to open an editor (default EDITOR) to provide
a description if none is provided. The user may also skip this step.

```text
dotty security-key [--serial=<serial-number>] add [--name=<name>] [--description=<description>]
```

## Remove a security key alias

Command: remove Aliases: rm

Remove a named alias for a signing key based on its serial number. If no name is
provided, provide a fuzzy-finding multi-select picklist to allow the user to
remove multiple aliases. Since a key may have more than one alias. Since the
user may have more than one alias for a given key, use a tree-view that can
collapse and expand by serial number with the names underneath.

```text
dotty security-key [--serial=<serial-number>] remove [--name=<name>]
```

## Allow security keys for a profile

Command: allow

Restrict a profile to specific security keys. Once a profile has an allowlist,
its machines refuse every other key for signing, linking, enrollment, and import
— so personal keys are never used against work devices, and vice versa. The list
applies to the active profile unless the global `--profile` names another. Like
the alias mapping, it is profile content: it lives in the profile's
profile.json, travels with the dotfiles repository, and activating another
profile swaps it — serials identify hardware a machine class owns, not a
machine. Arguments are serials or aliases; without arguments, an interactive
picklist offers the known and connected keys with the current selection
preselected. `dotty init --allowed-serials=<a,b>` (or the wizard's restriction
question, asked after key enrollment) seeds the list.

```text
dotty [--profile=<name>] security-key allow [<serial>|<alias>...]
```

## Disallow security keys for a profile

Command: disallow

Remove security keys from a profile's allowlist. Removing the last entry lifts
the restriction — the profile allows every key again. Without arguments, an
interactive picklist offers the currently allowed keys.

```text
dotty [--profile=<name>] security-key disallow [<serial>|<alias>...]
```

# Signing Keys

Command: signing-key Aliases: ssh-key

Create, list, get, and use a signing key to sign payloads, such as git commits,
git tags, or files.

If no serial/name is provided in any command and only one security key is
currently plugged into the machine, use that key. If more than one security key
is plugged into the machine, activate the touch on the yubikey and prompt the
user to touch an yubikey to select it.

When the active profile carries a security-key allowlist
(`dotty security-key allow`), every key-using path — get, link, sign, new,
import, trust — refuses keys outside it, naming the profile and the escape
hatch.

## Create a new signing key

Command: new

This command creates a new SSH resident signing key using the currently plugged
in security key. If more than one security key is plugged in and a serial number
is not provided, then the user should be prompted to touch a signing key to
identify which one to use (have the signing keys activate a touch-required
activity).

The default key type should be ed25519.

The key should be generated with the below:

```sh
 ssh-keygen \
  -t "${type}"-sk \
  -f "${XDG_DATA_HOME}/dotty/security-key/<serial>/id_ed25519_sk_${user}" \
  -O resident \
  -O verify-required \
  -O no-touch-required \
  -O "application=ssh:${user}" \
  -O "user=${user}" \
  -C "${user}"
```

```text
dotty signing-key new [--security-key=[<serial-number>|<name>]] [--username=<username>] [--type=[ed25519, edcsa]]
```

## Get a signing key

Command: get

Get the value of the private key stub and public key for the specified username
from the identified security key. This should locate the key from the path
specified in the above keygen.

```text
dotty signing-key get [--security-key=[<serial-number>|<name>]] [--username=<username>]
```

## List signing keys

Command: list

List all of the security keys in a fuzzy-finding and selectable table for all
currently plugged in yubikeys, optionally restricted to the specified username.
The table should include the security key serial number, aliases, key type, and
username. Upon selection of a row, print the value of the private key stub and
public key. Escape should exit without printing anything. Do not require the
user to identify a security key if multiple keys are plugged in and no serial is
provided. This is the security-key/signing-key command where this is true.

```text
dotty signing-key list [--security-key=[<serial-number>|<name>]] [--username=<username>]
```

## Sign using a signing key

Command: sign

A proxy command to ssh-keygen to sign a payload with the selected signing key.
Primarily intended to be used by git via the gpg.ssh.defaultKeyCommand and
gpg.ssh.program config values.

```text
dotty signing-key sign [--security-key=[<serial-number>|<name>]] [--username=<username>]
```

## Trust a signing key

Command: trust

Append the signing keys on the currently plugged-in security keys to the OpenSSH
allowed_signers file, so git can verify the commits and tags they sign. Each
entry pairs the committer email (`git config user.email`) with the key's
algorithm and blob. The file is `gpg.ssh.allowedSignersFile` from git config,
falling back to `~/.ssh/allowed_signers`; existing entries are preserved and a
key already trusted for that email is left alone, so it is safe to re-run. The
`new` command runs this automatically after enrolling a key.

```text
dotty signing-key trust [--security-key=[<serial-number>|<name>]] [--username=<username>] [--path=<file>]
```

# System Profiles

Command: profile

Create a system-level profile that can be copied across machines.

# Package Management

Command: packages Aliases: pkg

Manage the profile's packages through mise so a machine's installs stay
reproducible on and across systems. A profile carries a whole mise global-config
directory, which dotty links to `~/.config/mise`:

```text
profiles/<name>/mise/
├── config.toml   # user-owned: [settings] lockfile, [bootstrap.brew] adopt, the user's [tools] and [bootstrap.packages]
├── conf.d/       # one fragment per selected component (core.toml, addon-nvim.toml, macos-dock.toml, …), rendered by init
└── mise.lock     # written by mise for every platform; committed
```

Two kinds of entry live there. `[tools]` are full backend ids
(`aqua:sharkdp/bat`, `github:owner/repo`, `npm:x`, `pipx:x`, or a mise core tool
such as `go`), locked per platform in `mise.lock` and installed by mise itself.
`[bootstrap.packages]` are `brew:`, `brew-cask:`, `mas:`, `flatpak:`, `apt:`, …
entries mise pours into the Homebrew prefix or the OS package manager at their
latest version — for what has no static build (git, curl, zsh, native libraries)
and for GUI apps and fonts. The coding-agent CLIs are tools, not casks: the
registry carries `aqua:anthropics/claude-code`, `aqua:openai/codex`,
`aqua:google-antigravity/antigravity-cli`, `npm:@gitlawb/openclaude`,
`aqua:earendil-works/pi`, and `http:grok` — the last spelled out with its URL
template and version list, since a bare http id has no URL. Registry shorthand
(`git`, `flux`) is refused everywhere: it resolves to whichever registry entry
claims the name.

Ownership splits by file: the fragments under `conf.d/` are rendered by
`dotty init` from the selected components — including one `macos-<group>.toml`
per selected macOS defaults group, carrying `[bootstrap.macos.*]` settings and
any `post-defaults` hook the group needs — and pruned when a component is
deselected; `config.toml` is rendered once from the template and then belongs to
the user — `dotty packages add`, `mise use -g`, and hand edits all write there,
and a re-render never resets it. dotty never merges TOML documents: it only
appends entry lines under a header comment or drops a single entry line.

Every mise invocation carries `MISE_CONFIG_DIR=<profile>/mise`, so the active
profile and `--profile=<other>` share one code path. mise itself is installed by
dotty into `~/.local/bin` from the signed installer (`install.sh.sig`, verified
against the embedded release key before it runs) when the machine has none
outside a Homebrew keg — the brew keg is not a declared package, so sync would
prune it from under the running process.

| Verb                         | Invocations (with `MISE_CONFIG_DIR=<profile>/mise`)                                                                                                                                                                                                                                                                          |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `add <id>…`                  | ids already declared are skipped; tools: `mise use --global --yes <ids>` then `mise lock --global`; packages: `mise bootstrap packages use --global --yes <ids>`; all skipped: `mise lock --global`, `mise install --yes`, `mise bootstrap packages apply --yes`                                                             |
| `remove [--sync] [<id>…]`    | undeclared ids are reported, ids a fragment declares are refused (deselect the component); tools: `mise unuse --global <ids>`; packages: the entry line is dropped from config.toml (mise has no `bootstrap packages unuse`)                                                                                                 |
| `sync [--force]`             | unless forced: `mise bootstrap packages prune --dry-run` and a confirmation of the listed removals (declining changes nothing); then `mise lock --global`, `mise install --yes`, `mise prune --yes`, `mise bootstrap packages apply --yes`, and `mise bootstrap packages prune --yes` when removals were confirmed or forced |
| `upgrade`                    | `mise upgrade --yes`, `mise lock --global`, `mise bootstrap packages upgrade --yes`                                                                                                                                                                                                                                          |
| `status` (alias `ls`)        | `mise ls --global`, `mise bootstrap packages status`                                                                                                                                                                                                                                                                         |
| `lock`                       | `mise lock --global`                                                                                                                                                                                                                                                                                                         |
| `import [--all]`             | `mise bootstrap packages import --manager brew --path <scratch> [--all]`, then the new entries merge into config.toml under `# installed packages`                                                                                                                                                                           |
| `import --brewfile <path>`   | converts a Brewfile (below) and merges the new entries under `# imported from Brewfile`                                                                                                                                                                                                                                      |
| `edit [--sync \| --upgrade]` | opens config.toml in `$VISUAL`/`$EDITOR`, then the named verb                                                                                                                                                                                                                                                                |

Locking always precedes installing (`mise lock --global` resolves every
platform's URL and checksum, then `mise install` uses them), and `locked` is
left unset in `[settings]`: with a lockfile present it makes `mise use` refuse a
new tool and `mise install` refuse backends that carry no download URL (pipx,
npm, the core runtimes). `lockfile = true` alone makes mise resolve "latest" to
the locked version, which is the reproducibility that matters.

dotty only ever calls `mise install/upgrade/prune/lock/use/unuse`,
`mise bootstrap packages …`, and — from init — `mise bootstrap --only user` (the
core fragment's `[bootstrap.user] login_shell`, the brewed zsh under the
Homebrew prefix of the OS and architecture that rendered it) and, on macOS,
`mise bootstrap --only macos-defaults`; `mise bootstrap` as a whole (dotfiles,
launchd, shell activation) overlaps dotty's own linker and is left alone. The
defaults go through the bootstrap phase rather than
`mise bootstrap macos defaults apply` because only the phase runs the
`post-defaults` hooks the fragments declare (the Dock, Finder, and
SystemUIServer restarts, the default-terminal handlers); mise merges hooks from
every conf.d fragment and runs each on every apply.

## Migrating from a Brewfile

A profile from before packages moved to mise carries a `Brewfile`. `dotty init`
converts it once, and `dotty packages import --brewfile` converts any other:

- `brew "x"` becomes the locked tool the template's fragments replaced it with
  (`brew "ripgrep"` → `aqua:BurntSushi/ripgrep`, `brew "derailed/k9s/k9s"` →
  `aqua:derailed/k9s`, `brew "kubectl"` → `aqua:kubernetes/kubernetes/kubectl`,
  `brew "go"` → `go`) when there is one, else the locked tool that stands in for
  a formula mise cannot pour or that pours better elsewhere
  (`hashicorp/tap/terraform` comes from a tap that publishes no API metadata) —
  terraform, yt-dlp, actions-up — else the `brew:x` bootstrap package. awscli
  stays `brew:awscli`: aqua's aws-cli puts its bundled Python framework on PATH,
  where it shadows `python`. Any other tap-qualified formula records its tap
  under `[bootstrap.brew.taps]` with a warning that mise needs the tap to
  publish `api/formula/<name>.json`.
- `cask "x"` becomes `"brew-cask:x" = { version = "latest", os = "macos" }`,
  except the bitwise tap's casks (dotty, evolve, patchy), which become
  `github:bitwise-media-group/<x>` tools — the tap publishes no cask API — and
  the agent casks (`claude-code@latest`, `codex`, `antigravity`, `grok-build`),
  which become the tools their fragments declare.
- `mas "…", id: N` → `mas:N`; `flatpak` → `flatpak:`; `go`/`cargo`/`npm` →
  `go:`/`cargo:`/`npm:` tools; `uv` → `pipx:`.
- `brew "mise"` is dropped (dotty installs mise); `tap` lines survive only while
  a `brew:` package still needs them; `vscode`, `krew`, and unknown words are
  reported and dropped.

Entries the profile already declares (in `config.toml` or a fragment) are
skipped, so the conversion is idempotent. The Brewfile is left in place for the
user to delete once the result checks out. Seeding works the same way: when
`~/.config/mise` is still a real directory at init time, its `config.toml` and
`mise.lock` are copied into the profile (with the lockfile, locked, and
cask-adopt settings added) before the linker backs the directory up.

# Secrets (fnox)

Command: env

Secrets are managed by [fnox](https://fnox.jdx.dev), not by dotty. dotty's job
is to install it (`aqua:jdx/fnox` in the core package set, with `age` beside
it), activate its shell hook, set up the provider pair it relies on, and carry
the old `dotty env` store into it. The former verbs map one to one:

| Removed verb       | fnox                                    |
| ------------------ | --------------------------------------- |
| `dotty env add`    | `fnox set [-P ns] KEY` (value on stdin) |
| `dotty env get`    | `fnox get [-P ns] KEY`                  |
| `dotty env list`   | `fnox list [-P ns]`                     |
| `dotty env remove` | `fnox remove [-P ns] KEY`               |
| `dotty env run`    | `fnox exec [-P ns] -- <command>`        |
| `dotty env use`    | `fnox export --all -o .env`             |

A legacy namespace is a fnox profile (`-P ns`); the `default` namespace is the
top-level `[secrets]` table. A project's `.env.dotty` template splits in two:
its literals are configuration, not secrets, so they become `[env]` variables in
the `mise.toml` beside it — mise loads them into the shell and its tasks, where
agents and `make` targets see them without fnox — and its references become
encrypted values in a `fnox.toml` beside it.

## Provider bootstrap

The global config, `~/.config/fnox/config.toml`, is tracked in the public
dotfiles repository through the `home/` link — it holds only ciphertext and
recipient public keys. dotty writes it (`dotty env migrate` always, `dotty init`
best-effort when fnox is already on PATH) and never touches it again once the
`dotty-age` provider exists:

```toml
env = "exec"
default_provider = "dotty-age"

[providers.dotty-keychain]
type = "keychain"
service = "fnox"

[providers.dotty-age]
type = "age"
recipients = ["age1…", "age1yubikey1…", "age1yubikey1…"]
identity = { provider = "dotty-keychain", value = "dotty-age-key" }
```

- **A software age identity**, generated with `age-keygen` and parked in the
  macOS Keychain through fnox's own keychain provider, so decrypting never
  prompts for a touch. The first read triggers the Keychain allow dialog once;
  choose Always Allow.
- **Every security key enrolled for the private dotfiles** as an extra recipient
  (read from the profile's `age/recipients.txt`), so any of them can decrypt the
  values on a machine that lacks the software identity. More YubiKeys are just
  more recipients; none is fine, and a later `dotty env migrate` after
  `dotty private enroll` adds them.
- **`env = "exec"`**: secrets only enter `fnox exec` subprocesses, never the
  interactive shell where coding agents run — the same model the old
  `dotty env run` had.

A present config that predates dotty gets only the missing `[providers.*]`
tables appended (appending tables is always valid TOML, so the file is never
parsed); the two top-level settings are checked textually and reported for the
user to add by hand.

## Migrate

Command: migrate

```text
dotty env migrate [--namespace <ns>]... [--skip-keychain] [--purge] [--force] [--dry-run] [PATH...]
```

Bootstraps the providers, then migrates every keychain namespace (or the
`--namespace` set) into the global config and every PATH — a `.env.dotty`
template, defaulting to the working directory's — into the files beside it.
Plain `KEY=value` lines go to `mise.toml` through `mise set --file` (in argv:
they were plaintext on disk already); a `mise.toml` dotty creates is trusted
with `mise trust`, while an existing one keeps the trust the user gave it. mise
renders `[env]` values as templates and expands `$VARS`, so a literal carrying
`$` or `{{`/`{%`/`{#` is warned about. References go to a `fnox.toml`, created
only when the template has any; their values travel on fnox's stdin, never argv,
and fnox trims surrounding whitespace, which is warned about per value. Keys
either file already has are skipped unless `--force`, failures are warned about
per entry and counted rather than aborting, and nothing old is deleted unless
`--purge` (confirmed, and only for a namespace whose every credential migrated).
Templates stay for the user to delete once mise and `fnox exec` work; a mixed
value (`postgres://{{ … }}/db`) is reported for hand conversion to fnox's
`default = "…${KEY}…"` interpolation.

The legacy store (`internal/env`) survives read-only for this verb: the keychain
backend reads, enumerates (`security dump-keychain` without `-d`, so attributes
only) and deletes namespaces, and the dotenv scanner classifies each template
line as literal, single reference, or error.

## Recovery on a new machine

The software identity does not travel. With a backup YubiKey:

```sh
FNOX_AGE_KEY_FILE=<private-repo>/profiles/<p>/age/identity-<serial>.txt dotty env migrate
fnox reencrypt
```

The first command bootstraps a fresh software identity (fnox reads the plugin
stub to decrypt, which touches the key); `reencrypt` adds it to every value. An
identity file may hold several `AGE-PLUGIN-YUBIKEY-` stubs — fnox parses it as
an age identity file — and privdot keeps one stub per key regardless.

## Private dotfiles stay on age

fnox stores ciphertext inline in TOML and hands values out as environment
variables or ephemeral `as_file` paths. It cannot encrypt a file in place at a
stable path inside a git checkout, has no per-file mode bits, and keeps no
manifest of which live file is stale — the three things `dotty private` needs
(`internal/privdot/apply.go`, `manifest.go`, `status.go`). `~/.ssh/config.d`,
the private git config and the rest therefore stay on the `age` CLI. Future
integration, out of scope for now: `dotty private enroll` appending the new
recipient to the fnox provider and running `fnox reencrypt`, and privdot
accepting the keychain-held software identity as a no-touch decrypt path.

# Command: Init

Command: init

`init` (with `docs`, one of two sanctioned top-level verbs — it sets up the
whole machine, not one noun) scaffolds a net-new dotfiles repository from a
template embedded in the binary, driven by an interactive wizard. Every question
mirrors a flag so the command also runs non-interactively; prompts only fill in
what flags left unset, and nothing touches the filesystem until the user
confirms a summary of what will happen.

The wizard starts with the profile: when this machine (or the enclosing
repository) already has profiles, a picklist offers them plus "create a new
profile"; the global `--profile` or `--profile-name` selects one directly. A
profile that already has answers seeds every question's default with them —
re-running init, from inside the repository or anywhere after linking, walks the
same interview with the stored choices preselected, so a machine class can be
extended (or trimmed) later; non-interactive re-runs take the stored answers
as-is. For a new profile the wizard asks for the repositories directory (default
`~/Repos`) and the dotfiles repository path (default the enclosing repository
when run from inside one — recognized by its `.dotty-version` marker, which
records the dotty release that rendered it — else `<repos>/dotfiles`), both with
tab-completable suggestions. The paths persist portably in the profile: the
repositories directory home-relative, the repository relative to it, and
rendered shell files use `${HOME}` so no machine-specific prefix enters the
repository. The wizard also asks for a profile name when creating one (machine
name by default), whether to import the installed Homebrew formulae into the
profile's packages, optional add-ons (nvim, btop, kubernetes, lazygit, lsd,
tmux, yazi), and coding agents (claude-code, codex, opencode, antigravity, grok,
openclaude, pi). Once at least one agent is selected, init offers the bitwise
skills marketplace; choosing it wires the marketplace into every selected agent
that supports one. ghostty, oh-my-posh, vivid, zsh, and git config are always
included.

With agents selected, init also asks whether to harden them. Hardening mirrors
Claude Code's confinement into every selected agent's native config: sandboxed
writes limited to the repositories directory and tool caches, denied reads of
credential paths (~/.ssh, ~/.aws, ~/.gnupg, .env files), and ask-first
permissions — claude's sandbox/permissions blocks, codex's Seatbelt
workspace-write plus a PreToolUse deny hook, grok's sandbox profile and
permission rules plus the same hook, opencode's permission matrix, and pi's
policy extension (Pi has no approvals or sandbox of its own): a tool-call gate
with Claude's permission semantics plus a bash tool that runs every command
through Anthropic's `srt`, whose per-profile settings copy claude's sandbox
lists and add the dotfiles repository to the write denies so the gate cannot be
rewritten from inside it. Unhardened agents keep only theme, hooks, and
marketplace config. The choice is per profile: a work class can run hardened
while a personal one does not.

init then asks whether the machine class uses security keys. Answering yes
renders the profile's signing config (gpg/ssh via dotty), the `~/.ssh/config`
that signs and authenticates through `dotty signing-key link`, adds ykman and
pinentry-mac to the profile's packages, creates the `dotty-ssh-askpass` applet
symlink in the data directory (OpenSSH PIN prompts route through it to
pinentry-mac, which caches the YubiKey PIN), and offers to import an existing
resident-key stub or enroll a new key — the same flows as
`dotty signing-key import` and `new`. Separately, when
`~/.config/private/git/config` does not exist, init asks for the git identity
and writes it there with `gpgSign` matching the security-key answer; the file is
PII, lives outside both the repository and the profile, and is never
overwritten. A profile that records an encrypted private repository (see
Command: Private below) provides that file itself: init skips the question when
the private repo carries the profile's git config, links the private tree right
before the identity step, and re-checks before writing so the private copy
always wins.

On macOS, init finishes with the system questions: a picklist of curated
defaults groups (keyboard, input sources, menu bar, trackpad, mouse, finder,
screenshots, software update, spaces, dock, animations, gpg keychain, default
terminal — everything preselected), which optional apps the Dock pins when the
dock group is picked (Ghostty always offered, Claude with the claude-code agent,
ChatGPT with codex; every offered app preselected), and smart-card (PIV) login
enforcement — off unless chosen, confirmed with a lock-out warning, and applied
through sudo. Each selected group renders as its own mise fragment
(`conf.d/macos-<group>.toml`, on every OS — mise's macOS sections are inert
elsewhere, so the committed profile stays identical across machines), and mise
applies them; the Dock fragment is the one templated macOS fragment, its app
list following the Dock answer. The default-terminal group points the UTIs
Ghostty declares at it through `duti` in a hook, because Launch Services
handlers are a single array mise could only replace whole. PIV stays in dotty —
it writes `/Library/Preferences` through sudo, which mise's user defaults cannot
— and runs last and best-effort, so a declined sudo never unwinds a completed
init.

Profiles are shared through the repository and activated per machine: one
dotfiles repo serves every machine, and a profile (personal, work) captures how
a class of machines differs — a `profile.json` (metadata plus the wizard answers
in one document), the mise package directory, a `home/` tree holding every
`$HOME`-relative file whose content varies by profile (paths like the
repositories directory, agent sandbox roots, marketplace enablement, signing
config), and loose files like `env.zsh` and the git includes at the profile
root. The profile's `env.zsh` also relocates every selected agent under XDG
(`CODEX_HOME` with `CODEX_SQLITE_HOME` pointed at XDG data, `CLAUDE_CONFIG_DIR`
with `CLAUDE_CODE_PLUGIN_CACHE_DIR` pointed at XDG cache, `GROK_HOME`,
`PI_CODING_AGENT_DIR` with `PI_CODING_AGENT_SESSION_DIR` pointed at XDG data),
so agent config lives in `~/.config/<agent>` like every other tool while runtime
state and caches stay out of the dotfiles-linked directories. The agent worktree
location is a profile setting too (`--worktrees`, default the shared root
`~/.local/share/dotty/worktrees` outside every repository, or a repo-relative
directory): it lands in the shared gitignore when repo-relative (the legacy
`.worktrees/` is always listed), feeds the hardened agents' sandbox grants so
worktrees never prompt, renders the per-profile git include that disables
commit/tag signing inside linked worktrees (git matches `includeIf gitdir:`
against the resolved `.git/worktrees/<name>` path, so the blanket pattern covers
them wherever they live), is exported as `DOTTY_WORKTREES` for tooling like the
nvim session picker, and drives `dotty git worktree`. All of it lives under
`profiles/<name>` in the repo, with `${XDG_CONFIG_HOME}/dotty/<name>` a symlink
into it. Shared files never carry a profile-specific value; they reach profile
values only through the `${XDG_CONFIG_HOME}/dotty/active-profile` symlink — the
only real machine-local state — so `dotty profile activate` retargets everything
at once (e.g. `~/.config/dotty/active-profile/env.zsh`). Codex is the one agent
whose live config is not the linked render itself: its per-profile file renders
as `dotty.config.toml`, which Codex reads as its system config layer —
`/etc/codex/config.toml` is a symlink to it through active-profile, created with
sudo by init and `dotty dotfiles link` (never replacing a file dotty did not
create) — while `$CODEX_HOME/config.toml` stays a real machine-local file Codex
owns. Codex persists project trust, hook state, and desktop-app integration into
it, and linking that file into the repository would commit machine state to
every clone. The system layer needs no flag, so every codex invocation picks it
up (an earlier `--profile dotty` layer broke the subcommands that reject
profiles, like `codex doctor`); config.toml overrides it key by key, so dotty
warns when config.toml sets the hardening keys (`approval_policy`,
`sandbox_mode`, `[sandbox_workspace_write]`).

After confirmation, init renders the selected template components (shared files
into the repo, profile-varying files into `profiles/<name>`, the mise fragments
into `profiles/<name>/mise/conf.d`), converts a legacy Brewfile and imports the
installed packages when asked, installs mise into `~/.local/bin` when the
machine has none, runs `git init` and stages everything (the first commit is
left to the user so it can be signed), links the repository's `home` tree into
`$HOME` plus the profile-varying files and `~/.config/mise` through
active-profile, activates the profile, installs what the profile declares
(`mise lock --global`, `mise install --yes`,
`mise bootstrap packages apply --yes`), makes the brewed zsh the login shell
(`mise bootstrap --only user --yes`, which adds it to `/etc/shells` through sudo
and runs `chsh`), applies the selected macOS defaults on macOS
(`mise bootstrap --only macos-defaults --yes` — after the packages, since mise
refuses to pin Dock apps that are not installed), and downloads the pinned
lobe-icons glyph font into the user font directory (a warning, never a failure,
when offline). The install runs before the fnox setup so fnox is on hand, and is
best-effort: a failure warns and points at `dotty packages sync`. Re-running
init against an existing repository and profile asks the same questions with the
stored answers as the defaults; keeping them re-renders and re-links
idempotently — which is also how a second machine of the same class adopts a
freshly cloned repo, either run from inside the clone or with `--repo` naming
it. Against a legacy-layout repository, re-running init first migrates it in
place: profiles are lifted to top-level `profiles/<name>` directories, each
per-profile `render/` dissolves into its profile root, `dotty.json` and
`profile.json` merge into a single `profile.json`, and the tree of
`$HOME`-relative entries is renamed to `home/`. A live
`~/.config/codex/config.toml` still symlinked through active-profile (the layout
before `dotty.config.toml`) is migrated the same way: its content is backed up
and rewritten in place as a real machine-local file — restorable with
`dotty dotfiles restore` — so Codex's project trust survives the switch to
`dotty.config.toml`.

```text
dotty init [--repo=<dir>] [--repos-dir=<dir>] [--profile-name=<name>]
           [--addons=<a,b>] [--agents=<a,b>] [--import-packages] [--marketplace]
           [--harden] [--security-keys] [--git-name=<name>] [--git-email=<email>]
           [--allowed-serials=<a,b>] [--worktrees=<dir>]
           [--macos-defaults=<a,b>] [--dock-apps=<a,b>] [--piv]
           [--on-conflict=(backup|adopt|skip|fail)] [--yes]
```

# Command: Dotfiles

Command: dotfiles

Operate on the dotfiles repository init generated (or any repository with the
same layout: a `home/` tree of `$HOME`-relative entries plus a `profiles/`
directory of per-profile `profile.json` documents).

`link` symlinks the repository's `home` tree into `$HOME` as a symlink farm:
whole files and directories are linked folded, existing real directories are
descended into, and stale symlinks are replaced. A real file in the way is a
conflict resolved per `--on-conflict` (or interactively): `backup` moves it
under `$XDG_DATA_HOME/dotty/backups/<timestamp>/` mirroring its absolute path,
`adopt` moves it into the repository so the user's copy wins, `skip` leaves it,
`fail` aborts. Adoption is never offered for machine-generated destinations
(per-profile files, profile directories) — those back up instead, so a stale
live copy can never overwrite a fresh render.

Deployment runs through mise against the profile's mise configuration. Symlinks
remain the default, including folded directories; all Grok configuration is
copied as regular files so its protected paths contain no symlinks. Activating a
profile reapplies its copied Grok settings. `link` registers the repository's
entries without capturing live files over their sources and tracks the shared
and per-profile `home/` sources in mise history. The capture root for new files
is the repository's `home/` tree.

`dotty dotfiles <verb> [args]` proxies the mise dot verbs and flags. `status`
reports mise's managed files and history. `add --changed` captures live copy
edits back into their repository sources; `apply` refreshes copies from those
sources. Tracking alone saves local checkpoints; automatic capture and remote
history synchronization need mise's watcher and origin configuration. `untrack`
stops history tracking, while `unapply` (also `remove`) removes deployed targets
while retaining sources and declarations. `restore <path> [flags]` proxies
`rollback`; restoring a copied repository source needs a subsequent `apply`.
With no arguments or `--timestamp`, `restore` retains dotty's backup-set
recovery so files displaced before the migration remain recoverable.

```text
dotty dotfiles link [--repo=<dir>] [--on-conflict=(backup|adopt|skip|fail)]
dotty dotfiles status [mise flags]
dotty dotfiles add --changed
dotty dotfiles add ~/.config/example/config.toml
dotty dotfiles track ~/.zshrc
dotty dotfiles restore ~/.zshrc --dry-run
dotty dotfiles untrack ~/.zshrc
dotty dotfiles remove ~/.config/example/config.toml
dotty dotfiles restore --timestamp=<ts>
```

# Command: Private

Command: private

The encrypted private dotfiles repository: a second repo, marked by
`.dotty-private` (never mistaken for a dotfiles repo, whatever its shape),
holding what the public one must not — git identities, ssh host blocks,
`known_hosts` — as age ciphertext. The layout is per profile:
`profiles/<name>/home/` mirrors `$HOME` with `<path>.age` files, and
`profiles/<name>/age/` holds the profile's `recipients.txt` plus the non-secret
identity stubs, one per enrolled YubiKey serial. Each profile encrypts only to
its own keys, so a work machine's key never opens personal files; a profile with
several keys decrypts with whichever is plugged in.

`init` scaffolds or adopts the repository (marker, `.gitattributes` keeping
ciphertext binary, `.gitignore` guards, a pre-commit hook running
`verify --staged`) and records the path in the active profile's answers
(`privateRepo`). `enroll` creates an age identity in a PIV retired slot via
age-plugin-yubikey — serial-addressed, allowlist-enforced, defaulting to
pin-policy `once` and touch-policy `cached`; the PIV PIN and retry counter are
shared with smart-card login, which the docs call out. `encrypt` adopts a live
file (plaintext travels only through the encrypt pipe); `edit` decrypts to a
`0600` scratch file inside the data area and re-encrypts only when the content
changed, since age output is non-deterministic; `rekey` re-encrypts everything
to the current recipients after an enroll or de-enroll, refreshing the manifest
so the next link decrypts nothing anew.

`link` materializes plaintext under `$XDG_DATA_HOME/dotty/private/<profile>/`
(`0700`/`0600`) and applies it over `$HOME` with the shared linker; the tree's
source runs through `private/active-profile`, so every link carries that symlink
component and `profile activate` swaps the whole private identity by retargeting
it — the same trick as the config-dir active-profile. A manifest of
ciphertext/plaintext hashes makes decryption incremental (steady-state relinks
never touch hardware), local edits are never overwritten (`drifted` wants
`encrypt`, `conflict` wants a human), and an unpluggable entry skips with a
warning unless `--strict`. `status` classifies every entry from hashes alone;
`verify` is the repo-hygiene check (plaintext siblings, sensitive-looking
unencrypted names, half-finished enrollments) the pre-commit hook runs.

init links the private tree automatically when the profile records one, and the
interview skips the git-identity question when the private repo already carries
the profile's git config — the private copy provides
`~/.config/private/git/config` per profile, splitting the old includeIf monolith
along machine classes.

```text
dotty private init [path]
dotty private enroll [--serial=<n>|--security-key=<ref>] [--slot=<1-20>]
                     [--pin-policy=(always|once|never)]
                     [--touch-policy=(always|cached|never)]
dotty private encrypt <path> [--repo=<dir>]
dotty private edit <path>
dotty private link [--on-conflict=(backup|adopt|skip|fail)] [--strict]
dotty private status
dotty private rekey
dotty private verify [--staged]
```

# Command: git worktree

Command: git worktree

The agent worktree lifecycle, nested under `git` (formerly the top-level
`dotty worktree`). `start [repo] [suffix]` creates (or reuses) a worktree for
repo on an `agent/<repo>-<suffix>` branch at the configured worktree location
and prints its path — stdout is the result, so hooks and scripts capture it.
repo falls back to `$CLAUDE_PROJECT_DIR`, then the enclosing repository; suffix
falls back to the WorktreeCreate hook JSON on stdin (`{"name": ...}`), then a
UTC timestamp. An existing directory is reused only when it is a worktree of the
same repository (same `--git-common-dir`): under a shared root, two repositories
with the same basename derive the same name.

`remove [path]` (alias `end`) tears a linked worktree down: it kills the tmux
session named after the worktree (unless dotty is running inside it), removes
the worktree, and deletes its branch — but only an `agent/*` branch, so manually
checked-out branches survive. path falls back to the WorktreeRemove hook JSON
(`{"worktree_path": ...}`), then the linked worktree enclosing the cwd; an
already-gone worktree exits quietly and a main checkout is refused. Lost work —
uncommitted changes, or commits on HEAD that no remote-tracking ref and no other
local branch contains — is reported and needs `--yes`/`--force` or an
interactive confirmation (default No); a refusal is an error so a hook caller
keeps the worktree. Removal itself is `git worktree remove --force --force`
(past submodules, locks, and dirty trees), falling back to deleting the
directory, then `worktree unlock` and `worktree prune`.

The location comes from the active profile (`DOTTY_WORKTREES`, set by
`dotty init --worktrees`): the shared root `~/.local/share/dotty/worktrees` by
default — outside every repository, so linters and mise never walk into a
worktree and a worktree never inherits its parent's mise config — or a
repo-relative directory. A re-run of init migrates a stored legacy `.worktrees`
default unless `--worktrees` is passed. Names are tmux-safe (dots and other
disallowed characters encode to dashes), and the claude template wires
WorktreeCreate → `start` and WorktreeRemove → `remove --yes` (Claude has asked
keep/remove before the hook fires). Inside the worktrees, commit/tag signing is
off via the profile's worktrees.gitconfig; re-sign with `dotty git resign`.

Hooks cannot be the whole story: Claude Code never fires WorktreeRemove for
subagent or workflow worktrees, keeps interactive worktrees with changes, and
its cleanup sweep skips hook-created worktrees. `dotty git done` is the backstop
— it removes the worktrees of the branches it finds merged.

```text
dotty git worktree add [repo] [suffix]
dotty git worktree remove [path] [--yes|-y] [--force|-f]
```

# Command: git (stacks + navigation)

Command: git

Beyond `resign`, git verbs cover **signature-preserving stacks** for fork-only
repos that land with ff-merge:

- **start / append / propose / sync** — local lineage (git config
  `dotty.stack.*` / `dotty.branch.*`), trunk-based PRs (all base `main`,
  cumulative diffs), PR body stack maps, PR text from one commit or a summary of
  all, merged-layer cleanup (default delete local+origin), and
  prompt-to-rebase+resign when diverged (`sync --continue` / `--abort` around
  conflicts). A squash-merged layer counts as merged: its combined patch is on
  trunk, or a merged PR contained its tip. Dropping it records where the next
  layer's own commits start (`dotty.branch.<b>.base`), so the rebase replays
  only those. `start` and `append` first clear any lineage a deleted branch of
  the same name left behind, so its PR number is not inherited.
  `propose --squash` turns each multi-commit layer into one commit, asking which
  messages to keep (breaking ones are locked), then moves the layers above and
  force-pushes; any failure restores every branch. `--auto-merge=squash` implies
  it and arms only the lowest open layer.
- **status** — print the current stack versus trunk (not plain `git status`).
  When the branch has no config lineage but local tips form an obvious chain of
  at least three nodes (trunk + two feature branches), lineage is discovered and
  saved.
- **up / down / switch** — navigate the current stack (switch is a fuzzy
  picklist, also reachable as `stack`).
- **browse** — open the upstream (else origin) forge homepage.
- **done** — return to trunk, then remove the worktrees of merged local branches
  (prompting when one has uncommitted changes; a kept worktree keeps its branch,
  and the worktree containing the cwd is skipped), delete merged local and
  origin branches (squash-merged ones included), fast-forward, push trunk, and
  clear the lineage of branches that no longer exist.
- **worktree** — the agent worktree lifecycle (below).

```text
dotty git start <branch>
dotty git append <branch>
dotty git status
dotty git propose [--all] [--squash] [--auto-merge=<mode>] [--draft]
dotty git sync [--continue|--abort] [--yes]
dotty git up [num]
dotty git down [num]
dotty git switch    # alias: stack
dotty git browse
dotty git done
dotty git worktree add|remove …
dotty git resign …
```
