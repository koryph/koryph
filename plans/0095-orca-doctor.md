---
issue: none
spec: specs/orca.md
status: draft
size: 200
files:
  - internal/engine/*
  - flake.nix
  - docs/user/config.md
  - docs/user/troubleshooting.md
  - specs/engine.md
  - specs/orca.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0095: koryph doctor reports on a person's Orca

A new Orca install starts its own agents with full access, Orca releases about daily, and no
command of Orca's prints its settings. Nothing tells a contributor whether their Orca is a
version koryph works with, or whether a harness on their machine runs without its permission
prompts. With `orca.enabled` on in the user's settings `koryph doctor` says so; with it off, the
default, it prints and runs nothing of Orca's ([spec](../specs/orca.md), UC1, UC2, F2, F15 to
F17, AC1 to AC5, AC14).

```mermaid
flowchart TD
  D["koryph doctor"] --> E{"orca.enabled in the<br/>user's settings?"}
  E -- no --> N["no line for Orca;<br/>orca, sqlite3 and ps are not run"]
  E -- yes --> S["orca status --json"]
  S --> V["orca: the version against the<br/>built-in range, the runtime's state"]
  E -- yes --> Q["sqlite3 -readonly:<br/>the settings row"]
  Q --> P["orca:settings: the six keys"]
  E -- yes --> X["ps"]
  X --> B["orca:processes: a harness<br/>carrying a bypass flag"]
  S -- ready --> L["orca repo list --json"]
  L --> C["orca:clone: listed, and worktrees<br/>made by git shown"]
  S -- not ready --> K["orca:clone: skip"]
```

## Steps

"Observed" is what `orca` and `sqlite3` printed on Orca 1.4.291 on macOS on 2026-12-06, read
with no write; the spec states the rest.

01. **The setting**: the user's settings (`settings` in `roles.go`) gain the table `[orca]`
    with one key, `enabled`, a boolean that is false when absent. It holds whether or not the
    user lists a harness. Every other key under `[orca]` is refused as an unread key is today.
02. **The range**: `internal/engine/orca-versions.toml`, embedded in the engine, holds
    `minimum = "1.4.291"` and, once a recorded run has passed on a higher version, `maximum`;
    this plan states none. One function takes that file's text and a version and gives the
    line (`<version>, works with <minimum> and up`, or `<minimum> to <maximum>`), `FAIL` below
    the minimum and a warning above the maximum. It compares with `compareVersions`.
03. **The checks** are in `internal/engine/orca.go`. `doctor` appends them in one place, after
    `harness:claude`, only when the setting is on; each is a `check` as the others are and ends
    with `finding`, `warned` or `skipped`.
04. **`orca`** runs `orca status --json` and reads `result.runtime.appVersion` and
    `result.runtime.state` (observed). Its line is step 2's, then the state.
    - `FAIL` when `orca` is not on `PATH`: the next step is to install Orca and launch it once,
      or to turn `orca.enabled` off in the settings file, which it names.
    - `FAIL` when the command fails, prints no such JSON, or the state is not `ready`: the next
      step is to start Orca.
    - `FAIL` when the version is not a version or is below the minimum; a warning above the
      maximum.
05. **`orca:settings`** runs
    `sqlite3 -readonly <database> "select payload from profile_state_documents where domain = 'settings'"`.
    The database is `Orca/profiles/local-default/profile-state.db` under the user's
    configuration directory as `os.UserConfigDir` gives it; `payload` is JSON text (observed).
    - Its line holds the six keys of F15 with their values, the overrides sorted by agent, in
      every outcome that read the document, and no other part of it.
    - `FAIL` when `sqlite3` is not on `PATH` or fails, prints nothing or prints no JSON object,
      when `agentPermissionDefault` or `agentPermissionOverrides` is missing, when the default
      is `full-access`, and for each of `claude`, `codex` and `grok` an override sets to it,
      naming the agent.
    - A warning for each other agent at `full-access`, and for each of `telemetry.optedIn`,
      `automaticUpdates` and `artifactSharingEnabled` that is true or missing.
06. **`orca:processes`** runs `ps -A -ww -o pid= -o args=`. A process counts when the base name
    of its command is `claude`, `codex` or `grok` and its arguments hold a bypass flag as words
    of their own: `--dangerously-skip-permissions`, `--dangerously-bypass-approvals-and-sandbox`,
    or `--permission-mode` followed by `bypassPermissions`. `FAIL`, naming each such process by
    its id, harness and flag and never by its other arguments, and when `ps` fails.
07. **`orca:clone`** is `skip` unless step 4 read `ready`. It runs `orca repo list --json` and
    looks for the primary checkout's path, which one function now gives to it and to the
    `primary` check, among `result.repos[].path` (observed).
    - A warning naming `orca repo add --path <clone> --json` when the clone is not listed, or
      the list cannot be read.
    - A warning naming `orca repo set --repo id:<id> --external-worktree-visibility show` when
      the clone's `externalWorktreeVisibility` is anything but `show` (observed: `hide`; the
      command is read, not run).
08. **The package**: `tools` in `flake.nix` gains `pkgs.sqlite`, so the binary's `PATH` and the
    dev shell carry `sqlite3`.
09. **The pages**: `docs/user/troubleshooting.md` gains the four checks' rows and the sentence
    that with Orca on doctor runs `orca`, `sqlite3` and `ps` on this machine and still only
    reads; `docs/user/config.md` gains `[orca]` `enabled` under the user's settings.
10. **The specs**: `specs/engine.md` UC9 and F11 take what the Orca spec's "What changes
    elsewhere" gives them of this step: doctor's lines for Orca and the commands they run, and
    `orca.enabled`. `specs/orca.md`: tick AC1 to AC5 and AC14.
11. **Tests**, in a doctored clone with the user's home and configuration directory beside
    it. Each stand-in for `orca`, `sqlite3` and `ps` is a `sh` script of builtins only, first
    on `PATH`, that appends its arguments to `"$0.args"`, prints the text the test gave it and
    exits with the status the test gave it; every path in it is quoted. No test is removed.
    - AC1: with no `[orca]`, and with `enabled = false`, the output names no `orca` check and
      no stand-in was run.
    - AC14, AC4: at the minimum the `orca` line is `ok` and holds the version and the minimum
      that the repository's `orca-versions.toml` names; one patch below it is `FAIL`. With
      `orca` absent from a `PATH` of links to the other tools, and with a state other than
      `ready`, it is `FAIL` and names the next step. Step 2's function, given stand-in ranges:
      above a stated maximum a warning, within it the line, and with no maximum no version is
      too high.
    - AC2: from a payload that holds other keys, the line holds the six keys and none of the
      others' names or values; `sqlite3` got exactly `-readonly`, the database's path as one
      argument and the query. `full-access` as the default, and as the override of `claude`,
      `codex` and `grok` in turn, is `FAIL` naming the agent; another agent at `full-access`,
      telemetry, artifact sharing and automatic updates on are each `warn`.
    - AC3: with no database (the stand-in exits 1), no row (it prints nothing), either
      permission key missing, and no `sqlite3` on `PATH`, the check is `FAIL` and no `ok`
      line names it. After every run of this list the database's bytes and the tree under the
      user's home are unchanged.
    - AC5: a process list with `claude`, `codex` and `grok` each carrying its flag is `FAIL`
      naming each id; the same flags on a command that is no harness, and a harness whose
      prompt holds a flag inside other text, pass.
    - AC4: a list without the clone is `warn` naming `repo add`; with it at `hide`, or with no
      visibility, `warn` naming `repo set` and its id; at `show`, `ok`, also when doctor runs
      in a linked worktree; with the runtime not `ready`, `skip`.
    - `enabled = true` holds with no harness listed; `[orca]` with another key is refused,
      naming it.
    - With Orca on, doctor still changes no file, index, ref or git config of the clone.

## Why koryph, not Orca

Orca has no command that prints its settings, starts its own agents with full access on a new
install and states no version another tool may rely on (the spec's Problem table).
[Decision 0002](../docs/decisions/0002-orca.md) gives koryph this check: it reads Orca's
settings from Orca's store until Orca's command line prints them. `orca status` and
`orca repo list` are run as they are; koryph wraps neither and sets nothing.

## Expected size

About 200 added lines of product code, where the spec's order of building says 135: the new
file's head and the status read (35), the range and its function (20), `orca` (25),
`orca:settings` (60), `orca:processes` (25), `orca:clone` (30), the setting, the one append and
the shared primary path (10), the range file and `flake.nix` (5). Measured beside it: the
`harness:claude` check is 68 lines, `trust` 37 and `primary` 25, and plan 0092 added 182
against the spec's 70.

## Left for later plans

- `orca.reviewer` and the run-once form of `koryph role` (F13, AC15).
- The page for the supervisor, the user's guide to installing Orca and enabling a clone, and
  the recorded runs (F18, AC9 to AC13).

## Open for the owner

The spec does not state these; each step above uses the first reading.

- **The bypass flags** (step 6). F14 and F15 name none. Used: the three Orca adds for full
  access (read at 1.4.290), on any of the three harnesses. Not counted: `--yolo`, a
  `danger-full-access` sandbox, `--permission-mode=bypassPermissions` as one word.
- **Orca's data folder** (step 5). F15 gives the path inside it. Used: `Orca` under the
  user's configuration directory, observed on macOS only.
- **A missing telemetry, sharing or update key** (step 5). AC3 fails only a missing
  permission key. Used: the warning its on state gives.
- **`-readonly` or an immutable open** (step 5). `-readonly` leaves the database's bytes
  alone and reads what Orca last wrote, and may create or change the `-shm` file beside it. An
  immutable open writes nothing there and can miss settings Orca has not yet checkpointed.
- **A release's notes carrying the range** (F17, [releases](../specs/releases.md)).
  `koryph release next` composes notes from commit subjects for any project and has no place
  for it. Not in this plan.

## Risks

- **Orca's shapes are observations, not contracts**: the two commands' JSON, the database's
  path, its table and its keys are what 1.4.291 does. A release that changes one makes
  `orca` or `orca:settings` `FAIL`, and `orca:clone` warn.
- **The tests prove the reading, not Orca**: stand-ins print what was observed once. The
  first real lines are a person's own `koryph doctor`.
- **`ps` gives a process's arguments as one line**: a prompt that holds a bypass flag as a
  word of its own reads as the flag and is `FAIL`; a harness started from a path with a space
  is not recognised.
- **Known limits**: an Orca data folder moved with `ORCA_USER_DATA_PATH` or another profile
  is not read; a `~/.sqliterc` that changes `sqlite3`'s output makes the settings unreadable,
  which is `FAIL`; on Linux the folder's name and the command `orca-ide` are not run (F19).
- **A project's `[[doctor.skip]]`** can skip an Orca check by name with a reason, as it can
  any other.
- **This repository runs the pinned release**, so its own doctor prints these lines only
  after the next release.
