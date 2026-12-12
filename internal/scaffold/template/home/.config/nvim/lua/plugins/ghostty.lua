-- Copyright 2026 BitWise Media Group Ltd
-- SPDX-License-Identifier: MIT

-- Ghostty ships its nvim runtime (filetype and syntax for its config) inside
-- the app bundle. The nvim config is shared by every profile in the
-- repository, including ones that never pick Ghostty, so the plugin is only
-- enabled when the bundle is actually installed; otherwise lazy.nvim would
-- report a missing local plugin directory on every start.
local dir = "/Applications/Ghostty.app/Contents/Resources/nvim/site/"

return {
  "ghostty",
  dir = dir,
  lazy = false,
  enabled = (vim.uv or vim.loop).fs_stat(dir) ~= nil,
}
