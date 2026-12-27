package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// ver is a vibe version as the dogfood files write it.
const ver = `v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z]+(?:\.[0-9A-Za-z]+)*)?`

// pinPatterns are the places a dogfood file names a vibe release. Each
// has the group v, and the setup action's pin also the group ref, the
// commit it pins. Prose such as "an exact version, such as
// v0.12.0-alpha.1" is no pin.
var pinPatterns = []*regexp.Regexp{
	regexp.MustCompile(`VibeConform/cmd/vibe(?:-guard)?@(?P<v>` + ver + `)`),
	regexp.MustCompile(`VibeConform/releases/tag/(?P<v>` + ver + `)`),
	regexp.MustCompile(`VibeConform@(?P<ref>[^\s#]+)\s+#\s*(?P<v>` + ver + `)`),
	regexp.MustCompile(`refs/tags/(?P<v>` + ver + `)`),
	regexp.MustCompile(`^\s*(?:-\s+)?version:\s*"?(?P<v>` + ver + `)"?\s*$`),
	regexp.MustCompile(`VIBE_RELEASE:\s*"?(?P<v>` + ver + `)"?`),
	regexp.MustCompile(`^v=(?P<v>` + ver + `)\s*$`),
}

var shaRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

// pin is one place a file names a release.
type pin struct {
	line    int
	version string
	ref     string
}

// dogfoodFiles are gate 1's files (spec 0081): the examples' audit
// workflows and Claude Code settings (the guard's install hint), the
// Examples workflow and the usage guide, with forward slashes.
func (e env) dogfoodFiles() ([]string, error) {
	files := []string{".github/workflows/examples.yml", "docs/usage.md"}
	for _, pattern := range []string{"examples/*/.github/workflows/audit.yml", "examples/*/.claude/settings.json"} {
		matches, err := filepath.Glob(filepath.Join(e.dir, filepath.FromSlash(pattern)))
		if err != nil {
			return nil, err
		}
		if len(matches) == 0 {
			return nil, fmt.Errorf("no file matches %s", pattern)
		}
		for _, m := range matches {
			rel, err := filepath.Rel(e.dir, m)
			if err != nil {
				return nil, err
			}
			files = append(files, filepath.ToSlash(rel))
		}
	}
	slices.Sort(files)
	return files, nil
}

// checkPins lists each pin of a dogfood file that is not the candidate,
// each setup action pin in an audit workflow whose commit is not the
// candidate's, and each dogfood file that names no release.
func (e env) checkPins(c candidate) ([]string, error) {
	files, err := e.dogfoodFiles()
	if err != nil {
		return nil, err
	}
	var problems []string
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(e.dir, filepath.FromSlash(f))) // #nosec G304 G703 -- a dogfood file of this repository
		if err != nil {
			return nil, err
		}
		problems = append(problems, filePinProblems(f, findPins(string(data)), c)...)
	}
	return problems, nil
}

func filePinProblems(file string, pins []pin, c candidate) []string {
	if len(pins) == 0 {
		return []string{file + ": names no vibe release"}
	}
	audit := strings.HasSuffix(file, "/workflows/audit.yml")
	var problems []string
	pinned := false
	for _, p := range pins {
		if p.version != c.tag {
			problems = append(problems, fmt.Sprintf("%s:%d: names %s, want %s", file, p.line, p.version, c.tag))
		}
		if !audit || p.ref == "" {
			continue
		}
		pinned = true
		if !shaRE.MatchString(p.ref) || p.ref != c.sha {
			problems = append(problems, fmt.Sprintf("%s:%d: the setup action pins %s, want %s, the commit of %s", file, p.line, p.ref, c.sha, c.tag))
		}
	}
	if audit && !pinned {
		problems = append(problems, file+": no setup action pinned by commit (Manual-debuger/VibeConform@<SHA> # <version>)")
	}
	return problems
}

func findPins(text string) []pin {
	var pins []pin
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		for _, re := range pinPatterns {
			for _, m := range re.FindAllStringSubmatch(line, -1) {
				p := pin{line: i + 1}
				for j, name := range re.SubexpNames() {
					switch name {
					case "v":
						p.version = m[j]
					case "ref":
						p.ref = m[j]
					}
				}
				pins = append(pins, p)
			}
		}
	}
	return pins
}
