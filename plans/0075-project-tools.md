---
issue: none
spec: specs/engine.md
status: approved
size: 70
files:
  - internal/engine/*
  - koryph.toml
  - Makefile
  - assets/koryph.mk
  - assets/docs/workflow.md
  - docs/user/config.md
  - docs/dev/testing.md
verify:
  - make lint
  - make test
  - test -z "$(golines -m 120 -t 1 --base-formatter gofmt -l internal cmd)"
  - go vet ./...
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0075: a project plugs in its own tools

A project can name its own formatters and nothing else: a linter, a type checker or an SDK's
tool has no place in `koryph.toml`, so it runs only where the project uses make
([spec](../specs/engine.md), F24, UC14, AC27).

## Steps

```mermaid
flowchart LR
  T["[[tool]] entry:<br/>name, check,<br/>glob?, write?, commit?"] --> L[koryph lint:<br/>every check]
  T -->|has write| F[koryph fmt:<br/>the write command]
  T -->|commit = true,<br/>needs a glob| C[commit guard:<br/>check on the staged files]
  L & C -->|check fails, or the<br/>command is not on PATH| R[refused,<br/>naming the tool]
```

1. **Settings.** `[[tool]]` entries replace `[[format]]`, which becomes an unknown key. An
   entry holds `name` and `check` (a list), and optionally `glob` (`*` and `?` only),
   `write` (a list) and `commit` (true or false, default false). Refused, naming the entry:
   no `name` or no `check`; two entries with one name; a glob with brackets; `commit = true`
   without a glob, because the commit guard holds only the staged files.
2. **What a tool covers.** With a glob, the matching project files are appended to the
   command, and the tool is skipped when none match. Without one, the command runs once, as
   written, at the top of the project. Every tool whose glob matches a file gets it: a
   file can have a formatter and a linter. The built-in formatters keep their own files
   and their place in the commit guard. Files under `.koryph/` go to no tool.
3. **Where a tool runs.** `koryph lint` runs every entry's `check`, in the order written.
   `koryph fmt` runs each `write`; with paths given, only on those of them the glob matches,
   and a tool without a glob is left out. The commit guard runs the `check` of each entry
   with `commit = true` on the staged files its glob matches.
4. **Refusals.** A failing `check` is refused, naming the tool: the next step is
   `koryph fmt` when the entry has a `write`, and otherwise to fix what the tool reports. A
   command not on `PATH` is refused, naming the tool, with entering the dev shell as the
   next step.
5. **This repository.** `koryph.toml`: the `golines` entry becomes a `[[tool]]` with
   `commit = true`, and `go vet ./...` becomes a `[[tool]]` without a glob. `Makefile`: the
   `lint` target loses its `go vet` line.
6. **Pages.** `docs/user/config.md`: the settings row, the section on tools (replacing
   Formatters) and its example, with a linter. `assets/docs/workflow.md`: the guard-rails
   rows that name the format check. `assets/koryph.mk`: the `fmt` and `lint` help texts say
   what the targets now run. `docs/dev/testing.md`: where this repository's tools are set.
7. **Tests**: a tool with a glob gets only the matching files and is skipped with none; a
   tool without a glob runs once with no file appended; two tools take one file; `lint`
   runs a check-only tool and `fmt` does not; `fmt` with paths leaves out a tool without a
   glob; the commit guard runs a `commit = true` tool on the staged content and not one
   without it; each refusal of step 1 and step 4, with its text; `koryph doctor` reports a
   `[[format]]` entry as an unknown key.
8. **Tests changed**, each because `[[format]]` is gone. In `TestFormat` the three cases
   named "a \[[format]\] ..." are rewritten for `[[tool]]`: the hook refusing an unformatted
   file of an entry's glob keeps its assertion with `commit = true`; "a \[[format]\] entry
   without write is refused" is removed, because `write` is now optional, and replaced by
   the refusal of an entry without `check`; the bracket and list cases keep their
   assertions. The settings other cases write use `[[tool]]`.

## Expected size

About 70 lines of product code added: the entry and its checks, the loop over tools, the
two refusals and this repository's settings. The count is a hand estimate raised by
two thirds, because the last three estimates of this kind ran low.

## Risks

- **Settings are read from the main branch**, so until the merge this branch's `make lint`
  runs neither `golines` nor `go vet`: the third and fourth `verify:` commands run them
  directly.
- **A slow tool slows `koryph lint`** and, when set to, each commit. The project chooses.
- **A tool's own exit status is all koryph reads**: it does not parse a tool's output.
