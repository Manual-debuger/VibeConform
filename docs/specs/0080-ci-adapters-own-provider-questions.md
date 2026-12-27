# Spec 0080: The CI provider readers answer the provider questions

Status: proposed (2026-12-27). Issue #TBD. From the architecture review
of 2026-12-27 (candidate 7). Depends on spec 0076, which gives C-05 one
fix path. A refactor: no contract change, and every report stays the
same, byte for byte.

## Problem Statement

Spec 0067 put the CI provider behind a seam. Each provider's reader
(GitHub Actions and GitLab CI) fills one CI model, and C-01, C-02, C-04,
C-05, D-03 and R-01's CI part each have one implementation that reads
only the model and the provider's wording. Two adapters justify that
seam, and it has paid off. Three kinds of provider knowledge are still
outside it.

**Platforms are mapped one way in a table and the other way in each
reader.** One table holds what C-05's findings say about each platform:
its name, a GitHub-hosted runner label and the GitLab job keys that pick
one of its runners. The reverse mapping, from a runner label or tag to a
platform, is written out again in each reader:

- the GitHub reader matches a label equal to the platform's name or
  beginning with `ubuntu-`, `windows-` or `macos-`;
- the GitLab reader looks for the platform's name inside each tag, in
  its own list of platforms.

To add a platform, a maintainer changes the configuration's platform
list, the table and both readers, and must keep the readers' matching in
step with the table's suggestions by hand.

**D-02 asks which provider it is.** D-02 (update bots) asks the audit
whether the CI is GitLab CI, and then decides:

- whether Dependabot counts. It does not run on GitLab.
- which ecosystem covers the CI's own pins: Dependabot's and Renovate's
  `github-actions` on GitHub, and Renovate's `gitlabci` on GitLab, plus
  `gitlabci-include` when the pipeline has `project:` includes. D-02
  reads those includes from the model itself.
- where the CI can merge updates without review. On GitHub this is a
  workflow step running `gh pr merge --auto`, found by walking the
  GitHub workflows directly.
- the failure message and fix when no bot is configured.

**C-03's applicability asks which provider it is.** C-03 (workflow
permissions) is not applicable on GitLab CI, because GitLab job tokens
have no per-file permissions. Its applicability asks whether the CI is
GitLab CI.

Each of these is a fact about the provider, answered outside the
provider's reader. A third provider would mean editing D-02, C-03 and
both platform readers, not just writing a reader.

## Solution

Each provider's reader answers the provider questions itself, and the
platform table is read in both directions.

- The platform table holds, for each platform, what each provider's
  reader recognizes as that platform as well as what the findings
  suggest. Both readers look platforms up in it. A new platform touches
  the configuration's platform list and the table, and nothing else.
- The CI model answers four questions that today are asked of the
  provider's identity:
  - which update-bot ecosystems cover the CI's own pins, with the
    finding for each one a bot leaves out;
  - whether Dependabot counts, with the finding when it does not;
  - which CI steps merge updates without review;
  - whether jobs have per-file permissions, with the reason when they
    do not.
- D-02 and C-03 ask the model. No rule outside the CI model and its
  readers names a provider.

Every report stays exactly the same.

## User Stories

1. As an adopter on GitHub Actions, I want D-02 to accept Dependabot or
   Renovate covering `github-actions`, as today, so that my verdict does
   not change.
2. As an adopter on GitLab CI, I want D-02 to accept only Renovate,
   covering `gitlabci`, and `gitlabci-include` when my pipeline has
   `project:` includes and I list `enabledManagers`, as today, so that
   my verdict does not change.
3. As an adopter on GitLab CI with only Dependabot configured, I want
   the same finding, "Dependabot does not run on GitLab, …", and the
   same Renovate fix, so that the report reads as before.
4. As an adopter with no update bot, I want the same finding and fix
   for my provider, so that the report reads as before.
5. As an adopter on GitHub Actions, I want a workflow step that runs
   `gh pr merge --auto` reported under D-02, as today, so that
   unreviewed merges are still caught.
6. As an adopter on GitLab CI, I want C-03 reported not applicable with
   the same reason, so that the report reads as before.
7. As an adopter whose repository has no CI the audit reads, I want
   D-02 and C-03 to behave as today. Both read as GitHub Actions there:
   D-02 asks for `github-actions` and accepts Dependabot, and C-03
   applies.
8. As an adopter, I want C-05 to recognize the same runner labels and
   tags as platforms as today, in the same order, so that its findings
   do not change.
9. As a maintainer, I want one table that maps platforms to runners and
   runners to platforms, so that the readers cannot drift from the
   findings' suggestions.
10. As a maintainer, I want to add a platform by changing the
    configuration's platform list and the table, so that the readers
    need no edit.
11. As a maintainer, I want D-02 free of provider branches, so that it
    reads as the update-bot property it checks.
12. As a maintainer, I want C-03's applicability to ask whether jobs
    have per-file permissions, so that the rule states the reason and
    not a provider's name.
13. As a maintainer, I want each provider's answers next to its reader,
    so that a third provider is one reader that fills the model and
    answers the questions.
14. As a maintainer, I want D-02's findings pinned by goldens for both
    providers before the change, so that the refactor cannot change
    them unnoticed.

## Implementation Decisions

- **The platform table.** One ordered table of the platforms. For each
  platform it holds: its name in findings, the GitHub-hosted runner
  label C-05 suggests, the GitLab job keys C-05 suggests, the runner
  labels the GitHub reader recognizes as the platform (the platform's
  own word, or a label that begins with `ubuntu-`, `windows-` or
  `macos-`), and the GitLab rule (a tag that contains the platform's
  word, compared without case). Both readers look platforms up in the
  table and no longer list platforms themselves.
- **Order.** The table's order is the GitLab reader's order today:
  Windows, Linux, macOS. One GitLab tag can name more than one platform
  (`linux-windows`). The order in which they are added is the order of
  the job's platforms, which C-05 gathers across jobs. Keeping the order
  keeps C-05's findings byte-identical however they use it. The GitHub reader's matches never overlap, so order
  does not matter there.
- **What stays in the readers.** Reading a runner from the
  configuration stays with each reader: GitHub's matrix expansion and
  its rule that a label holding `${{` is unknown, and GitLab's variable
  substitution, `parallel: matrix` expansion and its image rule (no tags
  and an `image:` is Linux). Only the label and tag to platform step
  moves to the table.
- **The provider questions.** The CI model answers them from the
  reader that filled it. Each answer carries the wording its findings
  use today.
  - **Ecosystems for the CI's pins.** For Dependabot: `github-actions`
    on GitHub, none on GitLab. For Renovate's `enabledManagers`:
    `github-actions` on GitHub; `gitlabci` on GitLab, plus
    `gitlabci-include` when the model holds a `project:` include. Each
    comes with the finding D-02 reports when it is left out.
  - **Whether Dependabot counts.** Yes on GitHub. On GitLab, no, with
    the finding "Dependabot does not run on GitLab, …" and the Renovate
    fix.
  - **The no-bot finding.** The file, message and fix D-02 reports when
    no bot is configured, per provider.
  - **CI steps that merge updates without review.** On GitHub: every
    step of a parsed workflow that runs `gh pr merge` with `--auto`, as
    the model's parsed workflows hold them. On GitLab: none, as today.
    D-02 attaches these findings where it does today, to Dependabot.
  - **Per-file job permissions.** Yes on GitHub. On GitLab, no, with
    C-03's not-applicable reason.
- **No CI read.** When the audit reads no CI (none configured, or only
  a provider `vibe` does not read), D-02 and C-03 get the GitHub Actions
  answers, as they do today. This fallback is decided in one place, next
  to where the audit picks the provider. It is not decided in each rule.
- **What goes.** The audit's "is the CI GitLab CI" question is deleted.
  D-02 and C-03 were its only callers. D-02's own walk over the GitHub
  workflows goes too.
- **Out of the table: C-05's fix wording.** Spec 0076 gives C-05 one
  fix path, with the platforms it requires supplied by the audited
  contract. This spec only makes that path read the platform table. It
  does not touch the 1.x wording.
- **Provider-only fields stay.** The model keeps its fields that only
  one provider fills (GitHub's workflows and `uses:` references,
  GitLab's images and includes). C-03 keeps reading the workflows. It
  applies only where the model says jobs have per-file permissions.

## Testing Decisions

- A good test runs a fixture repository through `contract.Load` and
  `contract.Audit` and checks the rule's findings in the report (ADR
  0028). No test calls a reader or a provider answer directly.
- Characterization first, as spec 0067 did. D-02's rule tables for
  both providers are moved into the CI findings goldens, one golden per
  provider, before any code moves. They are compared in full: file,
  message and fix, in report order. Prior art: the C-01 to C-05, D-03
  and R-01 goldens in the CI golden tests.
- Every existing CI golden stays byte-identical: C-01 to C-05, D-03,
  R-01 and the new D-02 goldens, for both providers. A changed golden is
  a regression, not a reason to update it.
- New cases, written first, each with a golden section:
  - D-02 with no CI read and Dependabot covering `github-actions`
    (passes as today)
  - C-03 with no CI read (applies as today)
  - C-05 on GitLab with a tag that names two platforms, which pins the
    table's order
- The text report goldens in the CLI suite stay unchanged.

## Out of Scope

- New platforms or a third CI provider. This spec only makes either one
  touch fewer places.
- C-05's required platforms and its 1.x fix wording (spec 0076).
- Removing the model's provider-only fields.
- Changing what D-02 accepts on either provider, or adding auto-merge
  detection for GitLab CI.
- The default-branch note and other differences between the readers
  that no rule outside the CI model sees.

## Acceptance Criteria

- [ ] The platform table maps both ways, and neither reader lists
      platforms or their runner words itself.
- [ ] D-02 and C-03 ask the CI model their provider questions. The
      audit's "is the CI GitLab CI" question is gone, and no rule
      outside the CI model and its readers compares the provider.
- [ ] With no CI read, D-02 and C-03 behave as today, decided in one
      place.
- [ ] D-02 has CI findings goldens for both providers, added before the
      refactor and unchanged by it.
- [ ] Every CI golden and every CLI report golden is byte-identical.
- [ ] `task verify` passes and `task audit` says `Verdict: conformant`.

## Further Notes

- Spec 0055 brought GitLab CI into the C rules and D-02. Spec 0067 gave
  each C rule one implementation over the model. This spec moves the
  last provider questions behind the same seam.
- A further provider question may appear outside the CI model before
  this spec lands. If it does, it joins the four above.
