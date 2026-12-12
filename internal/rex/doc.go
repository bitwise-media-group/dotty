// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

// Package rex drives Rex (Superlogical's multiplexing terminal) through its
// rex CLI: dev-session layout and switching, the OSC 7501 program-status
// sequences agent hooks write, and the client theme setup. Every call goes
// through a small Runner so tests substitute a fake that records the argv.
package rex
