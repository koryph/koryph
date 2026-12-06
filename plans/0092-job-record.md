---
issue: none
spec: specs/orca.md
status: approved
size: 110
files:
  - internal/engine/*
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
  J --> R{lock on NAME free?}
  R -- no --> X[refused]
  R -- yes --> W[record: line, commit]
  W --> C[sh -c LINE in the current directory,<br/>output shown and kept]
  C --> E[record: exit status,<br/>only if the line ended by itself]
  E --> Q[koryph job exits with that status]
  L[koryph job] --> T[each record: running, exit status,<br/>or not finished]
```

## Steps

1. **`koryph job NAME LINE...`**: NAME is one word of letters, digits, `.`, `_` and `-` that
   is not `.` or `..`. The rest of the arguments, joined with spaces, is the line. It runs
   `sh -c LINE` in the current directory, in a process group of its own, with the environment
   `koryph merge` gives a `verify:` line (one function, shared with the merge). The line's
   standard output and error are one stream, written to the terminal and to the record as it
   comes. `koryph job` exits with the line's exit status.
2. **The record** of NAME is the directory `koryph/jobs/NAME/` under the clone's common git
   directory, so every worktree of the clone shares it and git tracks none of it: `line`,
   `commit` (the `HEAD` it ran at, or none), `output`, and `status`, written only after the
   line has ended by itself.
3. **One job of a name at a time**: `koryph job NAME` takes a lock on
   `koryph/job-locks/NAME`, apart from the records, that it holds until it exits, and is refused, naming the job, when
   another process holds it. Holding the lock, it removes the old record and writes the new
   one. The lock ends with the process, so no process id is kept.
4. **Stopped**: when `koryph job` receives an interrupt, a termination or a hang-up (closing
   its terminal), it passes the signal to the line's process group, waits for the line to
   end, writes no `status`, and exits with 128 plus the signal's number.
5. **`koryph job`** alone lists every record, one line each: the name, the commit, then
   `running` (its lock is held), `exit N`, or `not finished` (no `status`, lock free). It
   changes nothing.
6. **Without Orca**: nothing in it reads or calls Orca.
7. **The pages**: `docs/user/jobs.md` (what a job records, where, how to run one in an Orca
   terminal and wait for it, that a missing `status` is never a pass) and its line in
   `docs/user/README.md`; `README.md`'s Orca sentence names the decision and the spec in place
   of the spike.
8. **The spec**: tick AC6 to AC8.
9. **Tests**, each line made to wait on a file the test creates, never on time:
   - a line that prints and exits 7 makes `koryph job` exit 7, and the record holds the line,
     the commit, that output and 7; the same for 0, and a second job of that name after it
     replaces the record;
   - output on standard output and standard error in turn is kept in that order;
   - while a line waits, its output so far is in the record, `koryph job` lists it `running`,
     and a second job of that name is refused and changes nothing;
   - a termination sent to `koryph job` while its line waits ends the line's process too,
     leaves no `status`, makes it exit 143 and list `not finished`; a job of that name then
     runs;
   - the record is the same seen from a linked worktree, and `git status` there and in the
     clone is clean;
   - with `PATH` holding no `orca`, the first case passes;
   - a NAME of `.`, `..`, or one with `/` or a space is refused; jobs named `build` and
     `build.lock` run side by side.

## Why koryph, not Orca

Orca shows a command and signals its end, and reports neither its exit status nor its output
(observed in both runs). `koryph remote` returns its result only to its caller and runs only
make targets on hosts. A shell wrapper typed by an agent is what the spike used; the engine
ships no shell.

## Expected size

About 110 added lines of product code: the run, its stream and its record (40), the lock and
the refusal (20), the signals (25), the list (15), the shared environment and dispatch (10).

## Risks

- **A job's record outlives the job**: records are removed only when their name is reused.
- **The record is the job's own claim** about the line it ran; a verify result for a merge is
  still the one `koryph merge` runs itself.
- **Output is kept whole**: a command that prints without end fills the record as it fills
  the terminal.
- **This repository runs the pinned release**, so its own supervisor gets `koryph job` only
  after the next release.
