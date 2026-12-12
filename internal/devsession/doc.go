// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

// Package devsession holds the multiplexer-neutral shape of a dotty dev
// session: which coding agents get a window, the glyphs that label them, and
// the argv that runs each with its OS sandbox turned off. The tmux and rex
// packages each turn it into their own layout calls.
package devsession
