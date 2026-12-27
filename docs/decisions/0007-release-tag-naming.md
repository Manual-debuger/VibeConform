# ADR 0007: Release Tag Naming

## Status

Accepted. Not implemented by `vibe` — `.github/workflows/release.yml` and
`.goreleaser.yaml` are hand-maintained, by the non-goal recorded in
`docs/specs/0013-dogfood-self-management.md`. This document is the policy
that governs what a human types when cutting a tag; nothing enforces it in
code. Since spec 0081, this repository's `task release:next` suggests the
next tag by this scheme and `task release:check` checks gates 1 and 3 of
the release gate, but the person still picks and pushes the tag.

## Context

`release.yml` triggers GoReleaser on any tag matching `v*`, and
`.goreleaser.yaml` templates `{{ .Version }}` from that tag with no
`release.prerelease` override, so GoReleaser falls back to its default:
auto-detect a prerelease from the semver string. No versioning scheme had
been decided before the first tag — nothing tied a tag to the project's
milestone numbering (M1, M2, …) or to the "pre-alpha" status
`README.md`'s banner already declares.

## Decision

Tags are plain semver with a `v` prefix: `vMAJOR.MINOR.PATCH[-PRERELEASE]`.

- **Major stays `0`** for as long as `README.md`'s status banner says
  pre-alpha/pre-beta — semver's "anything may change" phase, matching
  reality: `production/v1`'s content (Go version, action pins, rule sets)
  is still fixed-and-young, not a compatibility promise.
- **A preview/snapshot cut** — one that exists to be tried, not to be
  depended on — gets a prerelease suffix: `-alpha.N` today, moving to
  `-beta.N` or `-rc.N` only once there's a real stability signal to make.
  `N` increments per preview; it does not reset or reuse.
- **Milestone numbers and version numbers are deliberately not coupled.**
  `M1`, `M2`, … track scope (what `docs/plans/000N-mN-milestone.md`
  covers); the tag tracks *when a preview was cut* and *how stable it is*.
  Cutting `v0.1.0-alpha.2` after M3 lands is fine — it does not imply
  `v0.1.0-alpha.2` == "M3 complete".
- The first tag is `v0.1.0-alpha.1`.

The practical effect of the `-alpha.N`/`-beta.N`/`-rc.N` suffix: GoReleaser
reads it as a semver prerelease and marks the resulting GitHub Release
"Pre-release", which keeps it out of "Latest release" on the repository's
Releases page. That distinction is what a preview tag is for — the
combination with `release.draft: true` (a human publishes explicitly) means
a snapshot never gets mistaken for a real, supported cut.

## Consequences

- Nothing validates a pushed tag against this scheme. A typo'd tag
  (`v1.O.0`, `V0.1.0`) still matches `release.yml`'s `v*` trigger and still
  runs GoReleaser; whether it *builds a sensible version string* is on the
  human pushing it, not on CI.
- The first stable `v1.0.0` is a real decision to make later — this ADR
  only commits to how previews are named until then, not to when major `0`
  ends.
- Tag protection (a ruleset on `v*`, see the repository's Settings → Rules)
  guards these tags from force-push/deletion once pushed, but does nothing
  to enforce the naming convention itself — that stays a documented
  agreement, not a checked one.

## Amendment (2026-10-19, spec 0054)

Releases are no longer drafts. `.goreleaser.yaml` drops `release.draft:
true`, so a tag push publishes the release without a manual step, with
`vibe` and `vibe-guard` archives, `checksums.txt` and GitHub artifact
attestations. `release.prerelease: auto` stays. The pre-release suffix
alone now keeps a preview out of "Latest release": an `-alpha.N`,
`-beta.N` or `-rc.N` tag is marked "Pre-release", and nothing else is.
The Decision's reliance on the draft step ("a human publishes explicitly")
no longer holds. Because a tag push now publishes, the person who pushes
a tag decides the release, so ask before each tag push.

GoReleaser now stamps the version from `{{ .Tag }}` instead of
`{{ .Version }}`, so the binaries print the tag with its leading `v`, as
`go install …@<tag>` builds do.

## Amendment (2026-11-30): the end of the alpha

Status: accepted (2026-11-30, PR #259). `v0.16.0-alpha.1` is the first
candidate it applies to.

### Context

Every tag from `v0.1.0-alpha.1` to `v0.15.0-alpha.1` is a pre-release.
The Decision says a tag moves off `-alpha.N` "only once there's a real
stability signal", but it does not say what that signal is. Nobody can
tell when a cut stops being an alpha. Between 2026-10-19 and 2026-11-30
the contract went from 1.0.0 to 2.1.0, with one MAJOR, and the only
pilot in a real team repository ran on 1.0.0.

### Decision

1. **Two kinds of tag while major is `0`.**
   - `vX.Y.0-alpha.N` is a preview. Anything can change.
   - `vX.Y.Z` with no suffix is a release. GitHub shows it as "Latest
     release", and `go install …@latest` resolves to it.

   This repository does not use `-beta.N`. A 0.x release is the beta.
   `-rc.N` is not used either: the candidate for a release is its last
   `-alpha.N`.
2. **What a release promises.** The contract keeps its own semver
   (spec 0051, "Versioning"). The promises below are about `vibe` and
   `vibe-guard`:
   - A PATCH release (`vX.Y.Z`, Z > 0) has no breaking change.
   - A breaking change goes in the next MINOR (`vX.(Y+1).0`), and its
     release notes name each break and how to move past it. A breaking
     change is one that makes a `vibe.yaml`, a CLI call, an exit code,
     a field of the JSON report or a setup action input that worked
     with the previous release fail or mean something else, or that
     drops a contract MAJOR the previous release supported.
   - A contract MAJOR, such as issue #50, can ship in a 0.x MINOR.
3. **The gate for a release.** A `vX.Y.0` tag goes on the commit of a
   candidate `vX.Y.0-alpha.N` only when all of these hold:
   1. **Dogfood.** This repository and `examples/` pin the candidate,
      and `Contract / audit` and `Examples` pass with it.
   2. **An adopter.** At least one repository outside this one is
      upgraded to the candidate with the setup skill's upgrade flow.
      Its CI runs `vibe audit` with the candidate, and the verdict is
      conformant. Each finding is classified as in the contract v1
      pilot report (contract change, skill change or no change), and
      no contract change is still open.
   3. **Soak.** The candidate was published at least 7 days before.
      In that time, only fixes and documentation landed on `main`. A
      change of any other kind needs a new candidate.
   4. **Release notes.** They name every breaking change since the
      previous release, or say that there is none.

   A PATCH release needs only gate 1 and gate 4.
4. **The banner.** `README.md` says "alpha" until the first release,
   then "beta" until `v1.0.0`. This replaces "pre-alpha/pre-beta" in the
   Decision: major stays `0` while the banner says alpha or beta.
5. **`v1.0.0` is still a later decision.** A known contract MAJOR that
   has not shipped, such as issue #50, is one reason to wait for it.

### Consequences

- Nothing checks the gate. It is a list that the person who pushes the
  tag works through, as the rest of this ADR is.
- After the first release, `go install …@latest` gets the latest release
  and not a newer `-alpha.N`. A person who wants a preview names its
  tag.
- An adopter who pins a release can take a PATCH without reading the
  release notes. A MINOR still asks them to read the notes.
- The adopter gate needs a repository whose owner agrees to upgrade
  before each release. Without one, no release can be cut.

## Amendment (2026-12-27, spec 0081): what the soak allows

Status: accepted (2026-12-27, spec 0081, issue #275).

### Context

Gate 3 of the amendment of 2026-11-30 allows "only fixes and
documentation" on `main` during the soak. Dependabot opens weekly
`build(deps)` pull requests, and most of them bump a GitHub Action.
Read literally, each such bump needs a new candidate, so the soak
restarts every week and no release can be cut.

### Decision

1. **What the soak allows.** During the soak, a commit on `main`,
   merge commits aside, may be of the type `fix`, `docs`, `test` or
   `ci`, or a `build` commit that changes only files under `.github/`.
   Any other commit, such as a `feat`, a `refactor` or a `build` commit
   that changes the Go modules, needs a new candidate. This replaces
   "only fixes and documentation" in gate 3. The types are those of the
   commit convention that spec 0081 introduces (AGENTS.md).
2. **The candidate's age** is the date of its tag: the tagger's date for
   an annotated tag, the commit's for a lightweight one.

### Consequences

- `task release:check -- <candidate>` checks gate 3, and gate 1 except
  that its CI part needs `gh`. The amendment of 2026-11-30 says "Nothing
  checks the gate"; for gates 1 and 3 that no longer holds. Gates 2 and
  4 are still the person's, and the check prints them as items to
  confirm.
- A commit whose subject does not follow the convention, which only the
  history before spec 0081 has, is not allowed during a soak.
- The commit that moves the dogfood pins to the candidate lands during
  the soak, so it takes a type the soak allows, such as `ci`.
