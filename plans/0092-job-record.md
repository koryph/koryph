---
issue: none
spec: specs/orca.md
status: draft
size: 70
files:
  - internal/engine/*
  - assets/koryph.mk
  - docs/user/jobs.md
  - docs/user/README.md
  - README.md
  - specs/orca.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0092: koryph job records a command's exit status and output

A supervisor that runs a plan's `verify:` command or a `koryph remote` build in an Orca terminal
learns nothing from Orca: its exit code was always 0 and its output was gone once the command
ended (observed). Without Orca the same command's result lives only in the supervisor's own
context. `koryph job` runs one command line and keeps its result where the supervisor reads it,
with or without Orca ([spec](../specs/orca.md), UC5, F2, F11, F12, AC6 to AC8).

```mermaid
flowchart TD
  S[supervisor] -->|Orca terminal, or its own shell| J[koryph job NAME LINE]
  J --> R{NAME running?}
  R -- yes --> X[refused]
  R -- no --> W[record: line, commit, started]
  W --> C[sh -c LINE in the current directory,<br/>output shown and kept]
  C --> E[record: exit status]
  E --> Q[koryph job exits with that status]
  L[koryph job] --> T[each record: running, exit status,<br/>or not finished]
```

## Steps

1. **`koryph job NAME LINE...`**: NAME is one word of letters, digits, `.`, `_` and `-`. The
   rest of the arguments, joined with spaces, is the line. It runs `sh -c LINE` in the current
   directory, with the environment `koryph merge` gives a `verify:` line, its output going to
   the terminal and to the record as it comes, and exits with the line's exit status.
2. **The record** of NAME is a directory under the clone's common git directory,
   `koryph/jobs/NAME/`, so every worktree of the clone shares it and git tracks none of it:
   `line`, `commit` (the `HEAD` it ran at, or none), `output`, and `status`, written once the
   line has ended. A record holds `pid` while it runs.
3. **Running and finished**: NAME is running while its `pid` names a live process and it has
   no `status`; then a second `koryph job NAME` is refused, naming it. A finished NAME, or one
   whose process is gone, is replaced: its record is removed before the line starts.
4. **`koryph job`** alone lists every record, one line each: the name, the commit, then
   `running`, `exit N`, or `not finished` (no `status` and no live process). It changes
   nothing.
5. **Without Orca**: nothing in it reads or calls Orca.
6. **Make**: `make job N=<name> L='<line>'` runs it, as other workflow steps are run.
7. **The pages**: `docs/user/jobs.md` (what a job records, where, how to run one in an Orca
   terminal and wait for it, that a missing `status` is never a pass) and its line in
   `docs/user/README.md`; `README.md`'s Orca sentence names the decision and the spec in place
   of the spike.
8. **The spec**: the `(unconfirmed)` mark of F12 goes (the name, the arguments and the place
   are this plan's); tick AC6 to AC8.
9. **Tests**:
   - a line that prints and exits 7 makes `koryph job` exit 7, and the record holds the line,
     the commit, that output and 7; the same for 0;
   - output written before a long sleep is in the record while the job runs, and `koryph job`
     lists it `running`;
   - a job whose process is killed before the line ends has no `status` and is listed
     `not finished`; a second job of that name then runs and replaces it;
   - a job of a running name is refused and changes its record in nothing;
   - the record is the same seen from a linked worktree, and `git status` there and in the
     clone is clean;
   - with `PATH` holding no `orca`, every case above passes;
   - a NAME with `/` or a space is refused.

## Why koryph, not Orca

Orca shows a command and signals its end, and reports neither its exit status nor its output
(observed in both runs). `koryph remote` returns its result only to its caller and runs only
make targets on hosts. A shell wrapper typed by an agent is what the spike used; the engine
ships no shell.

## Expected size

About 70 added lines of product code: the run and its record (35), the running test and the
refusal (15), the list (15), dispatch and the make target (5).

## Risks

- **A job's record outlives the job**: records are removed only when their name is reused.
- **The record is the job's own claim** about the line it ran; a verify result for a merge is
  still the one `koryph merge` runs itself.
- **Output is kept whole**: a command that prints without end fills the record as it fills
  the terminal.
- **This repository runs the pinned release**, so its own supervisor gets `koryph job` only
  after the next release.
