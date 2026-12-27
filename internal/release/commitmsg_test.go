package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Manual-debuger/VibeConform/internal/testkit"
)

// TestCommitMsgFile runs the commit-msg hook's check on one message.
func TestCommitMsgFile(t *testing.T) {
	needGit(t)
	r := testkit.InitWithCommit(t)
	cases := []struct {
		message string
		ok      bool
	}{
		{"feat: add release next", true},
		{"fix(guard): refuse rm -rf through env", true},
		{"perf: cache the parse", true},
		{"refactor(contract)!: rename the report fields", true},
		{"docs: describe the release tasks", true},
		{"test: cover alpha.10", true},
		{"build: pin git-cliff", true},
		{"ci: check commit messages", true},
		{"chore: tidy", true},
		{"revert: undo the bump", true},
		{"feat!: drop vibe sync", true},
		{"feat(cli): drop --old\n\nBREAKING CHANGE: use --new instead.", true},
		{"build(deps): bump golang.org/x/mod from 0.43.0 to 0.44.0", true},
		{"build(deps-dev): bump typescript from 5.8.3 to 5.9.2 in /examples/typescript", true},
		{"Revert \"feat: add release next\"\n\nThis reverts commit abc.", true},
		{"fixup! feat: add release next", true},
		{"feat: x\n# Please enter the commit message for your changes.\n", true},
		{"# a comment line first\nfix: y", true},
		{"feature: add release next", false},
		{"guard: refuse a file-name pattern", false},
		{"fix:", false},
		{"fix: ", false},
		{"fix:no space", false},
		{"fix(a b): a scope with a space", false},
		{"Fix: capitalized type", false},
		{"update the docs", false},
	}
	for _, tc := range cases {
		file := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")
		if err := os.WriteFile(file, []byte(tc.message+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		res := runRelease(t, r.Dir, r.Env, day0, "commit-msg", file)
		want := exitOK
		if !tc.ok {
			want = exitFail
		}
		if res.code != want {
			t.Errorf("%q: exit %d, want %d; stderr:\n%s", tc.message, res.code, want, res.stderr)
		}
		if !tc.ok {
			wantContains(t, "stderr", res.stderr, "Expected: type(scope)!: description",
				"Types: feat, fix, perf, refactor, docs, test, build, ci, chore, revert", "Example: ")
		}
	}
}

// TestCommitMsgFileDuringMerge: git merge runs the hook with its own
// message; a merge commit is exempt.
func TestCommitMsgFileDuringMerge(t *testing.T) {
	needGit(t)
	r := testkit.InitWithCommit(t)
	head := r.Git(t, "rev-parse", "HEAD")
	writeFiles(t, r.Dir, map[string]string{".git/MERGE_HEAD": head + "\n"})
	file := filepath.Join(t.TempDir(), "MERGE_MSG")
	if err := os.WriteFile(file, []byte("Merge branch 'feature'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := runRelease(t, r.Dir, r.Env, day0, "commit-msg", file); res.code != exitOK {
		t.Errorf("a merge's message: exit %d, want 0; stderr:\n%s", res.code, res.stderr)
	}
}

// TestCommitMsgRange is CI's check of a pull request: each bad commit of
// the range is listed, and merge commits, GitHub's revert commits and
// Dependabot's subjects pass.
func TestCommitMsgRange(t *testing.T) {
	needGit(t)
	r := testkit.InitWithCommit(t)
	base := r.Git(t, "rev-parse", "HEAD")
	r.Git(t, "switch", "-q", "-c", "topic")
	good := commitAt(t, r, day0, "feat: a feature", nil)
	bad1 := commitAt(t, r, day0, "guard: a package prefix", nil)
	r.Git(t, "switch", "-q", "main")
	commitAt(t, r, day0, "fix: on main", map[string]string{"main.txt": "x"})
	r.Git(t, "switch", "-q", "topic")
	gitAt(t, r, day0, "merge", "-q", "--no-ff", "-m", "Merge branch 'main' into topic", "main")
	commitAt(t, r, day0, "Revert \"feat: a feature\"\n\nThis reverts commit "+good+".", nil)
	commitAt(t, r, day0, "build(deps): bump actions/checkout from 7.0.0 to 7.0.1", nil)
	bad2 := commitAt(t, r, day0, "fix(a b): a scope with a space", nil)

	res := runRelease(t, r.Dir, r.Env, day0, "commit-msg", "--range", base+"..topic")
	if res.code != exitFail {
		t.Fatalf("exit %d, want %d; stdout:\n%s\nstderr:\n%s", res.code, exitFail, res.stdout, res.stderr)
	}
	wantContains(t, "stderr", res.stderr, "2 of 7 commits", bad1[:12]+" guard: a package prefix",
		bad2[:12]+" fix(a b): a scope with a space", "Expected: type(scope)!: description")
	wantNotContains(t, "stderr", res.stderr, good[:12], "Merge branch", "Revert", "bump actions/checkout")

	ok := runRelease(t, r.Dir, r.Env, day0, "commit-msg", "--range", base+".."+good)
	if ok.code != exitOK {
		t.Errorf("a range of good commits: exit %d, want 0; stderr:\n%s", ok.code, ok.stderr)
	}
	wantContains(t, "stdout", ok.stdout, "1 commit in")
}

func TestCommitMsgUsage(t *testing.T) {
	needGit(t)
	r := testkit.InitWithCommit(t)
	for _, args := range [][]string{{"commit-msg"}, {"commit-msg", "--range", "HEAD"}, {"commit-msg", "--range"}} {
		if res := runRelease(t, r.Dir, r.Env, day0, args...); res.code != exitError {
			t.Errorf("release %v: exit %d, want %d", args, res.code, exitError)
		}
	}
}
