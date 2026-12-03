---
issue: none
spec: specs/engine.md
status: approved
size: 280
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0050: The compute runner in Go

Follows [0049](0049-engine-format-lint.md): `koryph remote` runs a make target on the
committed `HEAD` on a host from the user's pool ([compute](../assets/docs/compute.md);
[spec](../specs/engine.md), Network, AC3, AC7). Nothing is wired in until the cutover.

## Steps

```mermaid
flowchart TD
  R["koryph remote TARGET [HOST] [PLATFORM]"] --> P[pool: ~/.config/koryph/hosts<br/>name, platform, on or off, slots]
  P --> M{an enabled host matches<br/>HOST and PLATFORM?}
  M -- no --> X[refused]
  M -- yes --> S{a free slot<br/>on a matching host?}
  S -- no --> W[wait on the first match's lock,<br/>then read the pool again]
  W --> S
  S -- yes --> J[send a git bundle of HEAD and main;<br/>the host clones it into a job directory,<br/>runs the target in the dev shell,<br/>removes the directory]
  J --> E[the target's exit status]
```

1. **`koryph remote TARGET [HOST|auto] [PLATFORM|any]`** keeps v0.3.0's behaviour: the target
   name is letters, digits, `_`, `.` and `-`; `main` must exist; the pool is read from the
   user's configuration directory; a slot is a file lock under the user's cache directory;
   with every slot busy the job waits and says for which host; the host named `local` runs
   the job on this machine and any other through `ssh`. The job's commands on the host are
   one short `sh` text the binary sends: a host is compute only and has no koryph before the
   clone's dev shell exists.
2. **`koryph hosts`** prints the pool; **`koryph host NAME on|off`** rewrites one line's state
   under a lock, keeping the file's permissions and comments on other lines.
3. **Refusals** keep their wording: a bad target name, no pool file, a bad slot count, no
   enabled host for the host and platform asked, an unknown host or state.
4. **Tests**, the suite's descriptions, with a stub `nix` and `ssh` first on `PATH` and a
   temporary home: host off and on, and the pool showing it; a job on `local` runs the target,
   receives exactly the committed `HEAD`, and runs in a job directory that is removed on
   success and on failure; a failing target fails the job; a bad target name is refused; with
   every slot held the job blocks without running and runs once the slot is released (the test
   holds the lock itself and waits for the job's "waiting" line, never for time); a platform
   selects a host of that platform through `ssh`; a platform with no enabled host is refused.
5. **Measurement.** The record gives the product lines added beside the shell they replace
   (`remote.sh`, `compute.mk`), and the running total.

## Expected size

About 280 lines added: product code about 140, tests about 140.

## Risks

- **File locks differ by platform.** The lock is `flock(2)` on macOS and Linux, the only
  platforms koryph builds for.
- **The host's commands are shell text inside the binary.** It is the minimum a machine
  without koryph can run; it ships as a string, not a script file.
