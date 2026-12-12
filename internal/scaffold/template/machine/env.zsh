# Copyright 2026 BitWise Media Group Ltd
# SPDX-License-Identifier: MIT

# Machine-specific environment for profile {{.ProfileName}}, rendered by
# `dotty init` and sourced by the shared .zshenv through the active-profile
# symlink — activating a different profile swaps these values.
export REPOS_DIR="{{.ReposDirShell}}"

# Where agent worktrees live: an absolute (or ~-prefixed) path for one shared
# root — the default — or a directory name inside each repository. dotty git
# worktree and the nvim session picker read this.
export DOTTY_WORKTREES="{{.Worktrees}}"
{{- if .Multiplexer }}

# The backend `dotty session new` (sts) builds dev sessions with when run
# outside both Rex and tmux; inside either, the one you are in wins.
export DOTTY_MULTIPLEXER="{{.Multiplexer}}"
{{- end }}
{{- if .HasRex }}

# The Rex app serves ~/Library/Application Support/rex/server.sock, but with
# XDG_RUNTIME_DIR set (.zshenv) the rex CLI looks under it instead and starts
# an empty server of its own. Point it at the app's server; Rex sets
# REX_SERVER itself in its own terminals, so that value wins there.
if [[ $OSTYPE == darwin* ]]; then
  export REX_SERVER="${REX_SERVER:-unix://${HOME}/Library/Application%20Support/rex/server.sock}"
fi
{{- end }}
{{- if .HasNvim }}
export EDITOR=nvim
{{- end }}
{{- if .HasCodex }}

# Relocate Codex's home under XDG config so its stow package lives at
# .config/codex/ like every other tool (Codex defaults to ~/.codex), and its
# sqlite state under XDG data so runtime databases never clobber the
# dotfiles-linked config dir.
export CODEX_HOME="${XDG_CONFIG_HOME}/codex"
export CODEX_SQLITE_HOME="${XDG_DATA_HOME}/codex"
{{- end }}
{{- if .HasClaude }}

# Relocate Claude Code's config under XDG config (it defaults to ~/.claude),
# and its plugin cache under XDG cache so marketplace clones never land in
# the dotfiles-linked config dir.
export CLAUDE_CONFIG_DIR="${XDG_CONFIG_HOME}/claude"
export CLAUDE_CODE_PLUGIN_CACHE_DIR="${XDG_CACHE_HOME}/claude/plugins"
{{- end }}
{{- if .HasOpenClaude }}

# OpenClaude has Claude-compatible settings but its own credentials,
# sessions and provider profiles. Override its legacy CLAUDE_CONFIG_DIR fallback.
export OPENCLAUDE_CONFIG_DIR="${XDG_CONFIG_HOME}/openclaude"
{{- end }}
{{- if .HasGrok }}

# Relocate Grok's home under XDG config (it defaults to ~/.grok).
export GROK_HOME="${XDG_CONFIG_HOME}/grok"
{{- end }}
{{- if .HasPi }}

# Relocate Pi's agent dir under XDG config (it defaults to ~/.pi/agent) and its
# sessions under XDG data so transcripts never land in the dotfiles-linked dir.
# mise owns updates, so skip Pi's version check; and opt out of its install
# telemetry.
export PI_CODING_AGENT_DIR="${XDG_CONFIG_HOME}/pi"
export PI_CODING_AGENT_SESSION_DIR="${XDG_DATA_HOME}/pi/sessions"
export PI_SKIP_VERSION_CHECK=1
export PI_TELEMETRY=0
{{- end }}
