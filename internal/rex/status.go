// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package rex

import "strings"

// StatusSequence returns the OSC 7501 (Program Status Protocol) report that
// mirrors a `dotty tmux set-status` state for app: waiting is a finished turn
// (done), attention a permission prompt (blocked), anything else clears the
// record. Rex turns the record into its tab badge, notification and Dock
// badge. app is reduced to the protocol's safe identifier characters, since
// ':' and ';' delimit the sequence; an app with none left reports no app.
func StatusSequence(app, state string) string {
	var pairs string
	switch state {
	case "waiting":
		pairs = "state=done"
	case "attention":
		pairs = "state=blocked:kind=permission"
	default:
		pairs = "state=clear"
	}
	if app = sanitizeApp(app); app != "" {
		pairs += ":app=" + app
	}
	return "\033]7501;" + pairs + "\033\\"
}

func sanitizeApp(app string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			return r
		}
		return -1
	}, app)
}
