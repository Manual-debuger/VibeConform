# Spec 0077: One exception reading for the guard and the audit, and a guard probe testable without processes

Status: proposed (2026-12-27). Issue #TBD. Depends on spec 0076 (the
audited contract). Records its central decision in ADR 0030. A
refactor: no contract change and no verdict change. The contract
versions, the guard corpus, every audit rule and every `vibe-guard`
decision stay the same.

## Problem Statement

Whether a guard exception lifts a refusal is answered twice, once by
`vibe-guard` and once by the audit, and the two answers are kept in
step by a test rather than by construction.

- `vibe-guard` lifts a refusal by the simple command a rule refused,
  or by the path it refused after reading that path its one way:
  backslashes become slashes, a Git Bash `/d/…` drive becomes `D:/…`,
  and a relative path is joined to the payload's directory or the
  project root (spec 0069).
- The audit's A-02 parses the corpus case again and reads the
  exception through one of two entry points of guardrule's exception
  module: one for contract 1.x (any simple command of the case) and
  one for 2.x (only the simple commands the case's `refuses` names,
  compared as text). It reads a case's path as raw text, without the
  guard's path reading.
- guardrule offers four entry points to one question. Callers must
  know which one fits their contract version and whether they hold a
  command, a path or a whole tool call.
- A test that runs every deny case through `vibe-guard` with each
  exception built for it holds the readings together. Its list of
  known differences, and specs 0069 and 0070, are the cost of keeping
  two readings.

The guard probe that uses the audit's reading has a second problem:
its logic cannot be tested without processes.

- "Does an exception count for this deny case" is decided across the
  deny-case judgement, the rerun without the exceptions, and the two
  corpus matchers, with branches on the audited contract in four
  places.
- The guard policy is read five ways in one audit: as A-04 reads it,
  for the report's listings, for the probe's exceptions, to ask
  whether `vibe-guard` can load it, and as raw text for the rerun.
- Testing the exception matrix needs Go, Bash and a built `vibe-guard`,
  and runs hundreds of hook processes. Restoring the guard policy after
  a failed rerun can only be checked by an internal test, because the
  audit resets the probe copy before any later part could see it.

## Solution

guardrule owns one decision: does this guard exception lift this
refusal. A refusal is the simple command a rule refused or the path it
refused. The path reading that `vibe-guard` uses today happens inside
the decision, so every caller reads a path the same way.

- `vibe-guard` calls the decision for each refusal it finds.
- The audit calls it per corpus case through the audited contract's
  exception reading (spec 0076): the 1.x reading applies it to every
  simple command of the case, the 2.x reading to the simple commands
  the case's rule refuses. `vibe-guard` always uses the newest reading.
- Because both call one module, a change to how an exception lifts a
  refusal is a change to the contract's reading, and needs a contract
  revision (ADR 0030).

Inside the audit, one guard policy module reads the guard policy once
per audit and answers every question the audit asks of it. The guard
probe reaches the hooks through a hook-runner seam. In production the
probe copy runs the hooks as processes; a test can put a scripted guard
there and run the whole 1.x and 2.x exception matrix through
`contract.Audit` without starting a process.

Nothing an adopting repository sees changes: the same report, the same
findings, the same verdict, and the same `vibe-guard` decisions.

## User Stories

1. As a maintainer, I want one module to decide whether a guard
   exception lifts a refusal, so that the guard and the audit cannot
   read an exception differently.
2. As a maintainer, I want the path reading inside that decision, so
   that a Git Bash `/d/…` path or a backslash path in a guard exception
   case is read the same way by the guard and the audit.
3. As a maintainer, I want guardrule's exception module to have one
   entry point instead of four, so that a caller does not have to know
   which match fits its contract version.
4. As a maintainer, I want the 1.x and 2.x exception readings to live
   in the audited contract, so that the audit picks a reading in one
   place and the checks never compare contract versions.
5. As a maintainer, I want `vibe-guard` to use the newest reading, so
   that the reference guard and the latest contract agree by
   construction.
6. As a maintainer, I want a change to the shared decision to need a
   contract revision, so that a guard change that alters the contract's
   reading cannot pass unnoticed.
7. As a maintainer, I want the two-readings test to list only the cases
   where a different built-in rule refuses the call, so that its list
   of differences shows what the audit's reading deliberately ignores
   and nothing else.
8. As a maintainer, I want the guard policy read once per audit, so
   that A-04, the report's listings, the guard probe and the rerun see
   the same entries.
9. As a maintainer, I want the guard policy module to say whether
   `vibe-guard` can load the file, so that the probe and A-04 do not
   parse it again to ask.
10. As a maintainer, I want the guard policy module to give the file
    without a set of exceptions, so that the rerun does not rewrite JSON
    of its own.
11. As a maintainer, I want the guard probe to reach the hooks through
    a hook-runner seam, so that tests can stand in for the hook
    processes.
12. As a maintainer, I want that seam on the probe options, set only by
    tests, so that tests still go through `contract.Audit` as ADR 0028
    requires.
13. As a test author, I want a scripted guard that maps a case and the
    guard policy to an exit code, so that I can write the 1.x and 2.x
    exception matrix as a table.
14. As a test author, I want the exception matrix to run without Go,
    Bash or a built `vibe-guard`, so that it runs on every machine and
    in milliseconds.
15. As a test author, I want a few real-process cases with a built
    `vibe-guard` to stay, so that the wiring from the guard probe to a
    real hook is still covered.
16. As a test author, I want to check through `contract.Audit` that the
    rerun restores the guard policy after a failed rerun, so that the
    internal test for it can go.
17. As an adopter, I want the same report and verdict as before, so
    that a refactor of `vibe` does not change my repository's
    conformance.
18. As an adopter, I want `vibe-guard` to refuse and allow exactly the
    same calls as before, so that my agent sessions behave the same.
19. As a maintainer, I want the corpus's `fixed` and `refuses` marks to
    stay, so that the audit still treats the guard as a black box and
    names what each case's rule refuses on its own.
20. As a reviewer, I want any changed corpus or audit verdict to stop
    the work for a decision, so that a refactor never changes the
    contract silently.

## Implementation Decisions

- **One lift decision in guardrule.** guardrule's exception module
  answers one question: does this exception lift this refusal. A
  refusal is either a simple command a rule refused or a path a rule
  refused, together with the directory and project root the path is
  read against. The exception's rule must be the refusing rule; a
  command exception must prefix the simple command; a path exception's
  glob must match the path made relative to the project root. The
  four entry points (any simple command of a tool call, only refused
  simple commands of a tool call, a path, a simple command) become
  this one. Helpers that only a reading needs (such as "every simple
  command of a tool call") are guardrule's internals or the audited
  contract's, not part of the exception module's interface.
- **The path reading moves into guardrule.** `vibe-guard`'s one reading
  of a path (spec 0069) moves into the lift decision unchanged. The
  guard keeps calling the same reading for the paths its rules check,
  for `explain` and for `CLAUDE_PROJECT_DIR`, now from guardrule.
- **The readings live in the audited contract.** Spec 0076's audited
  contract offers the exception reading as behaviour, not as a
  true/false answer: given a corpus case and an exception, it says
  whether the exception counts. The 1.x reading applies the lift
  decision to every simple command of the case. The 2.x reading
  returns no for a fixed case, and otherwise applies the lift decision
  to the simple commands the case's rule refuses (the case's
  `refuses`, or its one simple command). The corpus case loses its two
  matching methods.
- **The guard uses the newest reading.** `vibe-guard` calls the lift
  decision with the refusal each rule match carries. It does not
  depend on the audited contract and does not choose a reading.
- **A strict refactor.** No corpus verdict, audit verdict, finding or
  `vibe-guard` decision changes. If moving the path reading into the
  audit's side changes any verdict, the work stops and the change goes
  to the user as a contract question.
- **One guard policy module in the audit.** It reads the guard policy
  once per audit, from the working tree, and offers: the entries as
  written (for the report's listings and A-04), the valid exceptions
  (for the guard probe), whether `vibe-guard` can load the file and why
  not, and the file's content without a given set of exceptions (for
  the rerun). A-04's own reading of the file's shape stays A-04's
  findings, built from the same read.
- **The exception verdict.** The deny-case judgement takes a case's
  hook outcomes, the exceptions the audited contract's reading counts
  for the case, and, under the 2.x reading, the outcome of the case's
  rerun without them. It returns refused, let through by an exception,
  run by no hook, or failed, with the finding. Its branches on the
  audited contract become calls to the audited contract's readings.
- **A hook-runner seam on the probe options.** The probe options gain
  one field that tests set: something that runs a hook command with a
  payload in the probe copy and returns the run's outcome. Nil means
  the probe session runs the hook as a process, as today. The rerun
  and the guard probes of A-02, A-03 and A-09 go through it. R-01's
  guard half runs no hook of its own; it reads A-02's verdict. It joins the probe environment and the rule list
  as the seams `contract.Audit` already offers tests (ADR 0028).
- **The rerun restore is observable.** The rerun's restore of the
  guard policy goes through the hook runner's view of the probe copy,
  so a test's scripted guard can see the file it is run with before
  and after each rerun set.
- **The corpus marks stay.** A case's `fixed` and `refuses` stay in the
  guard corpus. The audit does not learn from `vibe-guard` which rule
  refuses what; it only shares the decision of whether an exception
  lifts a refusal.
- **Dependency direction.** guardrule stays the leaf that both
  `internal/guard` and `internal/contract` import. The audit still does
  not import `internal/guard`.

## Testing Decisions

- A good test drives a public interface and asserts what a caller sees:
  a `vibe-guard` decision, a `*contract.Report`, or the lift decision's
  answer. No test calls a check function directly (ADR 0028).
- **The lift decision.** A table test in guardrule through the one
  entry point: command refusals in Bash and PowerShell, path refusals
  with relative, absolute, backslash and Git Bash `/d/…` spellings,
  an exception for another rule, a command exception that prefixes a
  different simple command, and an expansion that no exception
  matches. Prior art: guardrule's existing exception tests.
- **The two readings.** The test that runs every deny case through
  `vibe-guard` with each exception built for it stays, and so do its
  1.x ("at least as wide") and 2.x ("equal") checks. Its list of known
  differences keeps only the cases where a different built-in rule
  refuses the same call. A case that must be added to that list for
  any other reason stops the work.
- **The exception matrix through `contract.Audit`.** A scripted guard
  stands in at the hook-runner seam. It maps a corpus case and the
  guard policy it is run with to an exit code. The table covers, under
  each audited contract: an exception that counts, one that does not
  match, one for a fixed case, one for another simple command of a
  compound case, one whose rerun is refused, one whose rerun is let
  through, a case no hook ran, and a rerun that fails and must leave
  the guard policy restored. These tests need no Go, Bash or
  `vibe-guard` on `PATH`. Prior art: the runner tests that stand in for
  parts through the rule list, and `internal/contract/probetest`.
- **Real-process wiring.** A few guard probe cases keep running a built
  `vibe-guard` and the fixture shell guards, so the production adapter
  of the hook-runner seam is covered. They keep skipping without Go.
- **The guard policy module.** Covered through `contract.Audit`: A-04's
  findings, the report's listings of guard exceptions and local
  adjustments, and the unloadable-policy finding, each from fixtures
  that already exist.
- **The internal rerun-restore test goes** once the matrix covers the
  restore through `contract.Audit`.
- **Goldens.** The report and explain goldens do not change. A changed
  golden is a changed verdict or finding and stops the work.

## Out of Scope

- Any change to what an exception means under either contract, to the
  guard corpus, or to what `vibe-guard` refuses.
- Removing the corpus's `fixed` or `refuses` marks, or letting the
  audit ask `vibe-guard` which rule refuses a case.
- The baseline rules' option reading (spec 0078) and the unlock marker
  (spec 0079), though both touch the guard.
- An in-process `vibe-guard` as a test adapter for the audit. It would
  bring the guard's internals into the black-box audit tests.
- Contract readings other than the exception reading; spec 0076 owns
  them.

## Acceptance Criteria

- [ ] guardrule's exception module has one entry point that decides
      whether an exception lifts a refusal, a simple command or a path,
      and the path reading happens inside it.
- [ ] `vibe-guard` and the audit's A-02 both reach exceptions only
      through that entry point.
- [ ] The 1.x and 2.x exception readings are offered by the audited
      contract (spec 0076); no guard probe code compares contract
      versions.
- [ ] The guard policy is read once per audit, and A-04, the report's
      listings, the guard probe and the rerun all use that read.
- [ ] The probe options carry a hook-runner field that only tests set;
      nil runs hooks as processes.
- [ ] The 1.x and 2.x exception matrix runs through `contract.Audit`
      with a scripted guard and needs no Go, Bash or `vibe-guard`.
- [ ] The rerun's restore of the guard policy after a failed rerun is
      checked through `contract.Audit`, and the internal test for it is
      gone.
- [ ] The two-readings test's list of differences holds only cases
      where a different built-in rule refuses the call.
- [ ] No corpus case, `vibe-guard` decision, report golden or explain
      golden changes.
- [ ] `task verify` passes and `task audit` says `Verdict: conformant`.

## Further Notes

- Found in the architecture review of 2026-12-27 (candidates 3 and 2):
  the guard's and the audit's readings of an exception were held
  together by a test, and specs 0069 and 0070 each fixed a divergence
  between them.
- Implement the lift decision first (candidate 3), then the guard
  policy module and the hook-runner seam (candidate 2), which use it.
- `.golangci.yml` already tells the audit to share code with the guard
  through guardrule and to treat the guard as a black box; this spec
  follows both.
