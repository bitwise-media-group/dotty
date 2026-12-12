-- Copyright 2026 BitWise Media Group Ltd
-- SPDX-License-Identifier: MIT

-- ctrl+h/j/k/l move between nvim splits and, at an edge, into the
-- neighbouring multiplexer pane. In tmux, vim-tmux-navigator does both. In
-- Rex (outside tmux) nvim moves itself and hands an edge to `rex focus`; Rex's
-- init.lua passes these keys through to a terminal running nvim.
local in_rex = vim.env.REX_BLOCK ~= nil and vim.env.TMUX == nil

local function rex_navigate(wincmd, direction)
  return function()
    local before = vim.api.nvim_get_current_win()
    vim.cmd.wincmd(wincmd)
    if vim.api.nvim_get_current_win() == before then
      vim.system({ "rex", "focus", direction })
    end
  end
end

local keys = {
  { "<c-h>", "<cmd><C-U>TmuxNavigateLeft<cr>" },
  { "<c-j>", "<cmd><C-U>TmuxNavigateDown<cr>" },
  { "<c-k>", "<cmd><C-U>TmuxNavigateUp<cr>" },
  { "<c-l>", "<cmd><C-U>TmuxNavigateRight<cr>" },
  { "<c-\\>", "<cmd><C-U>TmuxNavigatePrevious<cr>" },
}
if in_rex then
  keys = {
    { "<c-h>", rex_navigate("h", "left"), desc = "Window or Rex pane left" },
    { "<c-j>", rex_navigate("j", "down"), desc = "Window or Rex pane down" },
    { "<c-k>", rex_navigate("k", "up"), desc = "Window or Rex pane up" },
    { "<c-l>", rex_navigate("l", "right"), desc = "Window or Rex pane right" },
  }
end

return {
  {
    "christoomey/vim-tmux-navigator",
    cmd = {
      "TmuxNavigateLeft",
      "TmuxNavigateDown",
      "TmuxNavigateUp",
      "TmuxNavigateRight",
      "TmuxNavigatePrevious",
    },
    keys = keys,
  },
}
