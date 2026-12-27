# Spec 0079: One unlock marker module

Status: proposed (2026-12-27). Issue #TBD. From the architecture review
of 2026-12-27 (candidate 6). A refactor: no contract change and no
change to what `vibe unlock`, `vibe-guard` or the audit do.

## Problem Statement

An unlock is a person's time-limited permission for an agent to change
the agent guardrail settings. It lives in one file: the unlock marker,
`vibe-unlock` in the common Git directory, holding one RFC 3339 expiry.
Five places in three packages handle that file, and each does its own
part of it:

- `vibe unlock` joins the common Git directory with the marker's name,
  formats the expiry and writes the file.
- `vibe-guard` joins the same directory and name, reads the file,
  parses the expiry and compares it with the time. It does this to
  decide whether the guardrail settings are open.
- `vibe-guard relock` joins them again and removes the file. It ignores
  a marker that is already gone.
- The guard's path rule decides whether an edited path is the marker:
  the name `vibe-unlock`, without case, inside a `.git` directory or in
  the repository's Git or common Git directory.
- The audit's A-08 probe joins the probe copy's Git directory with the
  name. It writes a valid or an expired marker, removes it, and after
  the Stop hooks checks whether it still exists.

guardrule holds only the name and a format and parse pair. The format
and parse functions pass through to the time package. Everything a
caller must know is spread around them: where the file goes, its
permissions, that a missing marker means "locked", that names compare
without case.

So the interface is about as large as the implementation. Spec 0069
fixed a bug of exactly this kind. `vibe unlock` found the common Git
directory one way and `vibe-guard` another, so the marker was written
where the guard never read it. Spec 0069 made both use guardrule's
repository discovery. The join, the I/O and the expiry check are still
written out at each caller.

## Solution

guardrule gains an unlock marker module. Given a common Git directory,
it writes a marker that is valid until a time, says whether the marker
is valid at a time, says whether a marker exists, and removes the
marker. Given a path and the repository's Git directories, it says
whether that path is the marker. It also says whether a piece of
command text names the marker.

The name, the file format, the permissions, the "missing means locked"
rule and the case rules are hidden behind that interface. `vibe unlock`,
`vibe-guard`, `vibe-guard relock` and the audit's A-08 probe call it.
None of them joins a path or reads or writes the marker itself.

## User Stories

1. As a person, I want `vibe unlock` to write the marker exactly where
   and how it does today, so that my unlocks keep working.
2. As a person, I want `vibe unlock`'s output, flags, bounds and
   errors unchanged, so that the command reads as before.
3. As a person, I want `vibe-guard relock` to remove the marker, and
   succeed when there is none, as today, so that locking early is
   safe to repeat.
4. As an agent, I want edits of `.claude/settings.json` and
   `.claude/hooks/` allowed only while a valid marker exists, as today,
   so that the unlock still means what it says.
5. As an agent, I want a missing, unreadable, malformed or expired
   marker to keep the guardrails locked, as today, so that the guard
   fails closed.
6. As an agent, I want an edit of the marker refused wherever the guard
   finds it today (any `.git` directory, the Git directory, the common
   Git directory, any case of the name), so that I can never unlock by
   myself.
7. As an agent, I want any command word or redirection that names the
   marker refused as today, so that `touch .git/vibe-unlock` and
   `> .git/VIBE-UNLOCK` stay refused.
8. As an adopter, I want A-08's probe to plant valid and expired
   markers and check that the Stop hooks remove them, exactly as today,
   so that my verdict does not change.
9. As a maintainer, I want the marker's location, format and case rules
   in one module, so that a change to the marker is made once.
10. As a maintainer, I want no caller to join the common Git directory
    with the marker's name, so that the spec 0069 kind of disagreement
    cannot come back through one caller.
11. As a maintainer, I want the marker module tested on a temporary
    repository, so that writing, reading, expiry and removal are
    checked where they live rather than at each caller.
12. As a maintainer, I want the self-unlock rule to stay a guard rule,
    so that refusing commands stays the guard's job and the module only
    knows the marker.
13. As a maintainer, I want the format and parse pass-throughs gone
    from guardrule's interface, so that the module is learned by what
    it does with the marker.

## Implementation Decisions

- **Where it lives.** In guardrule, the leaf package that `vibe`'s CLI,
  `vibe-guard` and the audit may all import (`.golangci.yml`'s
  dependency rules). No new package boundary.
- **What it works on.** A common Git directory, given as a path. It
  does not take guardrule's repository type. The audit's probe copy is
  not found by discovery: its Git directory is also its common Git
  directory, and the audit already knows it. Callers find the directory
  as today: `vibe unlock` and `vibe-guard` through guardrule's
  repository discovery (spec 0069), the audit from the probe copy.
- **The interface.**
  - Write a marker valid until a time. One line, the expiry in RFC 3339
    UTC to the second, file mode 0600, as today.
  - Whether the marker is valid at a time. It is valid only when it
    holds one RFC 3339 time later than the given time. A missing,
    unreadable or malformed marker is not valid, and neither is an empty
    directory path.
  - Whether a marker exists. A-08 asks this after the Stop hooks; an
    error other than "does not exist" is returned, so that A-08 can keep
    reporting "cannot decide".
  - Remove the marker. A marker that is already gone is not an error.
  - Whether a path is the marker. The path is absolute and clean, as the
    guard's path reading gives it. The caller also gives the Git
    directory and the common Git directory. The answer is yes when the
    last element is the marker's name, compared without case, and an
    earlier element is `.git` without case, or its directory is one of
    the two given directories, compared without case. This is the
    guard's rule today.
  - Whether text names the marker: the name occurs in it, compared
    without case.
- **What leaves guardrule's interface.** The marker's file name and the
  format and parse functions. No caller needs them once the module
  exists. `vibe unlock`'s output still prints the marker's path, so
  writing returns the path it wrote.
- **The self-unlock rule stays in the guard.** It refuses a command
  that runs `vibe unlock`, or that has a word or redirection naming the
  marker. It asks the module only whether a word names the marker.
  Reading `vibe`'s subcommand stays in the guard.
- **A-08's finding text.** The finding still names the marker as
  `.git/vibe-unlock`. That phrase is report wording and stays in the
  audit, built from the module's name rule, not a second copy of the
  name.
- **No behaviour change.** Every caller's observable behaviour stays the
  same: file content and mode, refusal decisions and reasons, CLI output
  and errors, the audit's findings.

## Testing Decisions

- A good test drives the module through its interface on a real
  temporary Git repository and checks what is on disk and what the
  module answers. Prior art: guardrule's repository discovery tests,
  which use `internal/testkit`'s repositories.
- Module tests:
  - write, then valid before the expiry and not valid after it
  - missing marker, empty file, two lines, a non-RFC 3339 line, and an
    empty directory path: never valid
  - exists before and after removal
  - removing twice succeeds
  - the file holds one line and has mode 0600 where the platform reports
    modes
  - path recognition for every case the guard's unlock tests cover
    (inside `.git`, the Git directory of a linked worktree, the common
    Git directory, mixed case), plus a `vibe-unlock` outside any Git
    directory, which is not the marker
- The callers' existing tests stay and must pass unchanged: the guard's
  unlock and relock tests and its test cases, `vibe unlock`'s CLI tests,
  and the audit's A-08 rule tests through `contract.Audit` (ADR 0028).
  Tests that only exercise the format and parse pass-throughs move to
  the module's tests.

## Out of Scope

- How the common Git directory is found (spec 0069). Unchanged.
- The unlock's bounds, default length and wording in `vibe unlock`.
- What the guardrail-settings rule protects, and its order before the
  guard-policy rule.
- Making relock part of the module's policy, such as removing an
  expired marker on read. Removal stays an explicit call.
- The guard policy and its exceptions (spec 0077).

## Acceptance Criteria

- [ ] guardrule has one unlock marker module with the operations above,
      and its interface no longer offers the marker's file name or the
      format and parse functions.
- [ ] No production code outside the module joins a directory with the
      marker's name or reads, writes, stats or removes the marker.
- [ ] The self-unlock rule stays in the guard and uses the module only
      for the name match.
- [ ] The module's tests run on temporary repositories through
      `internal/testkit`.
- [ ] Every existing guard, CLI and audit test passes unchanged, apart
      from tests of the removed pass-throughs, which move to the module.
- [ ] `task verify` passes and `task audit` says `Verdict: conformant`.

## Further Notes

- Spec 0053 defines the marker and A-08. Spec 0069 made `vibe unlock`
  find the common Git directory as the guard does. This spec puts the
  rest of the marker behind one interface.
- `docs/usage.md` and GLOSSARY.md ("Unlock") describe the marker
  without naming the code, so they need no change.
