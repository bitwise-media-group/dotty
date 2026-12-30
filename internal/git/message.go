// Copyright 2026 Bitwise Media Group Ltd.
// SPDX-License-Identifier: MIT

package git

import (
	"regexp"
	"slices"
	"strings"
)

// SummaryTitleSHA is the Layer.TitleSHA of a layer whose pull request text
// summarises all of its commits instead of quoting one. It is not hexadecimal,
// so it can never match a commit.
const SummaryTitleSHA = "summary"

var (
	breakingSubject = regexp.MustCompile(`^[A-Za-z]+(\([^)]*\))?!:`)
	featSubject     = regexp.MustCompile(`^feat(\([^)]*\))?:`)
	fixSubject      = regexp.MustCompile(`^fix(\([^)]*\))?:`)

	// trailer is a "Key: value" line. Conventional Commits also spells one
	// key with a space, which git itself does not accept.
	trailer         = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*:\s+\S`)
	breakingTrailer = regexp.MustCompile(`^BREAKING[ -]CHANGE:\s+\S`)
	breakingFooter  = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE:\s`)
	// issueTrailer is a reference GitHub acts on wherever it appears, such as
	// "Closes #12" or "Fixes: owner/repo#12".
	issueTrailer = regexp.MustCompile(`(?i)^(close[sd]?|fix(e[sd])?|resolve[sd]?|refs?):?\s+\S*#\d+`)
)

// IsBreaking reports whether a Conventional Commit subject marks a breaking
// change with "!": "feat!: …" or "feat(scope)!: …".
func IsBreaking(subject string) bool { return breakingSubject.MatchString(subject) }

// MustKeepMessage reports whether dropping c's message from a squash would
// lose a breaking change, marked in the subject or by a footer: the release
// would then get too low a version.
func MustKeepMessage(c Commit) bool {
	return IsBreaking(c.Subject) || breakingFooter.MatchString(c.Body)
}

// PrimaryCommit picks the commit that names a group, given oldest first: the
// first breaking one, else the first feat, else the first fix, else the
// oldest. The commits must not be empty.
func PrimaryCommit(commits []Commit) Commit {
	for _, matches := range []func(string) bool{
		IsBreaking, featSubject.MatchString, fixSubject.MatchString,
	} {
		if i := slices.IndexFunc(commits, func(c Commit) bool { return matches(c.Subject) }); i >= 0 {
			return commits[i]
		}
	}
	return commits[0]
}

// SplitTrailers separates the trailer block that ends a commit body from the
// text above it. The last paragraph is a trailer block when every line in it
// is a trailer or continues one. Each returned trailer keeps its continuation
// lines.
//
// Two kinds of footer stay in the text because they are read from there:
// BREAKING CHANGE, which decides the next version, and issue references, which
// close issues.
func SplitTrailers(body string) (text string, trailers []string) {
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	head, last := "", body
	if i := strings.LastIndex(body, "\n\n"); i >= 0 {
		head, last = body[:i], body[i+2:]
	}

	var entries []string // each a trailer with its continuation lines
	for line := range strings.SplitSeq(last, "\n") {
		switch {
		case trailer.MatchString(line), breakingTrailer.MatchString(line), issueTrailer.MatchString(line):
			entries = append(entries, line)
		case len(entries) > 0 && strings.TrimLeft(line, " \t") != line:
			entries[len(entries)-1] += "\n" + line
		default:
			return body, nil
		}
	}

	var footers []string
	for _, e := range entries {
		if breakingTrailer.MatchString(e) || issueTrailer.MatchString(e) {
			footers = append(footers, e)
		} else {
			trailers = append(trailers, e)
		}
	}
	return joinParagraphs(head, strings.Join(footers, "\n")), trailers
}

// SummariseCommits describes several commits, given oldest first, as one: the
// primary commit's subject over every commit's body without its trailers. The
// result carries SummaryTitleSHA in place of a commit.
func SummariseCommits(commits []Commit) Commit {
	bodies := make([]string, len(commits))
	for i, c := range commits {
		bodies[i], _ = SplitTrailers(c.Body)
	}
	return Commit{
		SHA:     SummaryTitleSHA,
		Subject: PrimaryCommit(commits).Subject,
		Body:    joinParagraphs(bodies...),
	}
}

// SquashMessage combines the messages of commits, given oldest first, into one
// commit message: the primary commit's subject and body, then the subject and
// body of each other commit, then every distinct trailer in a single block at
// the end, which is where git and GitHub look for Co-authored-by.
func SquashMessage(commits []Commit) string {
	primary := PrimaryCommit(commits)
	ordered := []Commit{primary}
	for _, c := range commits {
		if c.SHA != primary.SHA {
			ordered = append(ordered, c)
		}
	}
	var parts, trailers []string
	for _, c := range ordered {
		text, ts := SplitTrailers(c.Body)
		parts = append(parts, c.Subject, text)
		for _, t := range ts {
			if !slices.Contains(trailers, t) {
				trailers = append(trailers, t)
			}
		}
	}
	return joinParagraphs(append(parts, strings.Join(trailers, "\n"))...) + "\n"
}

// joinParagraphs joins the parts that have any text with blank lines.
func joinParagraphs(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, "\n\n")
}
