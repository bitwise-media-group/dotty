// Copyright 2026 BitWise Media Group Ltd
// SPDX-License-Identifier: MIT
//
// Repo-local prose lint config: extends the toolchain house rules
// (.mise/.eslint-prose.config.mjs) rather than copying them, so house rule
// changes still flow in; prose.sh prefers this file over the house one.
// Only the deltas below are repo-specific.
import house from "./.mise/.eslint-prose.config.mjs";

export default [
  ...house,
  // pymdownx keyboard notation (++"<leader>"+f+s++) reads as an HTML element
  // to a CommonMark parser; Material renders it as keys.
  {
    files: ["docs/**/*.md"],
    rules: {
      "markdown/no-html": ["error", { allowed: ["leader"] }],
    },
  },
  // DESIGN.md is the original spec, kept verbatim: one top-level heading per
  // section, and "System Profiles" appears twice.
  {
    files: ["DESIGN.md"],
    rules: {
      "markdown/no-duplicate-headings": "off",
      "markdown/no-multiple-h1": "off",
    },
  },
];
