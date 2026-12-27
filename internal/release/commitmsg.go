package main

import (
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
)

// types are the commit types of the convention (AGENTS.md, spec 0081).
var types = []string{"feat", "fix", "perf", "refactor", "docs", "test", "build", "ci", "chore", "revert"}

// subjectRE is type(scope)!: description, with the scope and ! optional
// and a scope without spaces or parentheses.
var subjectRE = regexp.MustCompile(`^([a-z]+)(?:\(([^\s()]+)\))?(!)?: (\S.*)$`)

// footerRE is a BREAKING CHANGE footer, which the convention also
// spells BREAKING-CHANGE.
var footerRE = regexp.MustCompile(`(?m)^BREAKING[ -]CHANGE: \S`)

// kind is what a commit message, its subject and its footers, says
// about the commit.
type kind struct {
	ok       bool
	typ      string
	breaking bool
}

func parseMessage(message string) kind {
	subject, body, _ := strings.Cut(message, "\n")
	m := subjectRE.FindStringSubmatch(strings.TrimSpace(subject))
	if m == nil || !slices.Contains(types, m[1]) {
		return kind{}
	}
	return kind{ok: true, typ: m[1], breaking: m[3] == "!" || footerRE.MatchString(body)}
}

// exempt reports whether a commit is outside the convention: a merge
// commit, or the commit GitHub's revert button makes.
func exempt(c commit) bool {
	return c.parents > 1 || strings.HasPrefix(c.subject(), `Revert "`)
}

var expectedForm = `Expected: type(scope)!: description
  The scope and ! are optional; the scope has no spaces.
  Types: ` + strings.Join(types, ", ") + `
  Example: fix(guard): refuse rm -rf through env
A breaking change takes ! before the colon, or a footer
"BREAKING CHANGE: <how to move past it>".
`

func commitMsg(args []string, e env) int {
	switch {
	case len(args) == 2 && args[0] == "--range":
		return commitMsgRange(args[1], e)
	case len(args) == 1 && !strings.HasPrefix(args[0], "-"):
		return commitMsgFile(args[0], e)
	}
	say(e.stderr, "release commit-msg: want a message file, or --range <base>..<head>\n", usageText)
	return exitError
}

// commitMsgFile checks the message the commit-msg hook hands over. A
// merge in progress is exempt, and so are the fixup!, squash! and amend!
// commits that git commit --fixup makes: they exist to be squashed
// before a pull request, and the range check refuses any that are not.
func commitMsgFile(path string, e env) int {
	data, err := os.ReadFile(path) // #nosec G304 G703 -- the message file git hands the hook
	if err != nil {
		sayln(e.stderr, "release commit-msg:", err)
		return exitError
	}
	message := hookMessage(string(data))
	if _, err := e.git("rev-parse", "-q", "--verify", "MERGE_HEAD"); err == nil {
		return exitOK
	}
	c := commit{message: message}
	for _, p := range []string{"fixup! ", "squash! ", "amend! "} {
		if strings.HasPrefix(c.subject(), p) {
			return exitOK
		}
	}
	if exempt(c) || parseMessage(message).ok {
		return exitOK
	}
	sayf(e.stderr, "The commit message does not follow the commit convention (AGENTS.md):\n  %s\n%s",
		c.subject(), expectedForm)
	return exitFail
}

// hookMessage is the message git will record: comment lines dropped, and
// nothing below the scissors line git commit --verbose adds.
func hookMessage(raw string) string {
	var kept []string
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "# ------------------------ >8 ------------------------") {
			break
		}
		if !strings.HasPrefix(line, "#") {
			kept = append(kept, line)
		}
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

// commitMsgRange checks every commit of a range, as CI does for a pull
// request, and lists each one that does not follow the convention.
func commitMsgRange(revs string, e env) int {
	if !strings.Contains(revs, "..") {
		sayf(e.stderr, "release commit-msg: --range wants <base>..<head>, not %q\n", revs)
		return exitError
	}
	list, err := e.commits(revs)
	if err != nil {
		sayln(e.stderr, "release commit-msg:", err)
		return exitError
	}
	bad := badCommits(list)
	if len(bad) == 0 {
		sayf(e.stdout, "%s in %s, none outside the commit convention\n", pluralCommits(len(list)), revs)
		return exitOK
	}
	reportBadCommits(e.stderr, bad, len(list), revs)
	return exitFail
}

func badCommits(list []commit) []commit {
	var bad []commit
	for _, c := range list {
		if !exempt(c) && !parseMessage(c.message).ok {
			bad = append(bad, c)
		}
	}
	return bad
}

func reportBadCommits(w io.Writer, bad []commit, total int, revs string) {
	var b strings.Builder
	sayf(&b, "%d of %d commits in %s do not follow the commit convention (AGENTS.md):\n", len(bad), total, revs)
	for _, c := range bad {
		sayf(&b, "  %s %s\n", c.short(), c.subject())
	}
	b.WriteString(expectedForm)
	b.WriteString("Reword them with git rebase -i, then push again.\n")
	say(w, b.String())
}
