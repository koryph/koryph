<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Recorded jobs

`koryph job` runs one command line and keeps its exit status and output where a supervisor reads
them, with or without Orca ([spec](../../specs/orca.md), UC5).

## Running one

`koryph job` (`koryph help job`) runs its line with `sh -c` in the current directory, with the
environment `koryph merge` gives a `verify:` line. Standard output and standard error are one
stream, shown and recorded as they come.

NAME, the job's name, is letters, digits, `.`, `_` and `-`, other than `.` and `..`. While a job
of that name runs, another is refused; once it has ended, the next one replaces its record.

An interrupt, a termination or a hang-up (its terminal closing) is passed to the line's process
group. `koryph job` waits for the line to end and records no exit status.

## The record

A job's record is the directory `koryph/jobs/NAME/` in the clone's common git directory
(`git rev-parse --git-common-dir`), so every worktree of the clone sees the same records and git
tracks none of them. A record stays until a job of the same name replaces it.

| File     | Holds                                                                                                  |
| -------- | ------------------------------------------------------------------------------------------------------ |
| `line`   | The command line                                                                                       |
| `commit` | The `HEAD` it ran at, or `none`                                                                        |
| `output` | Standard output and standard error, in the order they came                                             |
| `status` | The exit status, written only when the line has ended by itself and the rest of the record was written |

**A record without `status` is never a pass**: a running job has none yet, and none is ever
written when the job is stopped, `koryph job` is killed before the command ends, a signal ends
the line's shell, or a write of the record fails.

`koryph job` alone lists every record, one line each: the name, the commit, then `running`,
`exit N` or `not finished`. It changes nothing. A job is `running` while its process holds the
lock `koryph/job-locks/NAME` beside the records; the lock ends with that process.

## In an Orca terminal

Orca reports exit status 0 for every terminal and keeps no output once it exits, so its exit is
only the signal: the result is the record. Its terminals run the login shell, without the dev
shell.

```mermaid
flowchart LR
  S[supervisor] -->|orca terminal create| T["Orca terminal:<br/>koryph job NAME LINE"]
  T -->|writes| R["record:<br/>koryph/jobs/NAME/"]
  S -->|orca terminal wait --for exit| T
  S -->|then reads| R
```

```sh
orca terminal create --worktree "$WT" --title NAME \
  --command 'exec nix develop --command koryph job NAME make test' --json
orca terminal wait --terminal "$HANDLE" --for exit --timeout-ms "$MS" --json
koryph job
```

Without `exec` the terminal's shell never exits, so nothing signals the job's end. Closing the
terminal (`orca terminal close`) stops the job.

Without Orca, run the same `koryph job` line in your own shell; nothing in it reads or calls Orca.
