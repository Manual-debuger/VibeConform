package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// status is a gate's outcome. confirm is an item for the person: the
// command cannot check it.
type status string

const (
	pass       status = "PASS"
	fail       status = "FAIL"
	unverified status = "UNVERIFIED"
	confirm    status = "CONFIRM"
)

// soak is gate 3's minimum age of the candidate (ADR 0007).
const soak = 7 * 24 * time.Hour

// gate is one gate's outcome and the lines that explain it.
type gate struct {
	name   string
	status status
	lines  []string
}

// candidate is the tag check reads: a preview that would become a
// release, or a PATCH release, which has no preview.
type candidate struct {
	version
	sha  string
	date time.Time
}

func check(args []string, e env) int {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		say(e.stderr, "release check: want one candidate tag, e.g. release check v0.16.0-alpha.2\n", usageText)
		return exitError
	}
	c, err := e.candidate(args[0])
	if err != nil {
		sayln(e.stderr, "release check:", err)
		return exitError
	}
	var gates []gate
	if c.isPreview() {
		sayf(e.stdout, "Release gate for %s (%s), the candidate for %s (ADR 0007)\n\n", c.tag, shortSHA(c.sha), c.release())
		g3, err := e.gateSoak(c)
		if err != nil {
			sayln(e.stderr, "release check:", err)
			return exitError
		}
		gates = []gate{e.gateDogfood(c), gateAdopter(c), g3, gateNotes()}
	} else {
		sayf(e.stdout, "Release gate for %s (%s), a PATCH release: gates 1 and 4 only (ADR 0007)\n\n", c.tag, shortSHA(c.sha))
		gates = []gate{e.gateDogfood(c), gateNotes()}
	}
	var failed []string
	for _, g := range gates {
		sayf(e.stdout, "%s: %s\n", g.name, g.status)
		for _, l := range g.lines {
			sayf(e.stdout, "  %s\n", l)
		}
		if g.status == fail {
			failed = append(failed, g.name)
		}
	}
	if len(failed) > 0 {
		sayf(e.stdout, "\nNot ready: %s failed.\n", strings.Join(failed, " and "))
		return exitFail
	}
	sayln(e.stdout, "\nNo gate the command checks failed. Confirm the other items before you push the tag.")
	return exitOK
}

// candidate reads the tag: its commit and its date, the tagger's for an
// annotated tag and the commit's for a lightweight one.
func (e env) candidate(tag string) (candidate, error) {
	v, err := parseVersion(tag)
	if err != nil {
		return candidate{}, err
	}
	if !v.isPreview() && v.patch == 0 {
		return candidate{}, fmt.Errorf("%s is a MINOR release; its candidate is its last preview, %s-alpha.N", tag, tag)
	}
	ref := "refs/tags/" + tag
	sha, err := e.git("rev-list", "-n", "1", ref)
	if err != nil {
		return candidate{}, fmt.Errorf("no tag %s in this repository; a PATCH release can be tagged locally and checked before the tag is pushed: %w", tag, err)
	}
	out, err := e.git("for-each-ref", "--format=%(creatordate:unix)", ref)
	if err != nil {
		return candidate{}, err
	}
	secs, err := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	if err != nil {
		return candidate{}, fmt.Errorf("the date of %s: %w", tag, err)
	}
	return candidate{version: v, sha: sha, date: time.Unix(secs, 0).UTC()}, nil
}

// gateDogfood is gate 1: the dogfood files pin the candidate, and the
// Contract and Examples workflows passed on its commit.
func (e env) gateDogfood(c candidate) gate {
	g := gate{name: "Gate 1, dogfood", status: pass}
	problems, err := e.checkPins(c)
	switch {
	case err != nil:
		g.status = fail
		g.lines = append(g.lines, "pins: FAIL: "+err.Error())
	case len(problems) > 0:
		g.status = fail
		g.lines = append(g.lines, "pins: FAIL")
		for _, p := range problems {
			g.lines = append(g.lines, "  "+p)
		}
	default:
		g.lines = append(g.lines, "pins: PASS, every dogfood file pins "+c.tag+" and the setup action pins "+shortSHA(c.sha))
	}
	ci, line := e.checkCI(c.sha)
	g.lines = append(g.lines, fmt.Sprintf("CI: %s, %s", ci, line))
	if ci == fail {
		g.status = fail
	} else if ci == unverified && g.status == pass {
		g.status = unverified
	}
	return g
}

func gateAdopter(c candidate) gate {
	return gate{name: "Gate 2, an adopter", status: confirm, lines: []string{
		"A repository outside this one is upgraded to " + c.tag + " with the setup skill's upgrade flow,",
		"its CI's vibe audit says conformant, each finding is classified, and no contract change is open.",
	}}
}

// gateSoak is gate 3: the candidate is at least 7 days old, and only
// changes that do not need a new candidate landed on main since.
func (e env) gateSoak(c candidate) (gate, error) {
	g := gate{name: "Gate 3, soak", status: pass}
	age := e.now().Sub(c.date)
	verdict := "at least 7"
	if age < soak {
		g.status = fail
		verdict = "want at least 7"
	}
	g.lines = append(g.lines, fmt.Sprintf("published %d days ago (%s), %s",
		int(age/(24*time.Hour)), c.date.Format(time.DateOnly), verdict))
	branch := e.mainRef()
	tip, err := e.git("log", "-1", "--format=%H %cs", branch)
	if err != nil {
		return gate{}, err
	}
	sha, date, _ := strings.Cut(tip, " ")
	branchAt := fmt.Sprintf("%s (at %s, %s)", branch, shortSHA(sha), date)
	since, err := e.commits("--no-merges", c.tag+".."+branch)
	if err != nil {
		return gate{}, err
	}
	var refused []string
	for _, cm := range since {
		ok, err := e.soakAllows(cm)
		if err != nil {
			return gate{}, err
		}
		if !ok {
			refused = append(refused, "  "+cm.short()+" "+cm.subject())
		}
	}
	if len(refused) == 0 {
		g.lines = append(g.lines, fmt.Sprintf("%s on %s since %s: only fixes, documentation, tests and CI", pluralCommits(len(since)), branchAt, c.tag))
		return g, nil
	}
	g.status = fail
	g.lines = append(g.lines, fmt.Sprintf("%d of %s on %s since %s need a new candidate:", len(refused), pluralCommits(len(since)), branchAt, c.tag))
	g.lines = append(g.lines, refused...)
	return g, nil
}

// soakAllows reports whether a commit may land during the soak: a fix,
// documentation, a test or CI, or a build change that touches only the
// GitHub configuration, such as Dependabot's bump of an action (spec
// 0081, ADR 0007's amendment of 2026-12-27).
func (e env) soakAllows(c commit) (bool, error) {
	k := parseMessage(c.message)
	switch k.typ {
	case "fix", "docs", "test", "ci":
		return true, nil
	case "build":
		files, err := e.changedFiles(c.sha)
		if err != nil {
			return false, err
		}
		for _, f := range files {
			if !strings.HasPrefix(f, ".github/") {
				return false, nil
			}
		}
		return len(files) > 0, nil
	}
	return false, nil
}

// mainRef is main as the remote has it when the clone knows the remote,
// so that a stale local main does not hide what landed. The check does
// not fetch; gate 3 prints the tip it read, so a stale one shows.
func (e env) mainRef() string {
	if _, err := e.git("rev-parse", "-q", "--verify", "refs/remotes/origin/main"); err == nil {
		return "origin/main"
	}
	return "main"
}

func gateNotes() gate {
	return gate{name: "Gate 4, release notes", status: confirm, lines: []string{
		"The notes name every breaking change since the previous release, or say there is none.",
		"Print the draft with task release:notes.",
	}}
}
