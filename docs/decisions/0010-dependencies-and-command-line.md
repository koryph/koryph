<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0010: Dependencies and the command line: two parsers, the standard library's `flag`, koryph's own completion

**Date:** 2026-12-17 · **Status:** accepted (owner, 2026-12-06, in the
[go structure spec](../../specs/go-structure.md#what-changes-elsewhere)). Behaviour is in that
spec, F12 to F17.

## Context

[0003](0003-project-assets.md) chose Go for one static binary on the standard library, and asked
for this decision to be revisited when the CLI needs more than one dependency or passes about
1,500 lines. Both have happened: koryph takes two modules, a TOML parser and a YAML parser, and its
product code is several times that size. No record said which modules koryph may take, or why
those two.

The command line grew one command at a time: a list of usage lines, a switch, a flag parser of
`koryph stats`' own, no help for one command and no completion
([go structure](../../specs/go-structure.md#problem)).

## Decided by the owner

| Choice                                                                                                                                                                              | Instead of                                       | Why                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The TOML and YAML parsers are koryph's only modules, for its product and its tests                                                                                                  | adding a module when a plan needs one            | `koryph.toml` and a plan's front matter need them and the standard library has neither; it covers the rest: JSON, hashing, embedding, child processes, `log/slog`, `flag`, `testing`.                                                                                                                                                                                                                                                                                                     |
| Another module takes a decision record first, giving its measured size (the lines of the packages koryph would link), its licence and the network packages it imports               | a module added by the plan that uses it          | A module is code koryph ships and its review does not read. The binary links no network client ([engine](../../specs/engine.md) N6), and a module's size counts against koryph's as much as its own code does.                                                                                                                                                                                                                                                                            |
| The standard library's `flag`, behind one command table: each entry holds the name, operands, summary, help, whether its tail is raw, the flags as spelt, and what the command runs | a command-line library (urfave/cli, cobra, kong) | The table gives the list, each command's help, the completion's names and the dispatch, so a command added is in all four. koryph's interface is operands and environment variables, so a library's flag parsing goes unused. The [spike](../../plans/0096-go-code-review-spike.md) measured the libraries at 0.3 to 1.5 MB of binary against 34 KB for the table; cobra links `net` through pflag, and urfave/cli exits 3 and kong 80 on their own, statuses that collide with koryph's. |
| koryph writes its own completion, for bash and zsh: the command names, and a plan's slug where a command takes one, read from `koryph status`                                       | a library's generated completion; no completion  | Completion is the one thing a library would give for free, and what koryph completes is small and known; the script is built from the same table and needs no hidden command.                                                                                                                                                                                                                                                                                                             |

## The modules, measured

Measured on 2026-12-17: the lines of the Go files, tests excluded, of each package of the module
that `go list -deps ./cmd/koryph` names.

| Module                       | Version | Packages linked         | Lines  | Licence            | Network packages imported |
| ---------------------------- | ------- | ----------------------- | ------ | ------------------ | ------------------------- |
| `github.com/BurntSushi/toml` | v1.6.0  | `toml`, `toml/internal` | 4,385  | MIT                | none                      |
| `go.yaml.in/yaml/v3`         | v3.0.6  | `yaml/v3`               | 11,347 | MIT and Apache-2.0 | none                      |

## Consequences

- `go.mod` names these two modules. A plan that adds one names the record that admits it.
- A command is one entry of the table. Its help owns its syntax: operands, flags, environment
  variables and exit statuses; the docs link to `koryph help <command>` in place of repeating it.
- A flag is accepted only as its help spells it, and every command takes `-h`. A word starting
  with `-` before the first operand that is neither is a usage error.
- Completion covers bash and zsh alone, and no operand but a plan's slug.

## Revisit when

- A need comes that the standard library cannot meet at a size koryph can carry: one record per
  module.
- The commands need more flags or levels than one table holds readably.
- Users ask for completion in another shell.
