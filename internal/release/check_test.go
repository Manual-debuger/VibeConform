package main

import (
	"strings"
	"testing"
	"time"

	"github.com/Manual-debuger/VibeConform/internal/testkit"
)

// dogfood is the content of gate 1's files when they pin version, with
// the setup action pinned to sha. Each file also has prose that names
// another version, which is no pin.
func dogfood(version, sha string) map[string]string {
	return map[string]string{
		"examples/demo/.github/workflows/audit.yml": "jobs:\n  audit:\n    steps:\n" +
			"      # version must be an exact release such as v0.12.0-alpha.1, never latest.\n" +
			"      #   git ls-remote https://github.com/Manual-debuger/VibeConform refs/tags/" + version + "\n" +
			"      - name: Install vibe and vibe-guard\n" +
			"        uses: Manual-debuger/VibeConform@" + sha + " # " + version + "\n" +
			"        with:\n" +
			"          version: \"" + version + "\"\n",
		"examples/demo/.claude/settings.json": `{"command": "command -v vibe-guard || { echo \"install it: ` +
			`go install github.com/Manual-debuger/VibeConform/cmd/vibe-guard@` + version +
			`, or download it from https://github.com/Manual-debuger/VibeConform/releases/tag/` + version + `\"; }"}` + "\n",
		".github/workflows/examples.yml": "env:\n  VIBE_RELEASE: \"" + version + "\"\n",
		"docs/usage.md": "# Usage\n\n```bash\nv=" + version + "\n```\n\n" +
			"go install github.com/Manual-debuger/VibeConform/cmd/vibe@" + version + "\n\n" +
			"  uses: Manual-debuger/VibeConform@<commit SHA> # " + version + "\n" +
			"  with:\n    version: " + version + "\n\n" +
			"- `version` (required): an exact version, such as `v0.12.0-alpha.1`.\n" +
			"vibe v0.15.0-alpha.1 and later read `require`.\n",
	}
}

// candidateRepo is a repository with the preview v0.2.0-alpha.1 tagged
// at day0, and a commit after it whose dogfood files pin it. It returns
// the candidate's commit.
func candidateRepo(t *testing.T, tag string) (testkit.Repo, string) {
	t.Helper()
	r := testkit.InitRepo(t)
	commitAt(t, r, day0.Add(-48*time.Hour), "feat: before", map[string]string{"go.mod": "module x\n"})
	sha := commitAt(t, r, day0, "feat: the candidate", nil)
	tagAt(t, r, day0, tag)
	commitAt(t, r, day0.Add(time.Hour), "ci: dogfood "+tag, dogfood(tag, sha))
	return r, sha
}

func gateLine(out, gate string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, gate+":") {
			return l
		}
	}
	return ""
}

// TestCheckPasses: pins on the candidate, CI green, 7 days old, and only
// commits the soak allows since: every gate the command checks passes,
// and gates 2 and 4 are items to confirm.
func TestCheckPasses(t *testing.T) {
	needGit(t)
	r, sha := candidateRepo(t, "v0.2.0-alpha.1")
	at := day0.Add(2 * time.Hour)
	commitAt(t, r, at, "fix(guard): a fix", map[string]string{"a.go": "package a\n"})
	commitAt(t, r, at, "docs: a doc", map[string]string{"README.md": "x\n"})
	commitAt(t, r, at, "test: a test", map[string]string{"a_test.go": "package a\n"})
	commitAt(t, r, at, "ci: a workflow", map[string]string{".github/workflows/ci.yml": "on: push\n"})
	commitAt(t, r, at, "build(deps): bump actions/checkout from 7.0.0 to 7.0.1",
		map[string]string{".github/workflows/ci.yml": "on: [push]\n"})

	res := runRelease(t, r.Dir, withGH(r.Env, fakeGHDir, "pass", sha), day0.Add(soak), "check", "v0.2.0-alpha.1")
	if res.code != exitOK {
		t.Fatalf("exit %d, want 0; stdout:\n%s\nstderr:\n%s", res.code, res.stdout, res.stderr)
	}
	wantContains(t, "stdout", res.stdout,
		"the candidate for v0.2.0 (ADR 0007)",
		"Gate 1, dogfood: PASS", "pins: PASS", "CI: PASS, Contract and Examples passed on "+sha[:12],
		"Gate 2, an adopter: CONFIRM",
		"Gate 3, soak: PASS", "published 7 days ago (2026-12-01), at least 7",
		"6 commits on main (at ", "since v0.2.0-alpha.1: only fixes, documentation, tests and CI",
		"Gate 4, release notes: CONFIRM", "task release:notes")
}

// TestCheckSoak: a candidate younger than 7 days fails gate 3, and so
// does each commit the soak does not allow, which the check lists.
func TestCheckSoak(t *testing.T) {
	needGit(t)
	r, sha := candidateRepo(t, "v0.2.0-alpha.1")
	environ := withGH(r.Env, fakeGHDir, "pass", sha)

	young := runRelease(t, r.Dir, environ, day0.Add(soak-time.Minute), "check", "v0.2.0-alpha.1")
	if young.code != exitFail {
		t.Errorf("6 days old: exit %d, want %d", young.code, exitFail)
	}
	wantContains(t, "stdout", young.stdout, "Gate 3, soak: FAIL", "published 6 days ago (2026-12-01), want at least 7",
		"Not ready: Gate 3, soak failed.")

	at := day0.Add(2 * time.Hour)
	ciBump := commitAt(t, r, at, "build(deps): bump actions/setup-go from 7.0.0 to 7.1.0",
		map[string]string{".github/workflows/ci.yml": "on: push\n"})
	modBump := commitAt(t, r, at, "build(deps): bump golang.org/x/mod from 0.43.0 to 0.44.0",
		map[string]string{"go.mod": "module x\n\nrequire golang.org/x/mod v0.44.0\n"})
	feat := commitAt(t, r, at, "feat: a feature", nil)
	old := commitAt(t, r, at, "guard: a subject from before the convention", nil)

	res := runRelease(t, r.Dir, environ, day0.Add(30*24*time.Hour), "check", "v0.2.0-alpha.1")
	if res.code != exitFail {
		t.Fatalf("exit %d, want %d; stdout:\n%s", res.code, exitFail, res.stdout)
	}
	wantContains(t, "stdout", res.stdout, "Gate 1, dogfood: PASS", "Gate 3, soak: FAIL",
		"published 30 days ago", "3 of 5 commits on main (at "+old[:12]+", 2026-12-01) since v0.2.0-alpha.1 need a new candidate:",
		modBump[:12]+" build(deps): bump golang.org/x/mod", feat[:12]+" feat: a feature", old[:12]+" guard:")
	wantNotContains(t, "stdout", res.stdout, ciBump[:12])
}

// TestCheckPins: gate 1 fails on a stale pin, and on a setup action pin
// whose comment is right and whose commit is not the candidate's.
func TestCheckPins(t *testing.T) {
	needGit(t)
	cases := []struct {
		name string
		edit func(files map[string]string, sha string)
		want []string
	}{
		{
			name: "a stale guard install hint",
			edit: func(files map[string]string, _ string) {
				p := "examples/demo/.claude/settings.json"
				files[p] = strings.Replace(files[p], "cmd/vibe-guard@v0.2.0-alpha.1", "cmd/vibe-guard@v0.1.0-alpha.3", 1)
			},
			want: []string{"examples/demo/.claude/settings.json:1: names v0.1.0-alpha.3, want v0.2.0-alpha.1"},
		},
		{
			name: "the right comment on the wrong commit",
			edit: func(files map[string]string, sha string) {
				p := "examples/demo/.github/workflows/audit.yml"
				files[p] = strings.Replace(files[p], sha, strings.Repeat("0", 40), 1)
			},
			want: []string{"examples/demo/.github/workflows/audit.yml:7: the setup action pins " + strings.Repeat("0", 40)},
		},
		{
			name: "a stale Examples workflow",
			edit: func(files map[string]string, _ string) {
				files[".github/workflows/examples.yml"] = "env:\n  VIBE_RELEASE: \"v0.1.0\"\n"
			},
			want: []string{".github/workflows/examples.yml:2: names v0.1.0, want v0.2.0-alpha.1"},
		},
		{
			name: "a usage guide that names no release",
			edit: func(files map[string]string, _ string) {
				files["docs/usage.md"] = "# Usage\n\nAn exact version, such as v0.12.0-alpha.1.\n"
			},
			want: []string{"docs/usage.md: names no vibe release"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, sha := candidateRepo(t, "v0.2.0-alpha.1")
			files := dogfood("v0.2.0-alpha.1", sha)
			tc.edit(files, sha)
			writeFiles(t, r.Dir, files)
			res := runRelease(t, r.Dir, withGH(r.Env, fakeGHDir, "pass", sha), day0.Add(soak), "check", "v0.2.0-alpha.1")
			if res.code != exitFail {
				t.Fatalf("exit %d, want %d; stdout:\n%s", res.code, exitFail, res.stdout)
			}
			if l := gateLine(res.stdout, "Gate 1, dogfood"); l != "Gate 1, dogfood: FAIL" {
				t.Errorf("gate 1 is %q, want FAIL", l)
			}
			wantContains(t, "stdout", res.stdout, append(tc.want, "pins: FAIL", "Not ready: Gate 1, dogfood failed.")...)
		})
	}
}

// TestCheckCI: gh decides gate 1's CI part; without gh, or when gh
// cannot reach GitHub, it is unverified and the check still exits 0.
func TestCheckCI(t *testing.T) {
	needGit(t)
	cases := []struct {
		name, mode string
		noGH       bool
		code       int
		gate1      string
		want       string
	}{
		{name: "red", mode: "fail", code: exitFail, gate1: "FAIL", want: "CI: FAIL, failed: Examples (failure) on "},
		{name: "cancelled", mode: "cancelled", code: exitOK, gate1: "UNVERIFIED",
			want: "CI: UNVERIFIED, no result yet: Contract (completed cancelled) on "},
		{name: "offline", mode: "offline", code: exitOK, gate1: "UNVERIFIED",
			want: "CI: UNVERIFIED, gh could not read the runs of"},
		{name: "missing", noGH: true, code: exitOK, gate1: "UNVERIFIED", want: "CI: UNVERIFIED, gh is not on PATH"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, sha := candidateRepo(t, "v0.2.0-alpha.1")
			dir := fakeGHDir
			if tc.noGH {
				dir = t.TempDir()
			}
			res := runRelease(t, r.Dir, withGH(r.Env, dir, tc.mode, sha), day0.Add(soak), "check", "v0.2.0-alpha.1")
			if res.code != tc.code {
				t.Errorf("exit %d, want %d; stdout:\n%s\nstderr:\n%s", res.code, tc.code, res.stdout, res.stderr)
			}
			if l := gateLine(res.stdout, "Gate 1, dogfood"); l != "Gate 1, dogfood: "+tc.gate1 {
				t.Errorf("gate 1 is %q, want %s", l, tc.gate1)
			}
			wantContains(t, "stdout", res.stdout, tc.want, "pins: PASS")
		})
	}
}

// TestCheckCIAsksAboutTheCandidate: runs of another commit do not count.
func TestCheckCIAsksAboutTheCandidate(t *testing.T) {
	needGit(t)
	r, _ := candidateRepo(t, "v0.2.0-alpha.1")
	head := r.Git(t, "rev-parse", "HEAD")
	res := runRelease(t, r.Dir, withGH(r.Env, fakeGHDir, "pass", head), day0.Add(soak), "check", "v0.2.0-alpha.1")
	if res.code != exitFail {
		t.Errorf("exit %d, want %d", res.code, exitFail)
	}
	wantContains(t, "stdout", res.stdout, "CI: FAIL, no run: Contract, Examples on ")
}

// TestCheckPatch: a PATCH candidate has no preview, so the check reports
// gates 1 and 4 only, and no soak holds it back.
func TestCheckPatch(t *testing.T) {
	needGit(t)
	r, sha := candidateRepo(t, "v0.2.1")
	commitAt(t, r, day0.Add(2*time.Hour), "feat: after the tag", nil)

	res := runRelease(t, r.Dir, withGH(r.Env, fakeGHDir, "pass", sha), day0.Add(time.Hour), "check", "v0.2.1")
	if res.code != exitOK {
		t.Fatalf("exit %d, want 0; stdout:\n%s\nstderr:\n%s", res.code, res.stdout, res.stderr)
	}
	wantContains(t, "stdout", res.stdout, "a PATCH release: gates 1 and 4 only", "Gate 1, dogfood: PASS",
		"Gate 4, release notes: CONFIRM")
	wantNotContains(t, "stdout", res.stdout, "Gate 2", "Gate 3")

	writeFiles(t, r.Dir, map[string]string{".github/workflows/examples.yml": "env:\n  VIBE_RELEASE: \"v0.2.0\"\n"})
	stale := runRelease(t, r.Dir, withGH(r.Env, fakeGHDir, "pass", sha), day0.Add(time.Hour), "check", "v0.2.1")
	if stale.code != exitFail {
		t.Errorf("a stale pin: exit %d, want %d", stale.code, exitFail)
	}
}

func TestCheckUsage(t *testing.T) {
	needGit(t)
	r, _ := candidateRepo(t, "v0.2.0-alpha.1")
	for _, args := range [][]string{
		{"check"},
		{"check", "v0.2.0-alpha.1", "v0.2.0-alpha.2"},
		{"check", "v0.2.0-alpha.2"}, // no such tag
		{"check", "v0.2.0"},         // a MINOR release, not a candidate
		{"check", "v0.2.0-beta.1"},  // not of ADR 0007's scheme
		{"check", "latest"},
	} {
		if res := runRelease(t, r.Dir, r.Env, day0, args...); res.code != exitError {
			t.Errorf("release %v: exit %d, want %d; stdout:\n%s", args, res.code, exitError, res.stdout)
		}
	}
}
