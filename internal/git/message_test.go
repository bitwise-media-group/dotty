// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package git

import (
	"slices"
	"strings"
	"testing"
)

func TestIsBreaking(t *testing.T) {
	cases := []struct {
		subject string
		want    bool
	}{
		{"feat!: drop v1", true},
		{"feat(api)!: drop v1", true},
		{"chore(deps)!: bump", true},
		{"feat: drop v1", false},
		{"feat(api): drop v1!", false},
		{"feat: wow!: not a marker", false},
		{"!: no type", false},
		{"", false},
	}
	for _, c := range cases {
		if got := IsBreaking(c.subject); got != c.want {
			t.Errorf("IsBreaking(%q) = %v, want %v", c.subject, got, c.want)
		}
	}
}

func TestPrimaryCommit(t *testing.T) {
	cases := []struct {
		name     string
		subjects []string
		want     string
	}{
		{"breaking beats an earlier feat", []string{"feat: a", "fix!: b", "feat!: c"}, "fix!: b"},
		{"feat beats an earlier fix", []string{"chore: a", "fix: b", "feat(x): c", "feat: d"}, "feat(x): c"},
		{"fix beats an earlier chore", []string{"docs: a", "fix(x): b", "fix: c"}, "fix(x): b"},
		{"otherwise the oldest", []string{"docs: a", "chore: b"}, "docs: a"},
		{"lookalike types do not count", []string{"wip", "feature: a", "fixup: b"}, "wip"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var commits []Commit
			for _, s := range c.subjects {
				commits = append(commits, Commit{Subject: s})
			}
			if got := PrimaryCommit(commits).Subject; got != c.want {
				t.Errorf("PrimaryCommit(%q) = %q, want %q", c.subjects, got, c.want)
			}
		})
	}
}

func TestSplitTrailers(t *testing.T) {
	cases := []struct {
		name         string
		body         string
		wantText     string
		wantTrailers []string
	}{
		{"empty", "", "", nil},
		{"text only", "Why this.\n\nAnd that.", "Why this.\n\nAnd that.", nil},
		{
			name:         "text and trailers",
			body:         "Why this.\n\nSigned-off-by: A <a@x>\nCo-authored-by: B <b@x>\n",
			wantText:     "Why this.",
			wantTrailers: []string{"Signed-off-by: A <a@x>", "Co-authored-by: B <b@x>"},
		},
		{
			name:         "trailers only",
			body:         "Signed-off-by: A <a@x>",
			wantTrailers: []string{"Signed-off-by: A <a@x>"},
		},
		{
			name:         "a breaking footer stays in the text",
			body:         "Why.\n\nBREAKING CHANGE: v1 is gone,\n  use v2\nSigned-off-by: A <a@x>",
			wantText:     "Why.\n\nBREAKING CHANGE: v1 is gone,\n  use v2",
			wantTrailers: []string{"Signed-off-by: A <a@x>"},
		},
		{
			name:     "the hyphenated breaking footer stays too",
			body:     "BREAKING-CHANGE: v1 is gone",
			wantText: "BREAKING-CHANGE: v1 is gone",
		},
		{
			name:         "issue references stay in the text",
			body:         "Why.\n\nCloses #12\nFixes: acme/widgets#13\nSigned-off-by: A <a@x>",
			wantText:     "Why.\n\nCloses #12\nFixes: acme/widgets#13",
			wantTrailers: []string{"Signed-off-by: A <a@x>"},
		},
		{
			name:         "a continuation line stays with its trailer",
			body:         "Why.\n\nReviewed-by: A\n  and B",
			wantText:     "Why.",
			wantTrailers: []string{"Reviewed-by: A\n  and B"},
		},
		{
			name:     "prose with a colon is not a trailer block",
			body:     "Why.\n\nNote: this line\nruns on as prose.",
			wantText: "Why.\n\nNote: this line\nruns on as prose.",
		},
		{
			name:     "trailers above the last paragraph are text",
			body:     "Signed-off-by: A <a@x>\n\nPostscript.",
			wantText: "Signed-off-by: A <a@x>\n\nPostscript.",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			text, trailers := SplitTrailers(c.body)
			if text != c.wantText {
				t.Errorf("SplitTrailers() text = %q, want %q", text, c.wantText)
			}
			if !slices.Equal(trailers, c.wantTrailers) {
				t.Errorf("SplitTrailers() trailers = %q, want %q", trailers, c.wantTrailers)
			}
		})
	}
}

// Commit bodies are free text, so splitting one must never lose any of it.
func FuzzSplitTrailers(f *testing.F) {
	f.Add("Why.\n\nSigned-off-by: A <a@x>")
	f.Add("BREAKING CHANGE: x\n y\nCloses #1")
	f.Add("\n\n\n")
	f.Add(" indented\n\n\tmore")
	f.Fuzz(func(t *testing.T, body string) {
		text, trailers := SplitTrailers(body)
		got := strings.Fields(text + "\n" + strings.Join(trailers, "\n"))
		want := strings.Fields(body)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("SplitTrailers(%q) = %q, %q: words changed", body, text, trailers)
		}
	})
}

func TestSummariseCommits(t *testing.T) {
	got := SummariseCommits([]Commit{
		{SHA: "a", Subject: "fix: first", Body: "First body.\n\nSigned-off-by: A <a@x>"},
		{SHA: "b", Subject: "chore: silent"},
		{SHA: "c", Subject: "feat: last", Body: "Last body.\n\nBREAKING CHANGE: v1 is gone"},
	})
	want := Commit{
		SHA:     SummaryTitleSHA,
		Subject: "feat: last",
		Body:    "First body.\n\nLast body.\n\nBREAKING CHANGE: v1 is gone",
	}
	if got != want {
		t.Errorf("SummariseCommits() = %+v, want %+v", got, want)
	}
}
