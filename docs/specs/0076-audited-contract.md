# Spec 0076: The audited contract answers what a contract version says

Status: proposed (2026-12-27). Issue #269. A refactor of
`internal/contract`. No contract change: the contract versions, the
rules, their levels, the guard corpus and every verdict stay the same.
One output changes: `vibe audit --explain A-02` and `--explain R-01`
print the details of the audited contract only, not of both MAJORs.
Every other report, text and JSON, under 1.x and 2.x, stays
byte-identical.

## Problem Statement

`vibe` audits two contracts side by side, one for each MAJOR it
implements: a declared 1.y.z is audited as 1.2.0, and a declared 2.0.z
or 2.1.z as 2.1.0. What a contract version says about a rule (its
level, its text, when it applies, and how its check reads the
repository) is not answered in one module. It is spread across the
rule registry, the configuration, the environment the checks read and
the checks themselves.

- **A revision carries only text and applicability.** The rule
  registry states the design outright: "a check that differs between
  contract versions reads the audited version itself"
  (`internal/contract/rules.go`, `Revision`). So a check that changed
  between versions holds its own version branch:
  - C-05 branches twice on whether it follows `platforms`, and the CI
    wording keeps two parallel families of C-05 fixes per CI provider.
  - The guard probe branches four times on the exception readings.
  - The vibe recognizer is built from a true/false reading.
- **The guard set's level is asked in several places.** The
  configuration's binding check, `require`'s validation, the
  applicability of the guard-testing rules, R-01's guard half, the
  A-01 hook reading and `vibe init` each reach the question in their
  own way. A helper reads the guard set's level history directly
  rather than the registry, "so that a check can call it".
- **Spec 0074 touched 12 production files in `internal/contract`**,
  and about five in `internal/cli`, to change a handful of readings.
  The rule registry was in 10 of its commits. R-01's guard half first
  wrote its own guard-set test inline. A later commit folded it into
  the one binding check.
- **Two idioms ask the same question.** The 2.0 readings test the
  audited version for equality; the 2.1 readings test its order. Since
  each MAJOR has exactly one audited contract, the two always agree.
  A reader cannot tell that without reading the version rules.
- **A revision is a whole snapshot.** It restates the title, every
  part's check text and the applicability together. Changing only the
  applicability of the rules that test the guard means copying their
  text into a revision. R-01's static check text had to become a
  shared constant so that its revision could repeat it unchanged.
- **`Rule.Level` has two meanings.** On a registry rule it is the
  level the rule was added with; on a rule that `At` returned, it is
  the level under that contract. The public registry accessors return
  the first form, so every caller must remember to resolve.
- **`--explain` is partly version-blind.** The details text takes no
  version, so A-02's exception text and R-01's vibe-calls text print
  both MAJORs, whatever `vibe.yaml` declares.
- **R-01 finds A-02's verdict by a string key** and a private field
  that only A-02 sets.

This cost recurs with every contract MINOR. The contract went from
1.0.0 to 2.1.0 between 2026-10-19 and 2026-11-30. ADR 0007's
amendment makes an adopter pilot part of the gate that ends each
alpha, and a pilot finding classified as a contract change becomes a
new MINOR.

## Solution

The **audited contract** becomes one deep module: the contract as
`vibe` audits a declared version. There is one for each MAJOR `vibe`
implements. It is resolved once, from the version alone, and it
answers every question that two contract versions answer differently:

- each rule's level, title, per-part check text and applicability;
- whether a rule can be waived;
- the details `--explain` prints after a rule's check;
- every **reading**: how a guard exception counts, whether a deny case
  runs again without its exceptions, how a call of `vibe` is
  recognized, which platforms C-05 requires, and the guard set's
  level.

Checks ask the audited contract. No check compares contract versions.
Where two versions differ only in data or wording, the reading returns
that data, and the check has no branch. Where they differ by a whole
code path, such as the rerun of a deny case, the reading is a
true/false answer.

A rule's history is stated per aspect: a revision names the contract
version and only the aspects it changes. Rules are reached only through
an audited contract, so a rule a caller holds always reads as it does
under that contract.

For an adopting repository nothing changes, except that
`vibe audit --explain A-02` and `--explain R-01` print the details of
the contract `vibe.yaml` declares and not those of the other MAJOR.

## User Stories

1. As a maintainer of vibe, I want one module to answer what a contract
   version says about a rule, so that a contract MINOR changes one
   module and not twelve files.
2. As a maintainer of vibe, I want each check to ask the audited
   contract for a reading, so that no check compares contract versions.
3. As a maintainer of vibe, I want a reading to return the data a check
   needs, such as the platforms C-05 requires, so that the check has
   no version branch.
4. As a maintainer of vibe, I want a reading to stay a true/false
   answer only where the versions differ by a whole code path, so that
   readings are not split into data for the sake of it.
5. As a maintainer of vibe, I want the audited contract to be resolved
   from the contract version alone, so that I can test it as a table
   without building a configuration.
6. As a maintainer of vibe, I want the configuration to combine the
   guard set's level under the audited contract with `require` in one
   place, so that "does the guard set count in the verdict" has one
   answer.
7. As a maintainer of vibe, I want one way to tell the contracts
   apart, so that I do not have to know that "equals 2.1.0" and "at
   least 2.1.0" agree.
8. As a maintainer of vibe, I want a revision to state only the
   aspects it changes, so that making a rule not applicable does not
   mean copying its title and check text.
9. As a maintainer of vibe, I want a level change to be one aspect of a
   revision, so that a rule's history is one list.
10. As a maintainer of vibe, I want an aspect that no revision changes
    to carry forward, so that a revision cannot drop text by accident.
11. As a maintainer of vibe, I want rules to be reachable only through
    an audited contract, so that `Rule.Level` always means the level
    under the contract the caller asked about.
12. As a maintainer of vibe, I want a test to keep standing in for
    parts through the audit options, with the stand-in's level history
    stated, so that the runner tests keep their seam.
13. As a maintainer of vibe, I want the test helpers to take the
    audited contract they audit under, so that they stop pinning
    contract 1.2.0's levels.
14. As a maintainer of vibe, I want the waiver and `require` validation
    to ask the audited contract whether a rule exists and is SHOULD, so
    that a configuration error names the same level the report shows.
15. As a maintainer of vibe, I want the guard-testing rules'
    applicability under 2.1.0 to be a revision of one aspect, so that
    their title and check text are stated once.
16. As a maintainer of vibe, I want C-05 to have one fix path, given
    the platforms the audited contract requires, so that the 1.x and
    2.x fixes are not chosen inside the check.
17. As a maintainer of vibe, I want the 1.x C-05 wording that differs
    from the 2.x wording to stay, behind the audited contract, so that
    a 1.x adopter's report does not change.
18. As a maintainer of vibe, I want R-01's last part to ask the earlier
    results one typed question, "A-02's verdict on its deny cases, and
    whether A-02's probe ran", so that R-01 does not find A-02 by a
    string key.
19. As a maintainer of vibe, I want the guard exception uses to stay
    report output that A-02 and A-09 both set, so that the report keeps
    listing them in run order.
20. As a maintainer of vibe, I want R-01's guard half to keep asking
    whether the guard set counts in the verdict, so that a MUST rule
    holds a repository to the guard only where the guard set binds.
21. As a maintainer of vibe, I want findings that name the contract
    version, such as the guard policy's version finding, to take it
    from the audited contract, so that no check reads the configuration
    for it.
22. As a maintainer of vibe, I want the explain details to come from
    the audited contract, so that `--explain` and the audit cannot
    disagree about a rule.
23. As an adopting repository that declares 2.x, I want
    `vibe audit --explain A-02` to say how exceptions count under 2.x
    only, so that I do not have to skip the 1.x paragraph.
24. As an adopting repository that declares 1.x, I want
    `vibe audit --explain R-01` to say what counts as a call of vibe
    under 1.x only, so that the explanation matches my audit.
25. As an adopting repository with no `vibe.yaml`, I want `--explain` to
    explain a rule under the latest contract, so that the explanation
    matches what `vibe init` would declare.
26. As an adopting repository that declares 1.x, I want my report to stay
    byte-identical, so that a refactor of vibe does not show up as a
    change in my CI logs.
27. As an adopting repository that declares 2.0.0, I want my audit to stay
    the 2.1.0 audit it is today, so that the refactor changes no verdict.
28. As an agent running the setup skill, I want the audit's findings
    and fixes to stay the same, so that the setup skill's references
    and drift checks stay valid.
29. As a maintainer of vibe, I want a new reading to be one entry in
    the audited contract and one call in the check that needs it, so
    that the next contract MINOR has a known shape.
30. As a maintainer of vibe, I want the next contract MAJOR to be one
    more audited contract, so that adding it does not mean adding
    version branches to existing checks.

## Implementation Decisions

- **The audited contract is a module of `internal/contract`.** The
  package offers the audited contract for a contract version. It lists
  its rules in report order, looks one up by ID, gives each rule's
  level and whether it can be waived, gives the explain details of a
  rule, and answers each reading. Checks reach it through the
  environment they already read. The report keeps showing the
  declared and the audited version.
- **One audited contract per implemented MAJOR.** The version rules
  stay as they are: a declared version maps to the latest MINOR that
  `vibe` implements for its MAJOR. The audited contract is resolved
  once per audit, and once per `--explain`. It depends on the version
  only, never on the configuration.
- **The configuration combines, the audited contract does not.** "Does
  the guard set count in the verdict" stays the configuration's one
  answer. It asks the audited contract for the guard set's level and
  combines that with `require`. `require`'s guard-set validation and
  the waiver validation ask the audited contract for a rule's
  existence and level. Where the declared version is unusable, the
  configuration uses the latest audited contract, as it does today.
- **Readings.** The readings of spec 0072 and spec 0074 move onto the
  audited contract:
  - **Exception reading** (data): how a guard exception counts for a
    deny case, under 1.x and under 2.x. Spec 0077 gives it its shape.
    This spec only moves the choice onto the audited contract.
  - **Rerun** (true/false): whether a deny case that an exception lets
    through runs again without it. This is a whole code path.
  - **Vibe recognizer** (data): the recognizer that R-01 and C-04 use
    to find calls of `vibe`, by name under 1.x and by last path
    element under 2.x.
  - **C-05's platforms** (data): for a configuration's `platforms`,
    the platforms C-05 requires. Under 1.x that is Linux and Windows,
    and under 2.x every declared platform.
  - **C-05's fix phrasing** (data): which phrasing of C-05's fixes the
    CI wording uses. 1.x phrasing is kept where it differs from the
    2.x phrasing for the same platforms.
  - **Guard set level** (data): MUST under 1.x, SHOULD under 2.x.
- **C-05 has one fix path.** C-05 asks the audited contract for the
  platforms it requires and the fix phrasing, and passes both to the CI
  wording. It has no version branch. The CI wording keeps the 1.x
  phrases that would otherwise change a 1.x report and drops those
  that produce the same text as the 2.x phrase for Linux and Windows.
  The CI findings goldens decide which phrases are which.
- **Revisions per aspect.** A rule's history is one list of revisions,
  oldest first. Each names the contract version that made it and only
  the aspects it changes: the level, the title, the check text of a
  named part, the applicability and its "not applicable when" text. An
  aspect no revision changes carries forward from the rule as it was
  added. Level changes become a revision aspect, not a separate list.
  The guard-testing rules' 2.1.0 revision states only their
  applicability, and R-01's states only its execution part's check
  text.
- **Rules reachable only through an audited contract.** The rule
  registry becomes private. The public accessors that return
  unresolved rules go. A rule obtained from an audited contract has
  its level, title, check text and applicability under that contract,
  so `Rule.Level` has one meaning.
- **Stand-ins keep their seam.** The audit options still accept a list
  of rules that replaces the registry (spec 0064). A stand-in states
  its own level history and revisions, and the audit resolves them
  against the audited contract, as it does today. A test that needs a
  registry rule as a stand-in takes it from the audited contract it
  audits under.
- **The test helpers take an audited contract.** The fixture helpers
  that list rule IDs by level or build stand-ins from the registry take
  the audited contract they mean. They stop pinning 1.2.0.
- **`--explain`.** The CLI looks the rule up in the audited contract its
  Contract line names: the one `vibe.yaml` declares, or the latest when
  there is none. The details text comes from the same audited contract.
  A-02's exception text and R-01's vibe-calls text keep one paragraph
  each, for that contract's MAJOR. The "Waivable" line asks the audited
  contract.
- **R-01 asks one typed question of the earlier results.** The last
  part's view of earlier results gains one accessor: A-02's verdict on
  its deny cases, and whether A-02's probe ran. The private carrier
  stays inside the result (specs 0064 and 0071); only the string key
  and the field read leave R-01. The general accessor by rule ID and
  part kind stays for stand-in last parts. The guard exception uses
  stay report output that A-02 and A-09 set.
- **R-01's guard-set check stays.** R-01 passes its guard half when
  Claude Code is not in `agents` or the guard set does not count in the
  verdict. That answers "does a MUST rule hold the repository to the
  guard". A-02's applicability answers a different question, "is there
  a guard to test". Both already ask the configuration's one binding
  answer, so this is not duplication.
- **Findings that name the version** (the guard policy's version
  finding, the note on CI providers) take it from the audited contract.
- **No dependency direction changes.** Everything stays inside
  `internal/contract`; the CLI keeps importing only its public
  interface.

## Testing Decisions

- A good test crosses the audited contract's interface or
  `contract.Audit`'s, never a check function (ADR 0028). It asserts on
  readings, resolved rules or the report, not on how a revision is
  stored.
- **One table per audited contract.** A test gives each declared
  version (1.0.0, 1.2.0, 2.0.0, 2.1.0, a newer 1.x and 2.x PATCH) and
  asserts the audited contract it resolves to, every reading it gives,
  and each rule's level, title, check text and "not applicable when"
  text. It extends the existing rule-levels test. No configuration or
  fixture is needed.
- **Revision aspects.** Stand-in rules with revisions of one aspect each
  show that an unrevised aspect carries forward and that a level
  revision changes the verdict. They go through `contract.Audit` with
  stand-ins, as the rule-levels test does today.
- **Audit-level tests keep one case per reading** through
  `contract.Audit`: the existing guard-set, C-05, exception, rerun and
  vibe-by-path cases stay. A test that only re-proves a reading's
  table is removed.
- **The goldens are the oracle.** Every CI findings golden, every report
  golden and every explain golden except A-02's and R-01's stays
  byte-identical. A-02's and R-01's explain goldens split into one per
  audited contract, and that diff is reviewed as the one intended
  output change.
- **R-01's cases** in the guard-set tests assert through the report:
  pass without Claude Code, pass where the guard set does not bind,
  A-02's deny verdict where it binds, and "cannot decide" where A-02's
  probe did not run.
- **The CLI suite** keeps its `--explain` tests. They cover the Contract
  line, the Waivable line under each audited contract, and the
  explanation with no `vibe.yaml`.
- Prior art: the rule-levels test, the guard-set tests, the CI findings
  goldens, the explain goldens and the registry tests.

## Out of Scope

- Any contract change: new rules, levels, readings or wording.
- The shape of the exception reading and the guard policy reader
  (spec 0077).
- The CI provider adapters' platform tables and the provider questions
  D-02 and C-03 ask (spec 0080). This spec gives C-05 one fix path but
  does not move platform recognition.
- The 1.x C-05 phrases that differ from 2.x. They stay so that 1.x
  output stays byte-identical. Dropping them would be a separate
  decision.
- The JSON report's shape.
- Stale wording in the registry's doc comments that is unrelated to
  versions ("one rule of contract 1.0.0").

## Acceptance Criteria

- [ ] No check, and no code outside the audited contract and the version
      rules, compares contract versions.
- [ ] Each reading listed in Implementation Decisions is answered by the
      audited contract. C-05 has no version branch.
- [ ] A revision states only the aspects it changes. The guard-testing
      rules' 2.1.0 revision states only their applicability.
- [ ] The rule registry is private, and every rule a caller outside the
      registry holds comes from an audited contract.
- [ ] R-01 reads A-02's deny-case verdict through one typed accessor.
- [ ] The table test covers every declared version listed in Testing
      Decisions.
- [ ] Every golden except the A-02 and R-01 explain goldens is unchanged;
      those two print one MAJOR's details each.
- [ ] `task verify` passes and `task audit` says `Verdict: conformant`.

## Further Notes

- The readings were named in spec 0072 ("The readings that differ
  between the contracts this vibe implements") and extended in spec
  0074. This spec completes that design; it does not replace it.
- For GitHub Actions, the 1.x C-05 fixes and the 2.x fixes for declared
  Linux and Windows produce the same text. For GitLab CI, the 1.x fix
  for a verify command that is called nowhere differs, and so does the
  fix for one that lacks both Linux and Windows. Those GitLab phrases
  are the 1.x wording that stays.
- Spec 0074's commit history shows the cost this spec removes. Look at
  the commits that refactor the contract to "one parser of X.Y.Z
  versions", "Rule.At resolves the level too" and "the guard set binds
  once".
- Spec 0077 builds on the exception-reading slot this spec creates, and
  spec 0080 on C-05's single fix path.
