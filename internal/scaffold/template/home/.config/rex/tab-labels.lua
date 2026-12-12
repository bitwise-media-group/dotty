-- Copyright 2026 BitWise Media Group Ltd
-- SPDX-License-Identifier: MIT

-- Labels every Rex tab "[index] <process> · <title>", the way tmux's
-- automatic-rename named windows after the active pane, plus the tab's
-- position so ctrl+a then that digit (init.lua) is visible at a glance. The
-- process is the focused pane's foreground program; the title is the one it
-- set itself, left out when it has none or it repeats the process name.
--
-- Rex only sends events to scripts run with `rex do`, never to init.lua, so
-- init.lua starts this one detached on every load:
--
--   rex do --all ~/.config/rex/tab-labels.lua

local separator = " · "
local max_title = 60

-- Kept from a label init.lua gave an agent tab it opened without its sandbox.
local unlock_glyph = "\238\169\172" -- U+EA6C, the same glyph init.lua appends

-- Spinner frames agents put before their titles while they work; Rex already
-- shows that activity, and stripping them keeps labels from churning.
local spinner_prefixes = { "✳", "✢", "✶", "✻", "✽", "·", "*" }

local function strip_spinner(title)
  local changed = true
  while changed do
    changed = false
    title = title:gsub("^%s+", "")
    -- Braille patterns (U+2800–U+28FF): E2 A0–A3 xx in UTF-8.
    local braille = title:gsub("^\226[\160-\163][\128-\191]", "")
    if braille ~= title then
      title, changed = braille, true
    end
    for _, prefix in ipairs(spinner_prefixes) do
      if title:sub(1, #prefix) == prefix then
        title, changed = title:sub(#prefix + 1), true
      end
    end
  end
  return title
end

-- Cuts s to at most n bytes without splitting a UTF-8 character.
local function truncate(s, n)
  if #s <= n then
    return s
  end
  local cut = n
  while cut > 0 and s:byte(cut + 1) and s:byte(cut + 1) >= 128 and s:byte(cut + 1) < 192 do
    cut = cut - 1
  end
  return s:sub(1, cut) .. "…"
end

local function label_for(index, window, session_id)
  local block = window.focused_block_id
  local args = { block_id = block, session_id = session_id }
  local process = block and rex.block.call("com.superlogical.terminal", "process", args)
  local titled = block and rex.block.call("com.superlogical.terminal", "title", args)

  local foreground = process and process.foreground
  local name = foreground and foreground.name
  if type(name) ~= "string" or name == "" then
    return nil -- not a terminal, or nothing running yet: leave the label alone
  end

  local label = "[" .. index .. "] " .. name
  local title = titled and titled.title
  local owner = titled and titled.owner
  -- A title belongs to the program that set it; once that program exits the
  -- terminal keeps it, so only the foreground program's own title counts.
  if type(title) == "string" and owner and owner.pid == foreground.pid then
    title = strip_spinner(title)
    if title ~= "" and title ~= name then
      label = label .. separator .. truncate(title, max_title)
    end
  end
  if type(window.label) == "string" and window.label:find(unlock_glyph, 1, true) then
    label = label .. "  " .. unlock_glyph
  end
  return label
end

local function relabel(session_id)
  local view = rex.session.view({ session_id = session_id })
  if not view then
    return
  end
  for index, window in ipairs(view.windows or {}) do
    local label = label_for(index, window, session_id)
    -- Setting the label a window already has sends no event, so the
    -- session_view_changed this pass causes settles after one more pass.
    if label and label ~= window.label then
      rex.session.set_window_label({ session_id = session_id, window_id = window.window_id, label = label })
    end
  end
end

-- Events come in bursts (a new tab is a window, a block, a process and a
-- title change), so each session relabels once, shortly after its last one.
local pending = {}

local function schedule(ctx)
  local session_id = ctx and ctx.session_id
  if not session_id then
    return
  end
  if pending[session_id] then
    pending[session_id]:cancel()
  end
  pending[session_id] = rex.after(0.15, function()
    pending[session_id] = nil
    relabel(session_id)
  end)
end

for _, event in ipairs({
  "terminal.title_changed",
  "terminal.process_changed",
  "session_view_changed",
}) do
  rex.on(event, schedule)
end

rex.on("session_created", function(_, ev)
  local session = ev.session
  if session and session.session_id then
    schedule({ session_id = session.session_id })
  end
end)

local sessions = rex.call("session.list")
for _, session in ipairs((sessions and sessions.sessions) or {}) do
  schedule({ session_id = session.session_id })
end
