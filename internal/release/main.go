// Command release is this repository's own release tooling (spec 0081):
// the commit convention check, the release gate check of ADR 0007 and
// the next tag by its scheme. The release:* tasks in Taskfile.local.yml
// run it with go run; it is a maintainer's tool, so GoReleaser does not
// build it and it never ships.
//
// It reads the Git history through git and the working tree through the
// file system, and runs gh to read CI results. It never writes, tags or
// pushes: the person who pushes a tag decides the release. It imports no
// package of this module; a depguard rule in .golangci.yml enforces that.
package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// Exit codes: a check failed, or the command could not run (a usage
// error, or git failed).
const (
	exitOK    = 0
	exitFail  = 1
	exitError = 2
)

const usageText = `Usage:
  release commit-msg <file>              check a commit message file (the commit-msg hook)
  release commit-msg --range <base>..<head>  check every commit of a range (CI)
  release check <candidate>              check ADR 0007's release gate for a candidate tag
  release next                           suggest the next tag by ADR 0007's scheme
`

// env is what the command reads besides its arguments: the repository
// it runs in, the environment git and gh run with (gh is looked up on
// its PATH), and the clock gate 3 counts from.
type env struct {
	dir     string
	environ []string
	stdout  io.Writer
	stderr  io.Writer
	now     func() time.Time
}

func main() {
	dir, err := os.Getwd()
	if err != nil {
		sayln(os.Stderr, "release:", err)
		os.Exit(exitError)
	}
	os.Exit(run(os.Args[1:], env{
		dir:     dir,
		environ: os.Environ(),
		stdout:  os.Stdout,
		stderr:  os.Stderr,
		now:     time.Now,
	}))
}

func run(args []string, e env) int {
	if len(args) == 0 {
		say(e.stderr, usageText)
		return exitError
	}
	switch args[0] {
	case "commit-msg":
		return commitMsg(args[1:], e)
	case "check":
		return check(args[1:], e)
	case "next":
		return next(args[1:], e)
	case "help", "-h", "--help":
		say(e.stdout, usageText)
		return exitOK
	}
	sayf(e.stderr, "release: unknown command %q\n%s", args[0], usageText)
	return exitError
}

// say, sayln and sayf write to the terminal; a failed write there has
// no one to report to.
func say(w io.Writer, args ...any) { _, _ = fmt.Fprint(w, args...) }

func sayln(w io.Writer, args ...any) { _, _ = fmt.Fprintln(w, args...) }

func sayf(w io.Writer, format string, args ...any) { _, _ = fmt.Fprintf(w, format, args...) }
