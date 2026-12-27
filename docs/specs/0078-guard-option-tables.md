# Spec 0078: The baseline guard rules read options through guardrule's tables

Status: proposed (2026-12-27). Issue #271. From the architecture review
of 2026-12-27 (candidate 4). Changes how `vibe-guard` reads the options
of `rm`, `git` and `Remove-Item`. No contract change: the contract
versions, the guard corpus and every audit rule stay the same. Three
`git` spellings change decision, because the guard then reads them as
`git` does: two become allowed and one becomes refused (Implementation
Decisions, "Abbreviated long options that take a value").

## Problem Statement

Spec 0062 decided that "options are read by one module inside
guardrule": a table says how a program reads its options, and one
reader reads every program from its table. The wrappers (`sudo`, `env`,
`xargs`, …), the shells (`bash -c`) and the writers (`tee`, `cp`, …)
use that reader. The baseline rules do not. `internal/guard` has a
second option reader for them, a getopt of its own:

- `rm`, `git reset`, `git clean`, `git push`, `git branch`,
  `git commit`, `git restore` and `git checkout` are read by a POSIX
  scanner that knows only which short options take a value and which
  long options take one, by exact name.
- `git`'s global options (`-C`, `-c`, `--git-dir`, `--config-env`, …)
  are walked twice: once to find the subcommand, once more to find a
  `-c core.hooksPath=…` setting.
- `Remove-Item`'s switches are read by their own PowerShell helper.

Each rule must remember the guard's fail-closed rule for itself. A word
with an unquoted expansion before `--` can be any option, so every
matcher starts with "unknown, or …". That check is written out once per
matcher, eleven times. A new matcher that forgets it fails open, and
nothing but a corpus case notices.

The second reader also differs from the first. It resolves a long
option that takes a value only by its exact name. `git` accepts any
unambiguous prefix (`--messa` for `--message`), so the guard reads the
value as one more word of the command. That makes it refuse two
spellings that `git` reads as harmless, and allow one that it should
refuse (see below). The difference is
small today, but it is the same kind of divergence spec 0062 closed for
the wrappers. It exists only because two readers exist.

To change how the guard reads one `git` option, a maintainer edits the
baseline rules in `internal/guard`, not the option tables in
`internal/guardrule`. To check that a rule fails closed, they read each
matcher.

## Solution

The guardrule option reader reads every baseline rule's program:
`rm`, `git` (its global options, then its subcommand's options) and
`Remove-Item`. Each program has a table. The table says, for each
option, whether it takes a value and the shortest prefix the program
accepts for it. When an option's kind is uncertain, the reader gives
two readings, as spec 0062's reader already does. A word that cannot be
read (an unquoted expansion before `--`) makes the whole invocation
unreadable. Every rule for that program then refuses it. That holds by
construction, and no rule restates it.

The baseline rules keep only predicates over an invocation that has
been read: "is `-r` and `-f` set", "is `--hard` set on `reset`", "does
a global `-c` set `core.hooksPath`", "does an operand name the whole
working tree". The guard refuses the same commands as before, apart
from the three `git` spellings listed in Implementation Decisions,
which it then reads as `git` does.

## User Stories

1. As an agent, I want `rm -rf build`, `rm -r -f build`,
   `rm --recursive --force build` and `rm --rec --forc build` refused as
   today, so that the reader change does not open the guard.
2. As an agent, I want `git reset --hard`, `git reset --ha`,
   `git clean -fd`, `git clean --forc -d`, `git push --force`,
   `git push -f`, `git push origin +main`, `git branch -D x` and
   `git branch --del --forc x` refused as today, so that every
   baseline spelling stays refused.
3. As an agent, I want `git push --force-with-lease` and
   `git branch --format=… -d x` decided as today, so that options that
   only look similar to a refused one stay allowed.
4. As an agent, I want `git commit --no-verify`, `git commit -n`,
   `git commit -nm x` and `git push --no-verify` refused as today, and
   `git commit -mn` (the message "n") and `git push -n` (dry run)
   allowed, so that a short-option cluster is read up to its first
   option that takes a value, as `git` reads it.
5. As an agent, I want `git -c core.hooksPath=/dev/null commit`,
   `git --config-env=core.hooksPath=X commit` and
   `git -c CORE.HOOKSPATH=x push` refused as today, so that a
   configuration setting that skips the hooks is found wherever `git`
   reads it.
6. As an agent, I want `git -C dir reset --hard` and
   `git --git-dir x reset --hard` refused as today, so that a global
   option's value is never taken for the subcommand.
7. As an agent, I want `git $sub --hard` and `git "$sub" …` refused as
   today, so that a subcommand the guard cannot read counts as every
   subcommand.
8. As an agent, I want `rm $flags build` and `git reset $opt` refused
   as today, so that an unquoted expansion before `--` still counts as
   any option.
9. As an agent, I want `rm -- -rf` (a file named `-rf`) allowed as
   today, so that `--` still ends the options.
10. As an agent, I want `git restore --staged .` allowed and
    `git restore .`, `git restore --staged --worktree .` and
    `git checkout -- .` refused, as today, so that the whole-tree rule
    keeps reading the pathspec operands.
11. As an agent, I want `Remove-Item -Recurse -Force x`,
    `Remove-Item -rec -fo x` and `rm -r -fo x` in PowerShell refused as
    today, and `Remove-Item -Recurse -f x` (`-f` is ambiguous with
    `-Filter`) and `Remove-Item -Recurse:$false -Force x` allowed, so
    that PowerShell parameters keep their prefix and value rules.
12. As an agent, I want `git commit --messa --no-verify` allowed,
    because `git` reads `--no-verify` as the message there and runs the
    hooks, so that the guard reads an abbreviated option that takes a
    value as `git` does.
13. As an agent, I want `git clean --exclu -fd` allowed, because `git`
    reads `-fd` as the exclude pattern and, without `-f`, deletes
    nothing, so that the guard refuses what `git` would run and not a
    different reading of the words.
14. As an agent, I want `git restore --sour --staged .` refused,
    because `git` reads `--staged` as the source and so would restore
    the working tree, so that the "only unstages" exception holds only
    when `--staged` is really an option.
15. As a maintainer, I want one option reader in guardrule, so that a
    change to how an option is read is made in one table.
16. As a maintainer, I want the fail-closed rule for unreadable words
    to hold for every rule without being written in each, so that a new
    rule cannot fail open by forgetting it.
17. As a maintainer, I want `git`'s global options read once, so that
    finding the subcommand and finding a `-c` setting cannot disagree.
18. As a maintainer, I want each option's shortest accepted prefix in
    its table, next to whether it takes a value, so that "`--for` is
    ambiguous with `--format`" is a table row and not a number inside a
    matcher.
19. As a maintainer, I want the baseline rules to be predicates over an
    invocation that has been read, so that a rule reads as the property
    it refuses.
20. As a maintainer, I want the guard's test cases and the contract's
    guard corpus to pass unchanged, apart from the three new cases, so that the refactor is proven by the cases it already has.
21. As an adopter, I want the guard corpus and every audit verdict
    unchanged, so that this change needs no contract version.

## Implementation Decisions

- **One reader.** The baseline rules read their programs only through
  guardrule's option reader. The guard's POSIX scanner, its `git`
  subcommand finder, its second walk over `git`'s global options and
  its PowerShell switch helper are deleted. guardrule's interface grows
  by one entry point: read the invocation of a named program (`rm`,
  `git`, `Remove-Item`) from a simple command. The tables stay private
  to guardrule.
- **What an invocation holds.** For `rm` and `Remove-Item`: the options
  and switches set, and the operands. For `git`: the global settings
  given with `-c` or `--config-env` (separate or attached), the
  subcommand, and the subcommand's options and operands, read by that
  subcommand's table. A subcommand without a table is read with no
  options known. No rule asks about such a subcommand.
- **Per-option shortest prefix.** A table entry states whether the
  option takes a value and the shortest prefix the program accepts for
  it. These are the numbers the matchers carry today: `--hard` from 2
  letters, `--force` on `branch` from 4 (`--for` is ambiguous with
  `--format`), `--no-verify` from 7, `--force` on `push` only in full,
  and `-Force` from 2 letters in PowerShell (`-f` is ambiguous with
  `-Filter`). The reader's table-wide prefix setting stays for the
  wrapper and writer tables, which do not change.
- **Two readings when unsure.** A prefix that stands for options that
  disagree on whether they take a value gives two readings, as spec
  0062's reader does. A rule refuses when any reading matches.
- **Unreadable is a property of the invocation.** A word with an
  unquoted expansion (`Word.Unknown`) before `--` makes the invocation
  unreadable. So does a word that is not literal where `git`'s
  subcommand stands. Every rule on that program refuses an unreadable
  invocation. A word that holds only quoted expansions stays one
  operand whose value is not known: it is never an option. The rules
  that read an operand's value (a `+refspec`, a whole-tree pathspec)
  keep counting it as matching, as today. That is a predicate on
  operands, not option reading. The wrapper and writer readings ignore
  the new property, so they do not change.
- **`git`'s global options.** `git` reads its global options by exact
  name, with no abbreviations. The table says so: abbreviations off,
  and `-C`, `-c`, `--git-dir`, `--work-tree`, `--namespace`,
  `--super-prefix` and `--config-env` take a value. Today's reading of
  these words does not change.
- **Short-option clusters.** A cluster is read up to its first option
  that takes a value. That option takes the rest of the word, or else
  the next word. This is what the reader and the matchers already do,
  so `git commit -nm x` skips the hooks and `git commit -mn` does not.
- **Abbreviated long options that take a value.** The reader resolves
  an abbreviation of a long option that takes a value and gives it the
  next word, as `git`'s option parser does. The guard's scanner matches
  such options by exact name only. So today an abbreviation leaves the
  value in the command as another word. In almost every rule that word
  can only make the rule match. Three spellings change:
  - `git commit --messa --no-verify` becomes allowed. The message is
    `--no-verify`, and the hooks run.
  - `git clean --exclu -fd` becomes allowed. The exclude pattern is
    `-fd`. Without `-f`, `git clean` deletes nothing
    (`clean.requireForce`).
  - `git restore --sour --staged .` becomes refused. The whole-tree
    rule lets `git restore --staged` through because it only unstages,
    so here the extra word stopped a match. `git` reads `--staged` as
    the source, so the command would restore the working tree. Today
    `git` stops on it, because no revision name begins with `-`. The
    guard should not depend on that.

  No case in the guard's test cases or the contract's guard corpus
  uses an abbreviated long option that takes a value. The corpus's
  abbreviated spellings (`git clean --forc -d`,
  `git branch --del --forc`) abbreviate options that take none. None
  of them changes.
- **PowerShell.** `Remove-Item`'s table lists `-Recurse` (switch, from
  1 letter) and `-Force` (switch, from 2 letters). It reads a switch
  given `:$false`, `:0` or `:$null` as off, as today. The PowerShell
  `rm` alias is still read both as `Remove-Item` and as `rm`, in that
  order.
- **Rule order and IDs.** The command rules, their order, their IDs,
  their reasons and the PowerShell reordering stay as they are.
- **Where things stay.** `LEFTHOOK=0` and `HUSKY=0` are environment
  assignments, not options; the skip-hooks rule keeps reading them as
  it does. The whole-tree pathspec reading stays a predicate in the
  guard.

## Testing Decisions

- A good test feeds a command through the guard's public seam and
  checks the decision and the rule ID. It never calls a matcher or the
  reader's internals. Prior art: the 171 cases in the guard's test
  data, which run each payload through `guard.Main` in process, and
  the contract's guard corpus, which the guard's tests also run.
- Every existing guard case and corpus case passes unchanged. That is
  the refactor's oracle.
- New guard-only cases, written first:
  - Allowed: `git commit --messa --no-verify`,
    `git clean --exclu -fd`. Refused under `git-discard-worktree`:
    `git restore --sour --staged .`. All three fail before the change.
  - Refused, already refused today, now pinned:
    `git commit --messa x --no-verify`, `git clean --exclu x -fd`,
    `git -C dir reset --ha`, `git --config-env=core.hooksPath=X push`,
    `git $sub --hard`, `rm $flags build`, `Remove-Item -rec -fo x`.
    Each pins a path through the new reader that no current case
    covers.
- guardrule's option-reader tests gain rows for the new tables:
  per-option shortest prefix, `git`'s exact global options, an
  unreadable invocation, and two readings for an ambiguous prefix.
  Prior art: guardrule's wrapper and writer table tests.
- The canary in `docs/usage.md` is run once against the rebuilt guard.

## Out of Scope

- Adding cases to the contract's guard corpus. That changes what every
  adopter's guard must refuse, a contract change of its own.
- New refused spellings or new rules. Only the reading moves.
- The wrapper, shell and writer tables. They already use the reader.
- File-name patterns in arguments (spec 0075's known gap).
- The self-unlock rule (`vibe unlock`, words naming the marker). Spec
  0079 covers the marker.
- Reading `git` subcommands that no baseline rule asks about.

## Acceptance Criteria

- [ ] The guard has no option reader of its own: the baseline rules
      read `rm`, `git` and `Remove-Item` only through guardrule.
- [ ] No baseline rule tests for unreadable words itself. An unreadable
      invocation is refused for every rule on that program.
- [ ] `git`'s global options are read once, and the skip-hooks rule
      finds `-c` and `--config-env` settings from that reading.
- [ ] Each option's shortest accepted prefix is a table entry.
- [ ] Every existing guard case and guard corpus case passes unchanged.
- [ ] `git commit --messa --no-verify` and `git clean --exclu -fd` are
      allowed, `git restore --sour --staged .` is refused, and the
      newly pinned refused cases are refused with their current rule
      IDs.
- [ ] `docs/usage.md`'s canary passes against the rebuilt guard.
- [ ] `task verify` passes and `task audit` says `Verdict: conformant`.

## Further Notes

- The review expected that closing the exact-name gap would refuse
  more spellings. Checked against the code, it mostly refuses fewer.
  The old reading leaves an option's value among the words, and an
  extra word usually makes a rule match. The exception is the
  `restore --staged` carve-out, where it stops one. Approving this spec
  approves allowing the two spellings and refusing the one. The
  alternative is to keep exact-name matching for these tables, which
  would be a second rule inside the one reader.
- Spec 0062 (wrappers and shells) and spec 0058 (writers) moved the
  other option readers into guardrule. This spec moves the last one.
