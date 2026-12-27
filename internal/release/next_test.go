package main

import (
	"testing"

	"github.com/Manual-debuger/VibeConform/internal/testkit"
)

// historyWith is a repository whose history is the given subjects, each
// followed by its tags when it has any.
func historyWith(t *testing.T, steps ...[]string) testkit.Repo {
	t.Helper()
	r := testkit.InitRepo(t)
	for _, s := range steps {
		commitAt(t, r, day0, s[0], nil)
		for _, tag := range s[1:] {
			r.Git(t, "tag", tag)
		}
	}
	return r
}

func TestNext(t *testing.T) {
	needGit(t)
	cases := []struct {
		name    string
		steps   [][]string
		want    []string
		notWant []string
	}{
		{
			name:  "after a preview",
			steps: [][]string{{"feat: one", "v0.3.0-alpha.1"}, {"feat: two"}, {"fix: three"}},
			want: []string{"Latest tag: v0.3.0-alpha.1, a preview, 2 commits since.",
				"Next preview: v0.3.0-alpha.2", "Release: v0.3.0 on ", "the commit of v0.3.0-alpha.1",
				"feat: two", "fix: three"},
		},
		{
			name:  "after a preview, with no commit since",
			steps: [][]string{{"feat: one", "v0.3.0-alpha.1"}},
			want:  []string{"Next preview: none; no commit since the latest tag.", "Release: v0.3.0 on "},
		},
		{
			name:    "after a release, with a feature",
			steps:   [][]string{{"feat: one", "v0.3.0-alpha.1", "v0.3.0"}, {"fix: two"}, {"feat(cli): three"}},
			want:    []string{"Latest tag: v0.3.0, a release", "Next: v0.4.0-alpha.1, a preview", "Decided by:", "feat(cli): three"},
			notWant: []string{"fix: two", "v0.3.1"},
		},
		{
			name:    "after a release, with a breaking change while major is 0",
			steps:   [][]string{{"feat: one", "v0.3.0"}, {"fix!: drop the old flag"}},
			want:    []string{"Next: v0.4.0-alpha.1, a preview", "fix!: drop the old flag (breaking)"},
			notWant: []string{"v1.0.0"},
		},
		{
			name:  "after a release, with a BREAKING CHANGE footer",
			steps: [][]string{{"feat: one", "v0.3.0"}, {"refactor: rename\n\nBREAKING CHANGE: use the new name."}},
			want:  []string{"Next: v0.4.0-alpha.1, a preview", "refactor: rename (breaking)"},
		},
		{
			name:  "after a release, with only fixes and other kinds",
			steps: [][]string{{"feat: one", "v0.3.0"}, {"fix: two"}, {"docs: three"}, {"build(deps): bump x"}},
			want: []string{"Next: v0.3.1, a PATCH release with no preview", "Decided by:",
				"fix: two", "docs: three", "build(deps): bump x"},
		},
		{
			name:  "after a PATCH release",
			steps: [][]string{{"feat: one", "v0.3.0"}, {"fix: two", "v0.3.1"}, {"fix: three"}},
			want:  []string{"Latest tag: v0.3.1, a release, 1 commit since.", "Next: v0.3.2, a PATCH release"},
		},
		{
			name:  "after a release, with no commit since",
			steps: [][]string{{"feat: one", "v0.3.0-alpha.2", "v0.3.0"}},
			want:  []string{"Latest tag: v0.3.0, a release, 0 commits since.", "Next: no new tag; no commit since the latest tag."},
		},
		{
			// As text, alpha.9 sorts after alpha.10; by semver it comes first.
			name: "previews whose numbers order differently as text",
			steps: [][]string{{"feat: one", "v0.3.0-alpha.9"}, {"feat: two", "v0.3.0-alpha.10"},
				{"fix: three"}},
			want:    []string{"Latest tag: v0.3.0-alpha.10", "Next preview: v0.3.0-alpha.11"},
			notWant: []string{"alpha.9,"},
		},
		{
			name:  "with no tag",
			steps: [][]string{{"feat: one"}},
			want:  []string{"The first preview is v0.1.0-alpha.1"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := historyWith(t, tc.steps...)
			res := runRelease(t, r.Dir, r.Env, day0, "next")
			if res.code != exitOK {
				t.Fatalf("exit %d, want 0; stderr:\n%s", res.code, res.stderr)
			}
			wantContains(t, "stdout", res.stdout, tc.want...)
			wantNotContains(t, "stdout", res.stdout, tc.notWant...)
		})
	}
}

// TestNextNamesTheCandidatesCommit: the release goes on the commit of
// the latest preview, not on HEAD.
func TestNextNamesTheCandidatesCommit(t *testing.T) {
	needGit(t)
	r := historyWith(t, []string{"feat: one", "v0.3.0-alpha.1"})
	sha := r.Git(t, "rev-parse", "HEAD")
	commitAt(t, r, day0, "docs: two", nil)
	res := runRelease(t, r.Dir, r.Env, day0, "next")
	wantContains(t, "stdout", res.stdout, "Release: v0.3.0 on "+sha[:12])
}

func TestNextUsage(t *testing.T) {
	needGit(t)
	r := testkit.InitWithCommit(t)
	if res := runRelease(t, r.Dir, r.Env, day0, "next", "v1"); res.code != exitUsage {
		t.Errorf("release next v1: exit %d, want %d", res.code, exitUsage)
	}
}
