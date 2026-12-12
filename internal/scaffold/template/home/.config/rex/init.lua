-- Copyright 2026 BitWise Media Group Ltd
-- SPDX-License-Identifier: MIT

-- Rex configuration, rendered by `dotty init` for the rex terminal. The keys
-- mirror the tmux add-on (~/.config/tmux/conf/keymaps.conf) with ctrl+a as
-- the prefix. Check edits with `rex config check`, apply them with
-- `rex config reload`, and list the merged keymap with `rex keymap`.
--
-- The theme is not set here: Rex keeps it in the app. `dotty rex setup`
-- imports cyberdream from ./themes and follows the system appearance.

-- ── Client defaults that shadow terminal programs ───────────────────────────
-- Rex's own ctrl/alt chords swallow keys that shells, nvim and the agents
-- read. List each one `rex keymap` reports with a client source here; the
-- cmd+… macOS defaults stay.
local shadowing_defaults = {}
for _, key in ipairs(shadowing_defaults) do
  rex.unbind(key)
end

-- ── Prefix: ctrl+a ──────────────────────────────────────────────────────────
-- Once ctrl+a starts sequences it no longer reaches the terminal; pressing it
-- twice sends a real one.
rex.bind("ctrl+a>ctrl+a", "pane.send_key", { key = "ctrl+a" })

-- splits (tmux | and -)
rex.bind("ctrl+a>shift+\\", "pane.split", { direction = "right" })
rex.bind("ctrl+a>-", "pane.split", { direction = "down" })

-- tabs (tmux windows)
rex.bind("ctrl+a>c", "client.tab.new")
rex.bind("ctrl+a>ctrl+p", "client.tab.previous")
rex.bind("ctrl+a>ctrl+n", "client.tab.next")

-- resize and zoom
rex.bind("ctrl+a>j", "pane.resize", { amount = 5, direction = "down" })
rex.bind("ctrl+a>k", "pane.resize", { amount = 5, direction = "up" })
rex.bind("ctrl+a>l", "pane.resize", { amount = 5, direction = "right" })
rex.bind("ctrl+a>h", "pane.resize", { amount = 5, direction = "left" })
rex.bind("ctrl+a>m", "pane.zoom")

-- tmux `bind -r` repeats without the prefix; Rex has no repeat timer, so a
-- repeat mode stands in: ctrl+a then r, h/j/k/l/m as often as needed, and
-- enter or escape to leave.
rex.mode("repeat", { exclusive = true })
rex.bind("ctrl+a>r", "client.mode.enter", { name = "repeat" })
rex.bind("repeat/enter", "client.mode.exit")
rex.bind("repeat/escape", "client.mode.exit")
rex.bind("repeat/j", "pane.resize", { amount = 5, direction = "down" })
rex.bind("repeat/k", "pane.resize", { amount = 5, direction = "up" })
rex.bind("repeat/l", "pane.resize", { amount = 5, direction = "right" })
rex.bind("repeat/h", "pane.resize", { amount = 5, direction = "left" })
rex.bind("repeat/m", "pane.zoom")

-- the session sidebar (replaces the tmux add-on's dotty sidebar)
rex.bind("ctrl+a>s", "client.sidebar.toggle")

-- close the session
rex.bind("ctrl+a>backspace", "session.close")
rex.bind("ctrl+a>f", "session.close")

-- shift+enter sends ctrl+j, the newline key the coding agents read
rex.bind("shift+enter", "pane.send_key", { key = "ctrl+j" })

-- ── Coding agents ───────────────────────────────────────────────────────────
-- ctrl+a then shift+<key> opens an agent in a new tab at the focused
-- terminal's directory; ctrl+a then alt+shift+<key> opens it with its OS
-- sandbox off (permission prompts still apply). Labels match `dotty session
-- new`: "<agent> · <directory>", plus a warning glyph when unsandboxed. Rex
-- draws each program's own icon beside the label, so the label carries none.
local agents = {
  { key = "c", bin = "claude", unsandboxed = { "--settings", '{"sandbox":{"enabled":false}}' } },
  { key = "x", bin = "codex", unsandboxed = { "--sandbox", "danger-full-access" } },
  { key = "g", bin = "grok", unsandboxed = { "--sandbox", "off" } },
  { key = "o", bin = "opencode" },
  { key = "p", bin = "pi", unsandboxed = { "--no-sandbox" } },
  -- OpenClaude manages provider/subscription selection inside the session.
  { key = "a", bin = "openclaude" },
}
local unlock_glyph = ""

-- Runs the agent through sh, so one that is not installed leaves a message in
-- its tab instead of a tab that vanishes. $0 is the agent, "$@" its flags.
local launcher = 'command -v "$0" >/dev/null 2>&1 || '
  .. '{ printf "%s not found in PATH\\npress enter to close" "$0"; read -r _; exit 127; }; '
  .. 'exec "$0" "$@"'

-- Calls a terminal block method (pwd, process, …) on the block the key or
-- action targets, or returns nil when there is none or the call fails.
local function focused_method(ctx, method)
  if not (ctx and ctx.block_id) then
    return nil
  end
  local ok, res = pcall(rex.block.call, "com.superlogical.terminal", method, {})
  if ok and type(res) == "table" then
    return res
  end
  return nil
end

-- The focused terminal's directory: the one its shell last reported (a
-- file:// URL from OSC 7), else the foreground process's own, else nil — the
-- new tab then starts in Rex's default directory.
local function focused_cwd(ctx)
  local reported = focused_method(ctx, "pwd")
  if reported and type(reported.pwd) == "string" then
    local path = reported.pwd:gsub("^file://[^/]*", ""):gsub("%%(%x%x)", function(hex)
      return string.char(tonumber(hex, 16))
    end)
    if path ~= "" then
      return path
    end
  end
  local process = focused_method(ctx, "process")
  local foreground = process and process.foreground
  if foreground and type(foreground.cwd) == "string" and foreground.cwd ~= "" then
    return foreground.cwd
  end
  return nil
end

local function basename(path)
  return path:gsub("/+$", ""):match("[^/]+$") or path
end

local function open_agent(agent, sandboxed)
  return function(ctx)
    local cwd = focused_cwd(ctx)
    local argv = { "/bin/sh", "-c", launcher, agent.bin }
    local label = agent.bin
    if cwd then
      label = label .. " · " .. basename(cwd)
    end
    if not sandboxed then
      for _, arg in ipairs(agent.unsandboxed) do
        argv[#argv + 1] = arg
      end
      label = label .. "  " .. unlock_glyph
    end
    rex.session.new_window({
      window_label = label,
      layout = rex.layout.block({
        flavor = "com.superlogical.terminal.shell",
        options = { command = argv, cwd = cwd },
      }),
    })
  end
end

for _, agent in ipairs(agents) do
  local name = "dotty_agent_" .. agent.bin
  rex.action({ name = name, title = "Open " .. agent.bin, category = "dotty", run = open_agent(agent, true) })
  rex.bind("ctrl+a>shift+" .. agent.key, name)
  if agent.unsandboxed then
    rex.action({
      name = name .. "_unsandboxed",
      title = "Open " .. agent.bin .. " without its sandbox",
      category = "dotty",
      run = open_agent(agent, false),
    })
    rex.bind("ctrl+a>alt+shift+" .. agent.key, name .. "_unsandboxed")
  end
end

-- ── Seamless nvim / pane navigation ─────────────────────────────────────────
-- ctrl+h/j/k/l move between Rex panes, except in a terminal running vim,
-- which gets the key (returning false passes it through): its
-- vim-tmux-navigator config moves between splits and calls `rex focus` at an
-- edge. When Rex cannot name the foreground program the key passes through
-- too, so shells keep ctrl+l and nvim still crosses into neighbouring panes.
local vim_programs = { nvim = true, vim = true, vi = true, view = true, vimdiff = true }

local function focused_runs_vim(ctx)
  local process = focused_method(ctx, "process")
  local foreground = process and process.foreground
  if type(foreground) ~= "table" then
    return true
  end
  local program = foreground.name or foreground.argv0
  if type(program) ~= "string" then
    return true
  end
  return vim_programs[program:match("[^/]+$") or program] == true
end

for key, direction in pairs({ h = "left", j = "down", k = "up", l = "right" }) do
  rex.bind("ctrl+" .. key, function(ctx)
    local ok, handled = pcall(function()
      if focused_runs_vim(ctx) then
        return false
      end
      rex.session.focus_direction({ direction = direction })
      return true
    end)
    return ok and handled
  end)
end
