// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package rex

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// fakeRunner scripts Output replies by the rex verb path they start with and
// records every call so tests can assert the exact argv sequence.
type fakeRunner struct {
	installed map[string]string // agent bin -> resolved path
	replies   map[string]string // "verb sub" prefix of the argv -> stdout
	fail      map[string]error  // same keys -> error
	calls     [][]string
}

func (f *fakeRunner) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string{name}, args...))
	joined := strings.Join(args, " ")
	for prefix, err := range f.fail {
		if strings.HasPrefix(joined, prefix) {
			return nil, err
		}
	}
	for prefix, out := range f.replies {
		if strings.HasPrefix(joined, prefix) {
			return []byte(out), nil
		}
	}
	return nil, nil
}

func (f *fakeRunner) LookPath(name string) (string, error) {
	if path, ok := f.installed[name]; ok {
		return path, nil
	}
	return "", errors.New(name + " not found")
}

func assertCalls(t *testing.T, got, want [][]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("calls = %d, want %d:\n%q", len(got), len(want), got)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Errorf("call %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestNewSession pins the full layout sequence: the editor session, its 10%
// shell split anchored on the editor block, the shell window, and a window
// per installed agent only, in devsession order, each labelled with the repo.
func TestNewSession(t *testing.T) {
	f := &fakeRunner{
		installed: map[string]string{
			"claude": "/opt/homebrew/bin/claude",
			"grok":   "/opt/homebrew/bin/grok",
			"pi":     "/opt/homebrew/bin/pi",
		},
		replies: map[string]string{
			"new ": `{"session_id":"session:01",` +
				`"initial_windows":[{"window_id":"window:01","block_ids":["block:01"],"revision":1}]}`,
		},
	}
	id, err := NewSession(context.Background(), f, "dotty", "/repo/dotty", "nvim")
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	if id != "session:01" {
		t.Errorf("session id = %q, want session:01", id)
	}

	assertCalls(t, f.calls, [][]string{
		{"rex", "new", "dotty", "--cwd", "/repo/dotty", "--window", "nvim · dotty", "--json", "--", "nvim", "."},
		{"rex", "split", "-s", "session:01", "-b", "block:01", "--split", "below", "--ratio", "10", "--focus=false",
			"--cwd", "/repo/dotty"},
		{"rex", "window", "new", "-s", "session:01", "zsh · dotty", "--cwd", "/repo/dotty", "--focus=false"},
		{"rex", "window", "new", "-s", "session:01", "claude · dotty", "--cwd", "/repo/dotty",
			"--focus=false", "--", "/opt/homebrew/bin/claude"},
		{"rex", "window", "new", "-s", "session:01", "grok · dotty", "--cwd", "/repo/dotty",
			"--focus=false", "--", "/opt/homebrew/bin/grok", "--trust"},
		{"rex", "window", "new", "-s", "session:01", "pi · dotty", "--cwd", "/repo/dotty",
			"--focus=false", "--", "/opt/homebrew/bin/pi"},
	})
}

// TestNewSessionEditorArgs threads a multi-word editor into the first window,
// labelled with the editor's basename, and splits without an anchor when the
// reply names no block.
func TestNewSessionEditorArgs(t *testing.T) {
	f := &fakeRunner{replies: map[string]string{"new ": `{"session_id":"session:02","initial_windows":[]}`}}
	if _, err := NewSession(context.Background(), f, "s", "/repo/s", "/usr/local/bin/code", "--wait"); err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	wantNew := []string{"rex", "new", "s", "--cwd", "/repo/s", "--window", "code · s", "--json", "--",
		"/usr/local/bin/code", "--wait", "."}
	if !slices.Equal(f.calls[0], wantNew) {
		t.Errorf("new call = %q, want %q", f.calls[0], wantNew)
	}
	wantSplit := []string{"rex", "split", "-s", "session:02", "--split", "below", "--ratio", "10", "--focus=false",
		"--cwd", "/repo/s"}
	if !slices.Equal(f.calls[1], wantSplit) {
		t.Errorf("split call = %q, want %q", f.calls[1], wantSplit)
	}
}

// TestNewSessionFails surfaces a failed or unreadable `rex new` as an error
// and abandons the layout instead of building windows into nothing.
func TestNewSessionFails(t *testing.T) {
	tests := []struct {
		name  string
		f     *fakeRunner
		wants string
	}{
		{
			name:  "rex new fails",
			f:     &fakeRunner{fail: map[string]error{"new ": errors.New("server unreachable")}},
			wants: "server unreachable",
		},
		{
			name:  "reply without an id",
			f:     &fakeRunner{replies: map[string]string{"new ": `{}`}},
			wants: "unexpected reply",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSession(context.Background(), tt.f, "dotty", "/repo/dotty", "nvim")
			if err == nil || !strings.Contains(err.Error(), "create rex session dotty") ||
				!strings.Contains(err.Error(), tt.wants) {
				t.Errorf("NewSession error = %v, want a create failure mentioning %q", err, tt.wants)
			}
			if len(tt.f.calls) != 1 {
				t.Errorf("calls = %q, want the layout abandoned after rex new", tt.f.calls)
			}
		})
	}
}

// TestSessionID matches the session by label and reports ErrNoSession when
// nothing carries it.
func TestSessionID(t *testing.T) {
	tests := []struct {
		name    string
		reply   string
		want    string
		wantErr error
	}{
		{
			name:  "matched by label",
			reply: `{"sessions":[{"session_id":"session:01","label":"web"},{"session_id":"session:02","label":"dotty"}]}`,
			want:  "session:02",
		},
		{
			name:    "no match",
			reply:   `{"sessions":[{"session_id":"session:01","label":"web"}]}`,
			wantErr: ErrNoSession,
		},
		{name: "no sessions", reply: `{"sessions":[]}`, wantErr: ErrNoSession},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRunner{replies: map[string]string{"ls": tt.reply}}
			got, err := SessionID(context.Background(), f, "dotty")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("SessionID error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("SessionID = %q, want %q", got, tt.want)
			}
			assertCalls(t, f.calls, [][]string{{"rex", "ls", "--json"}})
		})
	}
}

// TestAttach pins the client the session switch targets: the one named, the
// first app otherwise (skipping the app's info-less control connection and
// command-line clients), and Rex's own pick when no app is connected.
func TestAttach(t *testing.T) {
	tests := []struct {
		name    string
		client  string
		clients string
		want    [][]string
	}{
		{
			name:   "named client",
			client: "client:mac",
			want:   [][]string{{"rex", "-C", "client:mac", "do", "session.select", "session_id=session:01"}},
		},
		{
			name: "first listed app",
			clients: `{"clients":[{"client_id":"client:ctl"},{"client_id":"client:cli","info":{"kind":"cli"}},` +
				`{"client_id":"client:app","info":{"kind":"app"}},{"client_id":"client:ipad","info":{"kind":"app"}}]}`,
			want: [][]string{
				{"rex", "client", "ls", "--json"},
				{"rex", "-C", "client:app", "do", "session.select", "session_id=session:01"},
			},
		},
		{
			name:    "no listed app",
			clients: `{"clients":[{"client_id":"client:cli","info":{"kind":"cli"}}]}`,
			want: [][]string{
				{"rex", "client", "ls", "--json"},
				{"rex", "do", "session.select", "session_id=session:01"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRunner{replies: map[string]string{"client ls": tt.clients}}
			if err := Attach(context.Background(), f, tt.client, "session:01"); err != nil {
				t.Fatalf("Attach: %v", err)
			}
			assertCalls(t, f.calls, tt.want)
		})
	}
}

// TestAttachFails points at Remote Control, the usual reason the app refuses.
func TestAttachFails(t *testing.T) {
	f := &fakeRunner{fail: map[string]error{"-C": errors.New("remote control is off")}}
	err := Attach(context.Background(), f, "client:mac", "session:01")
	if err == nil || !strings.Contains(err.Error(), "Remote Control") {
		t.Errorf("Attach error = %v, want a Remote Control hint", err)
	}
}
