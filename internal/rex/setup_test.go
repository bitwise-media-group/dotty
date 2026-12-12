// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package rex

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestSetup pins the client action sequence against the first app client:
// both themes imported from the themes directory, the scheme following the
// system and the tint on, then the config reloaded.
func TestSetup(t *testing.T) {
	f := &fakeRunner{
		replies: map[string]string{"client ls": `{"clients":[{"client_id":"client:ctl"},` +
			`{"client_id":"client:mac","info":{"kind":"app"}}]}`},
	}
	if err := Setup(context.Background(), f, "/home/x/.config/rex/themes"); err != nil {
		t.Fatalf("Setup: %v", err)
	}
	do := func(args ...string) []string { return append([]string{"rex", "-C", "client:mac", "do"}, args...) }
	assertCalls(t, f.calls, [][]string{
		{"rex", "client", "ls", "--json"},
		do("client.theme.import", "path=/home/x/.config/rex/themes/cyberdream-light"),
		do("client.theme.import", "path=/home/x/.config/rex/themes/cyberdream"),
		do("client.setting.interface.appearance.scheme", "value=auto"),
		do("client.setting.interface.appearance.tint", "value=true"),
		{"rex", "config", "reload"},
	})
}

// TestSetupFails reports the two ways the app is out of reach: no app
// connected, and an app that refuses the actions (Remote Control off).
func TestSetupFails(t *testing.T) {
	tests := []struct {
		name    string
		f       *fakeRunner
		wantErr error
		wantMsg string
	}{
		{
			name:    "no app connected",
			f:       &fakeRunner{replies: map[string]string{"client ls": `{"clients":[]}`}},
			wantErr: ErrNoClient,
		},
		{
			name: "app refuses",
			f: &fakeRunner{
				replies: map[string]string{"client ls": `{"clients":[{"client_id":"client:mac","info":{"kind":"app"}}]}`},
				fail:    map[string]error{"-C": errors.New("remote control is off")},
			},
			wantMsg: "client.theme.import",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Setup(context.Background(), tt.f, "/themes")
			if err == nil {
				t.Fatal("Setup succeeded, want an error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("Setup error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantMsg != "" && !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("Setup error = %v, want it to name %s", err, tt.wantMsg)
			}
		})
	}
}

// TestSetupTerminfo runs rex's own terminfo setup and wraps its failure.
func TestSetupTerminfo(t *testing.T) {
	f := &fakeRunner{}
	if err := SetupTerminfo(context.Background(), f); err != nil {
		t.Fatalf("SetupTerminfo: %v", err)
	}
	assertCalls(t, f.calls, [][]string{{"rex", "terminfo", "setup"}})

	f = &fakeRunner{fail: map[string]error{"terminfo": errors.New("ssh too old")}}
	err := SetupTerminfo(context.Background(), f)
	if err == nil || !strings.Contains(err.Error(), "rex terminfo setup") ||
		!strings.Contains(err.Error(), "ssh too old") {
		t.Errorf("SetupTerminfo error = %v, want it wrapped", err)
	}
}
