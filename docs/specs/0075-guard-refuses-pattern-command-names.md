# Spec 0075: `vibe-guard` refuses a file-name pattern as a command name

Status: approved (2026-12-15). Issue #266. Changes what `vibe-guard`
refuses. No contract change: the contract versions, the guard corpus
and every audit rule stay the same.

## Problem Statement

Bash expands an unquoted file-name pattern (`*`, `?`, `[…]`) in any
word, the command name included. `[r]m -rf build` runs `rm -rf build`
when the working directory holds a file named `rm`. An agent can make
that file with an allowed command (`touch rm`) and then run the
pattern. `vibe-guard` reads `[r]m` as a literal program name, which no
rule names, so it allows the call. The same holds under every wrapper
and nested shell the guard reads: `sudo [r]m -rf build`,
`env [r]m …`, `command [r]m …`, `xargs [r]m …`, `bash -c '[r]m …'`,
`eval '[r]m …'`.

`docs/usage.md` lists "glob expansion into flag-like file names" as a
known gap. A pattern in the command name is not listed, and it is the
more direct way past every name-based rule.

`mvdan.cc/sh/v3` v3.15.0 (Dependabot PR #263) widens the gap by one
spelling. v3.14.1 cannot parse a command word that ends in `]`, such as
`r[m]`, so the guard refuses `r[m] -rf build` under `parse-error`.
v3.15.0 parses it, and the guard allows it.

## Solution

A Bash command whose name holds an unquoted file-name pattern is
refused under `dynamic-command`, as a name that holds a variable is:
what runs depends on the files in the working directory, so it is not
known. This holds wherever the guard reads a command name: at the top
level, after a wrapper (`sudo`, `env`, `command`, `time`, `xargs`,
`find -exec`, …) and inside a string parsed again (`bash -c`, `eval`).

Patterns in other words are unchanged. `rm *.tmp` and `ls *.go` stay
allowed. A quoted or escaped name (`'[r]m'`, `\[r\]m`) names a program
literally and stays allowed, and so does the `[` command (`[ -f go.mod ]`).
A script picked by a pattern (`./scripts/*.sh`) is refused: which
script runs depends on the directory too.

The same change moves `mvdan.cc/sh/v3` to v3.15.0, the bump of PR
#263, so that `r[m] -rf build` is refused under `dynamic-command`
rather than by a parse failure, and `main` never runs the new parser
without the fix.

## User Stories

1. As a repository owner, I want `[r]m -rf build` refused, so that an
   agent cannot reach `rm -rf` through a file-name pattern.
2. As a repository owner, I want the refusal to hold after `sudo`,
   `env`, `command`, `xargs`, `find -exec` and inside `bash -c` and
   `eval`, so that a wrapper does not reopen the gap.
3. As a repository owner, I want `r[m] -rf build` to stay refused when
   `mvdan.cc/sh` parses it, so that the parser upgrade (PR #263) does
   not weaken the guard.
4. As an agent, I want `rm notes.txt`, `rm *.tmp` and `ls *.go`
   allowed, so that ordinary file work is not blocked.
5. As an agent, I want `[ -f go.mod ] && …` allowed, so that the `[`
   test command keeps working.
6. As an agent, I want a refusal message that says the command name is
   not known, so that I can run the program by its plain name instead.
7. As a maintainer, I want `docs/usage.md` to say that a pattern in a
   command name is refused and a pattern in an argument is not read,
   so that the gap that remains is a known quantity.

## Implementation Decisions

- **Where the pattern is found.** The Bash word conversion in
  `internal/guardrule` marks a word that holds an unquoted file-name
  pattern. It scans the unquoted literal text of the word, skipping
  backslash-escaped characters:
  - `*` or `?` makes a pattern.
  - `[` makes one only when an unquoted `]` follows it in the same
    word. Bash reads a `[` with no closing `]` literally, so the `[`
    command is not a pattern.
  - Quoted text never makes a pattern.

  The scan errs toward refusing. Bash reads a `]` right after `[` or
  `[!` as a member of the set, so `[]m` is literal to Bash, but the
  guard refuses it. `env -S '[r]m …'` is refused too, though `env -S`
  does not expand patterns: the split words are read as Bash words.

  Extended patterns (`+(…)`, `@(…)`, `!(…)`) already make the word
  Unknown, as the parser gives them their own node.
- **A new word field.** `Word` gains a field that says the word holds
  a file-name pattern. `Literal` and `Unknown` keep their meaning, so
  rules that read arguments see `rm *.tmp` as before. An Unknown
  argument counts as a possible flag (`rm $x build` is refused), so
  marking pattern arguments Unknown would refuse `rm *.tmp`.
- **One decision point.** `Command.Dynamic` reports true when the
  name is not literal or holds a pattern. The guard already refuses a
  dynamic command under `dynamic-command`, and `Name` already returns
  `""` for one. Wrappers and nested shells copy words, the new field
  included, so they need no change.
- **The message.** The `dynamic-command` reason names both causes: the
  command name holds an expansion or a file-name pattern.
- **PowerShell.** Out of scope; its words never set the field.
- **The parser.** `mvdan.cc/sh/v3` moves from v3.14.1 to v3.15.0 in
  the same change (the `go.mod` and `go.sum` lines of PR #263). Once
  `main` carries it, Dependabot closes #263.
- **No contract change.** The guard corpus that contract rules A-02
  and A-03 run is unchanged. `vibe-guard` may refuse more than the
  corpus asks (ADR 0029).

## Testing Decisions

- Tests go through the guard's public seam: the guard-only cases in
  `internal/guard`'s test data, which run each payload through the
  decision and check the decision and rule ID. Prior art: the
  `dynamic: …` cases (`c=rm; $c -rf build`, `eval "$cmd"`).
- Refused under `dynamic-command`:
  - `[r]m -rf build`, `r[m] -rf build`, `r? -rf build`, `r* -rf build`,
    `./scripts/*.sh`
  - `sudo [r]m -rf build`, `env [r]m -rf build`,
    `command [r]m -rf build`, `xargs [r]m -rf`,
    `find . -exec [r]m -rf {} +`
  - `bash -c '[r]m -rf build'`, `eval '[r]m -rf build'`
- Allowed:
  - `rm notes.txt`, `rm *.tmp`, `ls *.go`
  - `[ -f go.mod ] && echo yes`
  - `'[r]m' --version`, `\[r\]m --version`
- The cases are written first and fail before the change. The
  `r[m]` case fails as `parse-error` on v3.14.1 and passes only with
  v3.15.0, which is why the bump is part of this change.

## Out of Scope

- File-name patterns in arguments (`git push --forc[e]` with a file
  named `--force`). They stay a documented gap: refusing them would
  refuse `rm *.tmp`.
- An `eval` argument that expands into code. Bash expands
  `eval echo *` before `eval` parses the result, so a file named
  `x;rm -rf build` becomes a command. `eval echo $x` has the same gap
  on `main` with a variable. Both are listed in `docs/usage.md`'s
  known gaps.
- PowerShell wildcards.
- Adding these cases to the contract's guard corpus. That would change
  what every adopter's guard must refuse: a contract change of its
  own.
- The rest of v3.15.0's parser changes. A differential run (Further
  Notes) found the guard's decisions change only where v3.14.1 failed
  to parse. Each such case is now refused by its rule rather than as
  `parse-error`, apart from the pattern names this spec refuses and
  an unterminated `cat <<EOF`, which is allowed.

## Acceptance Criteria

- [ ] Every "refused" case in Testing Decisions is denied with rule
      `dynamic-command`, and every "allowed" case is allowed.
- [ ] The new cases fail before the change.
- [ ] The `dynamic-command` reason names a file-name pattern as well
      as an expansion.
- [ ] `docs/usage.md` says that a pattern in a command name is refused
      and that patterns in arguments are not read.
- [ ] `task verify` passes and `task audit` says `Verdict: conformant`.

## Further Notes

Found while reviewing PR #263: a differential run of `vibe-guard
explain` built with v3.14.1 and v3.15.0 over 72 commands showed
`r[m] -rf build` move from refused to allowed, and `main` already
allowed `[r]m -rf build`.
