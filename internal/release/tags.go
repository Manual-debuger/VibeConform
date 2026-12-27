package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/mod/semver"
)

// version is a tag of ADR 0007's scheme: vX.Y.Z, or a preview
// vX.Y.Z-alpha.N.
type version struct {
	tag                 string
	major, minor, patch int
	// preview is N of -alpha.N, 0 for a release.
	preview int
}

var previewRE = regexp.MustCompile(`^-alpha\.([1-9][0-9]*)$`)

// parseVersion reads a tag of the scheme. Any other semver prerelease,
// such as -beta.1, is not one: ADR 0007 uses neither -beta.N nor -rc.N.
func parseVersion(tag string) (version, error) {
	if !semver.IsValid(tag) || semver.Canonical(tag) != tag {
		return version{}, fmt.Errorf("%q is not a version tag vX.Y.Z or vX.Y.Z-alpha.N", tag)
	}
	v := version{tag: tag}
	core := strings.TrimPrefix(strings.TrimSuffix(tag, semver.Prerelease(tag)), "v")
	parts := strings.Split(core, ".")
	nums := []*int{&v.major, &v.minor, &v.patch}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return version{}, fmt.Errorf("%q: %w", tag, err)
		}
		*nums[i] = n
	}
	if pre := semver.Prerelease(tag); pre != "" {
		m := previewRE.FindStringSubmatch(pre)
		if m == nil {
			return version{}, fmt.Errorf("%q is not a preview vX.Y.Z-alpha.N (ADR 0007)", tag)
		}
		v.preview, _ = strconv.Atoi(m[1])
	}
	return v, nil
}

func (v version) isPreview() bool { return v.preview > 0 }

// release is the release a preview becomes, or the release itself.
func (v version) release() string {
	return fmt.Sprintf("v%d.%d.%d", v.major, v.minor, v.patch)
}

// tags lists the version tags of the scheme that are reachable from
// ref, ordered by semver precedence, lowest first (ADR 0010: text order
// puts alpha.10 before alpha.9).
func (e env) tags(ref string) ([]version, error) {
	out, err := e.git("tag", "--list", "v*", "--merged", ref)
	if err != nil {
		return nil, err
	}
	var list []version
	for _, t := range strings.Fields(out) {
		if v, err := parseVersion(t); err == nil {
			list = append(list, v)
		}
	}
	slices.SortFunc(list, func(a, b version) int { return semver.Compare(a.tag, b.tag) })
	return list, nil
}

// next prints the tags ADR 0007's scheme suggests after the latest tag
// reachable from HEAD, and the commits that decided them.
func next(args []string, e env) int {
	if len(args) != 0 {
		say(e.stderr, "release next: takes no argument\n", usageText)
		return exitUsage
	}
	list, err := e.tags("HEAD")
	if err != nil {
		sayln(e.stderr, "release next:", err)
		return exitUsage
	}
	if len(list) == 0 {
		sayln(e.stdout, "No version tag yet. The first preview is v0.1.0-alpha.1 (ADR 0007).")
		return exitOK
	}
	latest := list[len(list)-1]
	since, err := e.commits(latest.tag + "..HEAD")
	if err != nil {
		sayln(e.stderr, "release next:", err)
		return exitUsage
	}
	var shipped []commit
	for _, c := range since {
		if c.parents < 2 {
			shipped = append(shipped, c)
		}
	}
	if latest.isPreview() {
		err = suggestAfterPreview(e, latest, shipped)
	} else {
		suggestAfterRelease(e, latest, shipped)
	}
	if err != nil {
		sayln(e.stderr, "release next:", err)
		return exitUsage
	}
	return exitOK
}

func suggestAfterPreview(e env, latest version, since []commit) error {
	sha, err := e.git("rev-list", "-n", "1", latest.tag)
	if err != nil {
		return err
	}
	sayf(e.stdout, "Latest tag: %s, a preview, %s.\n", latest.tag, countCommits(len(since)))
	if len(since) == 0 {
		sayln(e.stdout, "Next preview: none; no commit since the latest tag.")
	} else {
		sayf(e.stdout, "Next preview: %s-alpha.%d\n", latest.release(), latest.preview+1)
	}
	sayf(e.stdout, "Release: %s on %s, the commit of %s, once task release:check -- %s passes.\n",
		latest.release(), sha[:12], latest.tag, latest.tag)
	listCommits(e, "Commits since "+latest.tag+":", since)
	return nil
}

func suggestAfterRelease(e env, latest version, since []commit) {
	sayf(e.stdout, "Latest tag: %s, a release, %s.\n", latest.tag, countCommits(len(since)))
	if len(since) == 0 {
		sayln(e.stdout, "Next: no new tag; no commit since the latest tag.")
		return
	}
	var deciding []commit
	for _, c := range since {
		if k := parseMessage(c.message); k.typ == "feat" || k.breaking {
			deciding = append(deciding, c)
		}
	}
	if len(deciding) == 0 {
		sayf(e.stdout, "Next: v%d.%d.%d, a PATCH release with no preview: no feature and no breaking change landed.\n",
			latest.major, latest.minor, latest.patch+1)
		listCommits(e, "Decided by:", since)
		return
	}
	// While major is 0 a breaking change goes in the next MINOR, and
	// v1.0.0 is a person's decision (ADR 0007, decision 5).
	nextMinor := fmt.Sprintf("v%d.%d.0-alpha.1", latest.major, latest.minor+1)
	if latest.major > 0 && hasBreaking(deciding) {
		nextMinor = fmt.Sprintf("v%d.0.0-alpha.1", latest.major+1)
	}
	sayf(e.stdout, "Next: %s, a preview: a feature or a breaking change landed.\n", nextMinor)
	listCommits(e, "Decided by:", deciding)
}

func hasBreaking(list []commit) bool {
	return slices.ContainsFunc(list, func(c commit) bool { return parseMessage(c.message).breaking })
}

func countCommits(n int) string {
	if n == 1 {
		return "1 commit since"
	}
	return fmt.Sprintf("%d commits since", n)
}

func listCommits(e env, title string, list []commit) {
	if len(list) == 0 {
		return
	}
	sayf(e.stdout, "\n%s\n", title)
	for _, c := range list {
		mark := ""
		if parseMessage(c.message).breaking {
			mark = " (breaking)"
		}
		sayf(e.stdout, "  %s %s%s\n", c.short(), c.subject(), mark)
	}
}
