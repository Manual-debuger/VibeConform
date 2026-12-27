package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// git runs git with args in the repository and returns its standard
// output without the final newline. The error holds git's standard
// error.
func (e env) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...) // #nosec G204 G702 -- fixed program; the arguments are refs and options this command builds
	cmd.Dir, cmd.Env = e.dir, e.environ
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimRight(string(out), "\n"), nil
}

// commit is one commit of the history.
type commit struct {
	sha     string
	parents int
	message string
}

func (c commit) short() string { return shortSHA(c.sha) }

// shortSHA is the 12-character form of a commit the output names.
func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// pluralCommits is "1 commit" or "n commits".
func pluralCommits(n int) string {
	if n == 1 {
		return "1 commit"
	}
	return fmt.Sprintf("%d commits", n)
}

func (c commit) subject() string {
	s, _, _ := strings.Cut(c.message, "\n")
	return strings.TrimSpace(s)
}

// commits lists the commits of revs, oldest first, merge commits
// included.
func (e env) commits(revs ...string) ([]commit, error) {
	args := append([]string{"log", "--reverse", "--format=%H%x1f%P%x1f%B%x1e"}, revs...)
	out, err := e.git(append(args, "--")...)
	if err != nil {
		return nil, err
	}
	var list []commit
	for _, rec := range strings.Split(out, "\x1e") {
		rec = strings.TrimLeft(rec, "\n")
		if rec == "" {
			continue
		}
		fields := strings.SplitN(rec, "\x1f", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("git log: cannot read the record %q", rec)
		}
		list = append(list, commit{
			sha:     fields[0],
			parents: len(strings.Fields(fields[1])),
			message: strings.TrimSpace(fields[2]),
		})
	}
	return list, nil
}

// changedFiles lists the files a commit changes against its first
// parent, with forward slashes.
func (e env) changedFiles(sha string) ([]string, error) {
	out, err := e.git("diff-tree", "--no-commit-id", "--name-only", "-r", sha)
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// getenv reads a variable of the command's environment. Windows names
// are case-insensitive, so PATH there may be spelled Path.
func (e env) getenv(name string) string {
	for i := len(e.environ) - 1; i >= 0; i-- {
		k, v, ok := strings.Cut(e.environ[i], "=")
		if ok && (k == name || runtime.GOOS == "windows" && strings.EqualFold(k, name)) {
			return v
		}
	}
	return ""
}

// lookPath finds a program on the PATH of the command's environment,
// not the process's, so that a test can put a fake gh there or leave it
// out.
func (e env) lookPath(name string) (string, bool) {
	exts := []string{""}
	if runtime.GOOS == "windows" {
		exts = strings.Split(strings.ToLower(e.getenv("PATHEXT")), ";")
		if e.getenv("PATHEXT") == "" {
			exts = []string{".com", ".exe", ".bat", ".cmd"}
		}
	}
	for _, dir := range filepath.SplitList(e.getenv("PATH")) {
		if dir == "" {
			continue
		}
		for _, ext := range exts {
			p := filepath.Join(dir, name+ext)
			fi, err := os.Stat(p)
			if err != nil || fi.IsDir() {
				continue
			}
			if runtime.GOOS == "windows" || fi.Mode()&0o111 != 0 {
				return p, true
			}
		}
	}
	return "", false
}
