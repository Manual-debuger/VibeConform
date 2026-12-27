package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Manual-debuger/VibeConform/internal/testkit"
)

// fakeGHDir holds gh: a copy of this test binary, which TestMain turns
// into a fake gh when RELEASE_FAKE_GH is set.
var fakeGHDir string

func TestMain(m *testing.M) {
	if mode := os.Getenv("RELEASE_FAKE_GH"); mode != "" {
		os.Exit(fakeGH(mode, os.Args[1:]))
	}
	dir, err := installFakeGH()
	if err != nil {
		fmt.Fprintln(os.Stderr, "installing the fake gh:", err)
		os.Exit(2)
	}
	fakeGHDir = dir
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func installFakeGH() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "release-fake-gh-")
	if err != nil {
		return "", err
	}
	name := "gh"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return dir, os.WriteFile(filepath.Join(dir, name), data, 0o700) // #nosec G306 -- the fake must be executable
}

// fakeGH answers gh run list --commit <sha> --json … as GitHub would:
// the runs of RELEASE_FAKE_GH_SHA, newest first, and no run of any
// other commit. Mode pass has both gate workflows green, with an older
// failed run of Examples behind the newest; fail has Examples red;
// cancelled has Contract's run cancelled by a newer push; offline is gh
// unable to reach GitHub.
func fakeGH(mode string, args []string) int {
	if len(args) < 4 || args[0] != "run" || args[1] != "list" || args[2] != "--commit" {
		fmt.Fprintln(os.Stderr, "fake gh: unexpected arguments", args)
		return 3
	}
	if mode == "offline" {
		fmt.Fprintln(os.Stderr, "error connecting to api.github.com\ncheck your internet connection")
		return 1
	}
	if args[3] != os.Getenv("RELEASE_FAKE_GH_SHA") {
		fmt.Print("[]")
		return 0
	}
	runs := map[string]string{
		"pass": `[{"workflowName":"Examples","status":"completed","conclusion":"success"},` +
			`{"workflowName":"CI","status":"completed","conclusion":"success"},` +
			`{"workflowName":"Contract","status":"completed","conclusion":"success"},` +
			`{"workflowName":"Examples","status":"completed","conclusion":"failure"}]`,
		"fail": `[{"workflowName":"Examples","status":"completed","conclusion":"failure"},` +
			`{"workflowName":"Contract","status":"completed","conclusion":"success"}]`,
		"cancelled": `[{"workflowName":"Examples","status":"completed","conclusion":"success"},` +
			`{"workflowName":"Contract","status":"completed","conclusion":"cancelled"}]`,
	}[mode]
	fmt.Print(runs)
	return 0
}

type result struct {
	code           int
	stdout, stderr string
}

// runRelease runs the command in the repository as a maintainer would,
// at the time now, with environ for git and gh.
func runRelease(t *testing.T, dir string, environ []string, now time.Time, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, env{
		dir:     dir,
		environ: environ,
		stdout:  &stdout,
		stderr:  &stderr,
		now:     func() time.Time { return now },
	})
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// withGH is environ with PATH holding only dir, so that gh is the fake
// in it or, for an empty dir, missing; git is found on the process's
// PATH. mode and sha configure the fake.
func withGH(environ []string, dir, mode, sha string) []string {
	var out []string
	for _, kv := range environ {
		k, _, _ := strings.Cut(kv, "=")
		if !strings.EqualFold(k, "PATH") {
			out = append(out, kv)
		}
	}
	return append(out, "PATH="+dir, "RELEASE_FAKE_GH="+mode, "RELEASE_FAKE_GH_SHA="+sha)
}

func needGit(t *testing.T) {
	t.Helper()
	if _, ok := (env{environ: os.Environ()}).lookPath("git"); !ok {
		t.Skip("git is not on PATH")
	}
}

// day0 is when the fixtures' candidates are tagged.
var day0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func gitAt(t *testing.T, r testkit.Repo, when time.Time, args ...string) string {
	t.Helper()
	stamp := when.Format(time.RFC3339)
	out, err := testkit.RunGit(append(r.Env, "GIT_AUTHOR_DATE="+stamp, "GIT_COMMITTER_DATE="+stamp), r.Dir, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// commitAt writes files and commits them, or nothing, with message at
// when, and returns the commit.
func commitAt(t *testing.T, r testkit.Repo, when time.Time, message string, files map[string]string) string {
	t.Helper()
	writeFiles(t, r.Dir, files)
	r.Git(t, "add", "-A")
	gitAt(t, r, when, "commit", "-q", "--allow-empty", "-m", message)
	return r.Git(t, "rev-parse", "HEAD")
}

// tagAt makes an annotated tag on HEAD dated when.
func tagAt(t *testing.T, r testkit.Repo, when time.Time, tag string) {
	t.Helper()
	gitAt(t, r, when, "tag", "-a", "-m", tag, tag)
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func wantContains(t *testing.T, what, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("%s lacks %q:\n%s", what, w, got)
		}
	}
}

func wantNotContains(t *testing.T, what, got string, unwanted ...string) {
	t.Helper()
	for _, w := range unwanted {
		if strings.Contains(got, w) {
			t.Errorf("%s has %q:\n%s", what, w, got)
		}
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"tag"}} {
		res := runRelease(t, t.TempDir(), os.Environ(), day0, args...)
		if res.code != exitError {
			t.Errorf("release %v exits %d, want %d", args, res.code, exitError)
		}
		wantContains(t, "stderr", res.stderr, "release check <candidate>")
	}
	res := runRelease(t, t.TempDir(), os.Environ(), day0, "--help")
	if res.code != exitOK {
		t.Errorf("release --help exits %d, want 0", res.code)
	}
}
