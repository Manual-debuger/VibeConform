# Spec 0081: Release notes, the release gate check and the next tag

Status: approved (2026-12-27). Issue #275. Changes how this repository
writes commit messages and cuts releases. Amends ADR 0007's gate 3
("Soak"). No contract change, and nothing in `vibe`, `vibe-guard` or
the setup skill changes.

## Problem Statement

A release of `vibe` and `vibe-guard` is a tag that a person pushes by
hand. ADR 0007's amendment of 2026-11-30 sets four gates for a release.
The ADR says "Nothing checks the gate": the person who pushes the tag
works through the list alone.

- **Gate 4 cannot be met from the history.** The release notes must
  name every breaking change since the previous release. They are
  GoReleaser's `git log` changelog, which lists subjects since the
  previous tag, a preview included. Nothing in a commit says that it
  breaks something, and the subjects follow no single form: about 25 of
  the last 40 are Conventional Commits; others start with a package
  name (`guard:`, `contract:`).
- **Gates 1 and 3 are mechanical but checked by eye.** Gate 1 asks
  whether the examples and the usage guide pin the candidate. Gate 3
  asks whether the candidate is 7 days old and whether only fixes and
  documentation landed since. Both are facts in the Git history and the
  working tree, and AGENTS.md says mechanical rules belong in tooling.
- **Gate 3 read literally never passes.** Dependabot opens weekly
  `build(deps)` pull requests. If any change other than a fix or
  documentation needs a new candidate, a weekly bump of a GitHub Action
  restarts the soak every week.
- **The next tag is worked out by hand.** ADR 0007 fixes the scheme:
  previews `vX.Y.0-alpha.N`, a release on the last preview's commit,
  PATCH releases without a preview, a breaking change in the next
  MINOR. Picking the next tag means reading the ADR and the history.

## Solution

1. **Commit messages follow Conventional Commits.** A breaking change in
   ADR 0007's sense is marked with `!` or a `BREAKING CHANGE:` footer. A
   lefthook `commit-msg` hook checks each message, and CI checks every
   commit of a pull request.
2. **git-cliff writes the release notes.** A release's notes cover
   everything since the previous release, skipping previews; a
   preview's notes cover everything since the previous tag. Breaking
   changes come first. The release workflow passes the notes to
   GoReleaser, and a maintainer can print the draft notes before
   tagging.
3. **`task release:check` checks gates 1 and 3** for a candidate and
   prints gates 2 and 4 as items for the person to confirm.
4. **`task release:next` suggests the next tag** by ADR 0007's scheme:
   the next preview, and whether the current candidate can become the
   release.

The person still decides and pushes the tag. Nothing tags on its own.

## User Stories

1. As a maintainer, I want every commit subject to say what kind of
   change it is, so that release notes can group changes by kind.
2. As a maintainer, I want a breaking change marked in the commit, so
   that the release notes name it without my reading every diff.
3. As a maintainer, I want the commit-msg hook to refuse a malformed
   message with the expected form and an example, so that I can fix it
   at once.
4. As an agent, I want the same check to run on my commits, so that a
   commit I write follows the convention without a person correcting
   it.
5. As a maintainer, I want CI to check every commit of a pull request,
   so that a commit made with hooks skipped or on another machine is
   still caught before merge.
6. As a maintainer, I want merge commits and GitHub's `Revert "…"`
   commits exempt, so that the buttons GitHub offers keep working.
7. As a maintainer, I want Dependabot's `build(deps)` subjects to pass
   unchanged, so that its pull requests need no edits.
8. As a maintainer, I want the history before this spec left alone, so
   that adopting the convention needs no rewrite.
9. As a maintainer, I want a scope to be optional and free-form, so that
   `fix(guard): …` and `docs: …` are both valid.
10. As a maintainer, I want the release notes of a release to cover all
    previews since the previous release, so that gate 4 reads one list.
11. As a maintainer, I want the notes of a preview to cover only the
    commits since the previous tag, so that a preview's notes say what
    is new in it.
12. As a maintainer, I want breaking changes listed first, with the
    footer's text, so that each break and how to move past it is at the
    top of the notes.
13. As a maintainer, I want commits of kinds an adopter does not see
    (`test`, `ci`, `chore`) left out of the notes, so that the notes
    stay readable, as they are today.
14. As a maintainer, I want to print the draft notes for the unreleased
    commits before I tag, so that I can check gate 4 before publishing.
15. As a maintainer, I want the release workflow to publish the notes
    git-cliff writes, so that the notes I checked are the notes
    released.
16. As a maintainer, I want git-cliff installed at a pinned version
    checked against its SHA-256, so that the release pipeline is pinned
    like every other CI tool.
17. As a maintainer, I want every pull request to run git-cliff with the
    repository's configuration, so that a broken configuration fails
    before a tag needs it.
18. As a maintainer, I want `task release:check <candidate>` to say
    whether the examples' audit workflows, their guard install hints,
    the Examples workflow and the usage guide all name the candidate, so
    that I do not grep for stale pins.
19. As a maintainer, I want the check to confirm that the setup action's
    pinned commit is the candidate tag's commit, so that a pin with the
    right comment and the wrong SHA is caught.
20. As a maintainer, I want the check to read whether `Contract / audit`
    and `Examples` passed on the candidate's commit, so that gate 1's
    second half is checked too.
21. As a maintainer without `gh`, I want that part reported as
    unverified rather than failed, so that the check still runs offline.
22. As a maintainer, I want the check to say how many days ago the
    candidate was published and whether that is at least 7, so that the
    soak is not counted by hand.
23. As a maintainer, I want the check to list each commit since the
    candidate that the soak does not allow, so that I know why a new
    candidate is needed.
24. As a maintainer, I want fixes, documentation, tests and CI changes
    allowed during the soak, so that work that does not change the
    shipped binaries does not restart it.
25. As a maintainer, I want a Dependabot bump that only touches CI
    allowed during the soak and one that changes the Go modules not
    allowed, so that the soak follows what ships.
26. As a maintainer, I want gates 2 and 4 printed as items to confirm,
    so that the check shows the whole gate in one place.
27. As a maintainer, I want the check to exit non-zero when a gate it
    checks fails, so that I can use it in a script.
28. As a maintainer, I want a PATCH candidate checked against gates 1
    and 4 only, as ADR 0007 says, so that a fix release does not wait
    for a soak.
29. As a maintainer, I want `task release:next` to print the next
    preview tag after a preview, so that I do not compute `alpha.N+1`.
30. As a maintainer, I want it to print the release tag a candidate
    would become, so that the release goes on the candidate's commit.
31. As a maintainer, I want it to suggest the next MINOR preview after a
    release when a feature or a breaking change landed, and the next
    PATCH when only fixes landed, so that the tag follows ADR 0007.
32. As a maintainer, I want it to list the commits that decided the
    suggestion, so that I can check its reasoning.
33. As a maintainer, I want the release tooling never to tag or push, so
    that releasing stays a person's decision.
34. As an adopter, I want release notes that name every breaking change
    and how to move past it, so that I can decide whether to take a
    MINOR.
35. As a maintainer, I want AGENTS.md and the usage guide to describe the
    commit convention and the release tasks, so that a person or agent
    new to the repository follows them.

## Implementation Decisions

- **The commit convention.** A subject is `type(scope)!: description`,
  where the scope and `!` are optional. The types are `feat`, `fix`,
  `perf`, `refactor`, `docs`, `test`, `build`, `ci`, `chore` and
  `revert`. The scope is free-form, without spaces. A breaking change is
  a change ADR 0007's amendment calls breaking. It is marked with `!` or
  with a `BREAKING CHANGE:` footer, and the footer says how to move past
  it. Exempt: commits with more than one parent, and subjects that start
  with `Revert "`. Not checked: commits made before this spec lands.
- **One dev-only `release` command.** It lives in this module but is
  not built by GoReleaser and never ships. Its logic is one package
  that imports nothing else from this module; a `depguard` rule in the
  lint configuration enforces that, as AGENTS.md requires for a new
  package boundary. It reads the Git history through `git` and the
  working tree through the file system. It never writes, tags or
  pushes. It has three subcommands:
  - **commit-msg**: checks one message, from a file (the hook) or from
    a commit range (CI). On failure it prints the subject, the expected
    form, the types and one example, and exits non-zero.
  - **check**: takes a candidate tag and reports each gate as PASS,
    FAIL, UNVERIFIED or a person's item. It exits non-zero only when a
    gate it checks fails.
  - **next**: reads the tags and the commits since the latest one and
    prints the suggested tags with the commits that decided them.
- **Tasks.** `task release:check`, `task release:next`,
  `task release:notes` and the commit-msg check are tasks in the
  repository's own Taskfile, beside build and run. They are not
  entrypoints and `verify` does not run them, so the audit's probes
  never need git-cliff or `gh`.
- **The hook and CI.** lefthook gains a `commit-msg` hook that calls the
  commit-msg task with the message file. CI gains a job that runs the
  check over the pull request's commits, from the merge base to the
  head. The job is one of the jobs `CI / gate` needs, so the required
  check names do not change. On a push to `main` the job does nothing.
- **Gate 1, the dogfood pins.** The dogfood files are the examples'
  audit workflows, the examples' Claude Code settings (the guard install
  hint), the Examples workflow and the usage guide. Gate 1's pin part
  passes when every vibe release they name is the candidate and, in each
  audit workflow, the setup action's pinned commit is the commit the
  candidate tag points to. The CI part reads, through `gh`, whether
  `Contract / audit` and `Examples` passed on that commit. Without `gh`,
  or when `gh` cannot reach GitHub, it is UNVERIFIED.
- **Gate 3, the soak.** It passes when the candidate tag is at least 7
  days old and every commit on `main` since it, merge commits aside, is
  allowed. Allowed: the types `fix`, `docs`, `test` and `ci`, and a
  `build` commit that changes only files under the GitHub configuration
  directory. Any other commit fails the gate and is listed. The candidate
  tag's age is the tag's date. This replaces "only fixes and
  documentation" in ADR 0007's gate 3, and the ADR gains an amendment
  that says so.
- **Gates 2 and 4.** Printed as items for the person: the adopter
  upgrade and its verdict, and the release notes' breaking changes. The
  gate 4 item points at `task release:notes`.
- **A PATCH candidate.** For a candidate `vX.Y.Z` with Z > 0, the check
  reports gates 1 and 4 only.
- **The next tag** (ADR 0007's scheme):
  - The latest tag is a preview `vX.Y.0-alpha.N`: the next preview is
    `vX.Y.0-alpha.(N+1)`, and the release the candidate would become is
    `vX.Y.0`.
  - The latest tag is a release `vX.Y.Z`, and a `feat` commit or a
    breaking change landed since: `vX.(Y+1).0-alpha.1`.
  - The latest tag is a release, and only other kinds landed: the PATCH
    `vX.Y.(Z+1)`, which needs no preview.
  - No commit since the latest tag: no new tag.
  - While major is `0` a breaking change goes in the next MINOR, never
    a MAJOR. `v1.0.0` stays a person's decision (ADR 0007, decision 5).
  - Tags are ordered by semver precedence, with the repository's semver
    dependency (ADR 0010).
- **The release notes.** A git-cliff configuration in the repository
  root. It parses Conventional Commits and drops other subjects from the
  notes. It groups commits: breaking changes first with their footers,
  then features, fixes, performance, refactors and build changes. It
  leaves out `docs`, `test`, `ci` and `chore`, as GoReleaser's filters
  do today. A release's notes skip preview tags, so they cover
  everything since the previous release. A preview's notes cover the
  commits since the previous tag. `task release:notes` prints the draft
  for the unreleased commits.
- **The release workflow.** Its first job installs git-cliff, writes the
  notes for the pushed tag and passes them to GoReleaser as the release
  notes. GoReleaser's own changelog section goes. The release snapshot
  workflow runs git-cliff over the unreleased commits on every pull
  request and push to `main`, so a broken configuration fails early.
- **Installing git-cliff.** The install-tools action gains `git-cliff`:
  a pinned release archive, checked against its SHA-256 for each runner
  OS it is used on, as gitleaks is. It is a CI and maintainer tool, not
  a dependency of `vibe` or `vibe-guard`, so it needs no ADR. The usage
  guide names the version for a maintainer's machine.
- **Documentation.** AGENTS.md states the commit convention in one
  short rule. The usage guide's release section describes the three
  tasks and the git-cliff notes. ADR 0007 gains the gate 3 amendment.

## Testing Decisions

- A good test runs the `release` command as a maintainer would and
  asserts its output and exit code. It does not call the package's
  functions one by one.
- **One seam.** The tests build a temporary Git repository with
  `testkit`: commits with chosen subjects, tags with chosen dates, and
  dogfood files with chosen pins. They run the command against it.
  `gh` is replaced through the command's environment: a fake on `PATH`
  for the passing, failing and missing cases.
- **commit-msg.** Valid subjects of every type, with and without scope,
  with `!` and with a `BREAKING CHANGE:` footer; Dependabot's
  `build(deps): bump …`; a merge commit and a `Revert "…"` commit
  (exempt); invalid subjects: an unknown type, a package-name prefix
  (`guard: …`), no description, a scope with a space. A range check
  reports each bad commit of the range.
- **check.** Gate 1: all pins on the candidate; one stale hint; a right
  comment with the wrong SHA; `gh` reporting pass, fail and missing.
  Gate 3: a candidate 6 and 7 days old; commits since it of each
  allowed type; a `build` commit that touches only CI and one that
  changes the Go modules; a `feat` commit. A PATCH candidate reports
  gates 1 and 4 only. Exit codes for each.
- **next.** After a preview; after a release with a `feat`, with a
  breaking change, and with only fixes; with no commit since the latest
  tag; tags whose prerelease numbers order differently as text than as
  numbers (`alpha.9` and `alpha.10`).
- **git-cliff's configuration** is tested by running it in the release
  snapshot workflow, not by a Go test.
- Prior art: `testkit`'s temporary repositories in the guard and audit
  tests, and the CLI tests that run a command in-process and read its
  output.

## Out of Scope

- Tagging, pushing or publishing automatically. The person pushes the
  tag.
- Checking gates 2 and 4 by machine.
- Rewriting the existing history to the convention.
- Changing what counts as a breaking change. ADR 0007's amendment
  defines it.
- The contract's own semver (spec 0051). It is unrelated to the
  version of `vibe`.
- Commit conventions for adopting repositories, or anything in the
  setup skill.
- A `CHANGELOG.md` file in the repository. The notes live on the GitHub
  release.

## Acceptance Criteria

- [ ] A commit with a malformed subject is refused by the commit-msg
      hook and fails CI's commit check on a pull request; merge commits,
      `Revert "…"` commits and Dependabot subjects pass.
- [ ] `task release:notes` prints breaking changes first, and a
      release's notes cover every commit since the previous release,
      previews included.
- [ ] The release workflow publishes the notes git-cliff writes, and
      the release snapshot workflow runs git-cliff on every pull request.
- [ ] git-cliff is installed at a pinned version checked against its
      SHA-256.
- [ ] `task release:check <candidate>` reports gates 1 and 3 as PASS,
      FAIL or UNVERIFIED and gates 2 and 4 as items, and exits non-zero
      only when gate 1 or 3 fails.
- [ ] `task release:next` gives the tags in Implementation Decisions for
      each case in Testing Decisions.
- [ ] The `release` package has its `depguard` rule, and GoReleaser does
      not build the command.
- [ ] ADR 0007 has the gate 3 amendment; AGENTS.md and the usage guide
      describe the convention and the tasks.
- [ ] `task verify` passes and `task audit` says `Verdict: conformant`.

## Further Notes

- From the discussion after the architecture review of 2026-12-27:
  git-cliff was chosen for the notes, and the version suggestion is the
  repository's own because git-cliff and svu do not know ADR 0007's
  preview scheme.
- The current tags are previews up to `v0.16.0-alpha.2`. No release has
  been cut yet, so the first `task release:check` run is on the
  candidate for `v0.16.0` or a later one.
- About 25 of the last 40 commit subjects already match the convention,
  so the change for the people and agents who commit here is small.
