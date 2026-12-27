# ADR 0030: The Guard and the Audit Share One Exception Reading

## Status

Proposed (2026-12-27). Spec 0077, issue #270. Decided in the architecture review of
2026-12-27. Builds on spec 0076 (the audited contract and its
readings).

## Context

A guard exception lets one named command or path through one agent
guard rule. Two programs decide whether an exception lifts a refusal:

- `vibe-guard`, when it decides a tool call. It reads every path one
  way (spec 0069), Git Bash's `/d/…` drives included, and matches an
  exception against the refused simple command or the normalized path.
- The audit, when A-02 asks whether an exception counts for a deny case
  of the guard corpus (spec 0072). It parses the case again and matches
  the exception against the case's text, on the raw path.

The two readings are separate code, kept in step by a test that lists
where they differ. Specs 0069 and 0070 each fixed a case where they had
drifted apart. The audit treats the guard as a black box (ADR 0025,
decision 3), and `.golangci.yml` already says that code the two share
goes through `internal/guardrule`. `vibe-guard` is released separately
from `vibe`, so an installed guard can be older or newer than the audit
that tests it.

## Decision

1. **One lift decision, in `internal/guardrule`.** Given an exception
   and a refusal (a simple command or a path), it says whether the
   exception lifts the refusal. The path reading is inside it. The
   guard calls it for each refusal it finds; the audit calls it for
   each corpus case.
2. **The audited contract picks the reading.** Under 1.x an exception
   counts when it lifts any simple command of a case; under 2.x only
   when it lifts a command the case's rule refuses, and never for a
   fixed case. Both readings use the one decision. The guard always
   uses the newest reading.
3. **The black box stays.** The audit still runs the adopter's hook
   and reads only its exit code and output. The corpus keeps its own
   `fixed` and `refuses` marks, so the audit does not ask
   `vibe-guard` which rule refuses a case. Only the exception reading
   is shared.
4. **A change to the shared decision is a contract change.** Because
   the audit's reading is the contract's, changing what the decision
   lifts needs a revision of the audited contract, with the semver
   level spec 0051 gives it.

## Consequences

- The guard and the audit cannot read an exception differently; the
  test that listed their differences shrinks to the cases where a
  different built-in rule refuses.
- A fix to how `vibe-guard` reads exception paths changes the audit's
  reading too. That is wanted, but it is no longer a guard-only change:
  the person making it must decide whether it is a contract revision.
- A third-party guard is unaffected. It has no guard policy for the
  audit to read, and the audit still tests it only through the guard
  corpus.

## Alternatives considered

- **Keep two readings and the test that compares them.** It works, but
  each new path or command spelling must be added to both and to the
  test, and two shipped bugs show the test does not catch every drift.
- **The audit calls `vibe-guard` to ask whether an exception counts.**
  That would make the audit depend on the guard's own answer about
  itself, which breaks the black box and gives a different verdict for
  each installed guard version.
