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

-- ctrl+a then 1–9 shows that tab (tmux select-window with base-index 1)
for index = 1, 9 do
  rex.bind("ctrl+a>" .. index, "client.tab.goto", { index = index })
end

-- ── Resize and zoom, repeating like tmux `bind -r` ──────────────────────────
-- ctrl+a then h/j/k/l resizes (m zooms), and until repeat_time passes with no
-- further press the bare key does it again without the prefix. Rex has no key
-- timer and rex.after is for scripts only, so each press enters the "resize"
-- mode and starts a detached sleep that then leaves it through the rex CLI,
-- unless a newer press has rewritten the client's token file by then. The mode
-- is not exclusive, so every other key, ctrl+a sequences included, acts as
-- usual meanwhile; escape leaves it early.
local repeat_time = 0.5 -- seconds, tmux's default repeat-time
local resize_mode = "resize"
local resize_steps = {
  h = { action = "pane.resize", args = { amount = 5, direction = "left" } },
  j = { action = "pane.resize", args = { amount = 5, direction = "down" } },
  k = { action = "pane.resize", args = { amount = 5, direction = "up" } },
  l = { action = "pane.resize", args = { amount = 5, direction = "right" } },
  m = { action = "pane.zoom" },
}

-- The server's PATH may lack the rex CLI, so the timer also looks where
-- Homebrew links it and where Rex.app bundles it.
local rex_path = "/opt/homebrew/bin:/usr/local/bin:/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS"

-- $0 token file, $1 token, $2 delay, $3 client. Leaves every mode, not one:
-- ctrl+a then h inside the window enters the mode a second time.
local resize_timer = 'sleep "$2"; [ "$(cat "$0" 2>/dev/null)" = "$1" ] || exit 0; '
  .. 'PATH="$PATH:' .. rex_path .. '"; exec rex -C "$3" do client.mode.exit_all'

local resize_presses = 0

local function resize_step(step, enter)
  return function(ctx)
    rex.client.queue(step.action, step.args)
    if enter then
      rex.client.queue("client.mode.enter", { name = resize_mode })
    end
    local client = ctx and ctx.client_id
    if not client then
      return
    end
    resize_presses = resize_presses + 1
    local token = os.time() .. "-" .. os.clock() .. "-" .. resize_presses
    local file = (os.getenv("TMPDIR") or "/tmp/") .. "/dotty-rex-resize-" .. client:gsub("[^%w_-]", "_")
    local f = io.open(file, "w")
    if not f then
      return
    end
    f:write(token)
    f:close()
    rex.exec.start(
      { "/bin/sh", "-c", resize_timer, file, token, tostring(repeat_time), client },
      { detach = true, stdout = false, stderr = false }
    )
  end
end

rex.mode(resize_mode, { exclusive = false })
for key, step in pairs(resize_steps) do
  local name = "dotty_resize_" .. key
  rex.action({
    name = name,
    title = "Resize (" .. key .. ")",
    category = "dotty",
    repeats = true,
    run = resize_step(step, true),
  })
  rex.action({
    name = name .. "_again",
    title = "Resize again (" .. key .. ")",
    category = "dotty",
    repeats = true,
    run = resize_step(step, false),
  })
  rex.bind("ctrl+a>" .. key, name)
  rex.bind(resize_mode .. "/" .. key, name .. "_again")
end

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
-- sandbox off (permission prompts still apply), and switches to that tab. The
-- label starts as `dotty session new`'s "<agent> · <directory>", plus a
-- warning glyph when unsandboxed, until tab-labels.lua (below) renames it and
-- keeps the glyph. Rex draws each program's own icon beside the label, so the
-- label carries none. args go on every launch: grok's sandbox profile makes
-- its trust store read-only, so a trust prompt answered inside the session is
-- forgotten, while --trust records the folder before the sandbox starts.
local agents = {
  { key = "c", bin = "claude", unsandboxed = { "--settings", '{"sandbox":{"enabled":false}}' } },
  { key = "x", bin = "codex", unsandboxed = { "--sandbox", "danger-full-access" } },
  { key = "g", bin = "grok", args = { "--trust" }, unsandboxed = { "--sandbox", "off" } },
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

-- $0 client, $1 session, $2 window: shows the window in the app.
local select_window = 'PATH="$PATH:' .. rex_path .. '"; '
  .. 'exec rex -C "$0" do session.select session_id="$1" window_id="$2"'

local function basename(path)
  return path:gsub("/+$", ""):match("[^/]+$") or path
end

local function open_agent(agent, sandboxed)
  return function(ctx)
    local cwd = focused_cwd(ctx)
    local argv = { "/bin/sh", "-c", launcher, agent.bin }
    for _, arg in ipairs(agent.args or {}) do
      argv[#argv + 1] = arg
    end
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
    local window = rex.session.new_window({
      window_label = label,
      layout = rex.layout.block({
        flavor = "com.superlogical.terminal.shell",
        options = { command = argv, cwd = cwd },
      }),
    })
    -- The new window becomes the session's active one, but the app keeps
    -- showing the tab it was on until told to switch. A session.select
    -- queued with rex.client.queue reaches the app with this action's reply,
    -- before the app has heard of the window, and is dropped; client.tab.goto
    -- counts tabs across every session. So a detached rex CLI selects the
    -- window once this action has returned.
    if window and window.window_id and ctx and ctx.client_id and ctx.session_id then
      rex.exec.start(
        { "/bin/sh", "-c", select_window, ctx.client_id, ctx.session_id, window.window_id },
        { detach = true, stdout = false, stderr = false }
      )
    end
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

-- ── Tab labels ──────────────────────────────────────────────────────────────
-- tab-labels.lua names each tab "[index] <process> · <title>". Only scripts
-- run with `rex do` hear events, so every load of this file starts it
-- detached, replacing the copy an earlier load started (found through its
-- pid file, and killed only if that pid still runs this script) so a
-- `rex config reload` picks up edits to it. It waits for the server to answer,
-- since the server reads this file before it listens.
local config_dir = (os.getenv("REX_CONFIG") or ""):match("^(.*)/[^/]*$")
  or ((os.getenv("XDG_CONFIG_HOME") or ((os.getenv("HOME") or "") .. "/.config")) .. "/rex")
local tab_labels = config_dir .. "/tab-labels.lua"
local tab_labels_pid = (os.getenv("TMPDIR") or "/tmp") .. "/dotty-rex-tab-labels.pid"

local tab_labels_launcher = 'old=$(cat "$1" 2>/dev/null) && case "$(ps -p "$old" -o command= 2>/dev/null)" in '
  .. '*tab-labels.lua*) kill "$old" ;; esac; echo $$ > "$1"; '
  .. 'PATH="$PATH:' .. rex_path .. '"; tries=0; '
  .. "until rex server status --autostart=false >/dev/null 2>&1; do "
  .. "tries=$((tries + 1)); [ $tries -gt 30 ] && exit 1; sleep 1; done; "
  .. 'exec rex do --all --autostart=false "$0"'

local tab_labels_file = io.open(tab_labels)
if tab_labels_file then
  tab_labels_file:close()
  rex.exec.start(
    { "/bin/sh", "-c", tab_labels_launcher, tab_labels, tab_labels_pid },
    { detach = true, stdout = false, stderr = false }
  )
end
