---
issue: none
spec: specs/orca.md
status: draft
size: 220
files:
  - internal/engine/doctor.go
  - internal/engine/roles.go
  - internal/engine/orca.go
  - internal/engine/orca-versions.toml
  - internal/engine/orca_test.go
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
default, it prints and runs nothing of Orca's ([spec](../specs/orca.md), UC1, UC2, F2, F14 to
F17, AC1 to AC5, AC14).

```mermaid
flowchart TD
  D["koryph doctor"] --> E{"orca.enabled in the<br/>user's settings?"}
  E -- no --> N["no line for Orca;<br/>orca, sqlite3 and ps are not run"]
  E -- yes --> S["orca status --json, once"]
  S --> V["orca: the installed version, the<br/>built-in range, the runtime's state"]
  S -- ready --> L["orca repo list --json"]
  L --> C["orca:clone: listed, and worktrees<br/>made by git shown"]
  S -- not ready --> K["orca:clone: skip"]
  E -- yes --> Y["copy the database and its -wal<br/>into a temporary directory"]
  Y --> Q["sqlite3 on the copy:<br/>the settings row"]
  Q --> R["remove the copy"]
  R --> P["orca:settings: the six keys"]
  E -- yes --> X["ps"]
  X --> B["orca:processes: a harness<br/>carrying a bypass flag"]
```

## Steps

"Observed" is what was read on this machine on 2026-12-06 with no write and no session
started: Orca 1.4.291's two commands and its database's schema, and the argument parsers of
Claude Code 2.1.337, Codex 0.174.0 and Grok 1.0.104, through `--help`. "Source" is Grok's
public repository `xai-org/grok-build` at commit `2bdd1d6`. The spec states the rest.

01. **The setting**: the user's settings (`settings` in `roles.go`) gain the table `[orca]`
    with one key, `enabled`, a boolean that is false when absent. `userSettings` returns
    early when the user lists no known harness; `[orca]` is kept on that return too. Every
    other key under `[orca]` is refused, as an unread key is today.

02. **The range**: `internal/engine/orca-versions.toml`, embedded in the engine, holds
    `minimum = "1.4.291"` and, once a recorded run has passed on a higher version, `maximum`;
    this plan states none. One function takes that file's text and a version, compares with
    `compareVersions` and gives the one text every outcome prints,
    `<version>, minimum <minimum>` with `, maximum <maximum>` when one is stated, and whether
    the version is below the minimum or above the maximum.

03. **The checks** are in `internal/engine/orca.go`. `doctor` appends them in one place,
    after `harness:claude`, only when the setting is on; each is a `check` as the others are
    and ends with `finding`, `warned` or `skipped`.

04. **The status** is read once, before the checks and only when the setting is on:
    `orca status --json`, its `result.runtime.appVersion` and `result.runtime.state`
    (observed). `orca` and `orca:clone` both use that one read. A `[[doctor.skip]]` entry for
    `orca` skips its line, not the read, so `orca:clone` still runs when the state is `ready`.

05. **`orca`** prints step 2's text, then the state. A failure of the version prints the
    same text, so the installed version and the range are on the line in every outcome that
    read a version.

    - `FAIL` when `orca` is not on `PATH`: the next step is to install Orca and launch it
      once, or to turn `orca.enabled` off in the settings file, which it names.
    - `FAIL` when the command fails, prints no such JSON, or the state is not `ready`: the
      next step is to start Orca.
    - `FAIL` when the version is not a version or is below the minimum; a warning above the
      maximum.

06. **`orca:settings`** never opens Orca's database where it is. The database is
    `$HOME/Library/Application Support/Orca/profiles/local-default/profile-state.db`
    (observed, macOS).

    - It copies that file, and the file of the same name with `-wal` added when there is
      one, into a new temporary directory, and removes the directory before the check ends,
      in every outcome. The `-shm` file is not copied: SQLite rebuilds it from the `-wal`
      for a copy's first connection.
    - It reads the size and modification time of both files, a missing `-wal` included,
      before the first copy and again after the last. `FAIL`, saying that Orca's settings
      changed during the read, when either differs; it does not try again. The copying is
      one function that takes the step it runs between the two readings.
    - It runs
      `sqlite3 <copy> "select payload from profile_state_documents where domain = 'settings'"`;
      `payload` is JSON text (observed).
    - Its line holds the six keys of F15 with their values, the overrides sorted by agent,
      in every outcome that read the document, and no other part of it. A missing
      `telemetry.optedIn`, `automaticUpdates`, `artifactSharingEnabled` or
      `orchestrationCoordinatorApprovalsEnabled` prints as `missing`, with no warning.
    - `FAIL` when the database or its `-wal` cannot be read, when `sqlite3` is not on `PATH`
      or fails, and when it prints nothing or no JSON object.
    - `FAIL` unless `agentPermissionDefault` is a JSON string and `agentPermissionOverrides`
      an object whose every value is a string: a missing key, a null and any other type
      never pass.
    - `FAIL` when the default is `full-access`, and for each of `claude`, `codex` and `grok`
      an override sets to it, naming the agent.
    - A warning for each other agent at `full-access`, and for each of `telemetry.optedIn`,
      `automaticUpdates` and `artifactSharingEnabled` that is true.

07. **`orca:processes`** runs `ps -A -ww -o pid= -o args=`. A process is a harness when the
    base name of its command is `claude`, `codex` or `grok`. `FAIL`, naming each process by
    its id, harness and spelling and never by its other arguments, when a harness's
    arguments hold one of its own spellings as a word, or as two words in a row where the
    table shows a space; and when `ps` fails. Each spelling was accepted by that harness's
    parser (observed); Codex's help does not show `--yolo`.

    | Harness  | Spellings                                                                                                                                                                                                                                                      |
    | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
    | `claude` | `--dangerously-skip-permissions`, `--permission-mode bypassPermissions`, `--permission-mode=bypassPermissions`                                                                                                                                                 |
    | `codex`  | `--dangerously-bypass-approvals-and-sandbox`, `--yolo`, `--sandbox danger-full-access`, `--sandbox=danger-full-access`, `-s danger-full-access`, `-s=danger-full-access`, `-sdanger-full-access`                                                               |
    | `grok`   | `--always-approve`, `--yolo`, `--dangerously-skip-permissions`, `--permission-mode bypassPermissions`, `--permission-mode=bypassPermissions`, `--sandbox off`, `--sandbox=off`, `--sandbox none`, `--sandbox=none`, `--sandbox disabled`, `--sandbox=disabled` |

    Grok's spellings, each by where it is stated:

    - `--always-approve` and its aliases `--yolo` and `--dangerously-skip-permissions`:
      source, `crates/codegen/xai-grok-pager/src/app/cli.rs`; help shows the first.
    - `--permission-mode bypassPermissions`: help's possible values, and the same file.
    - `--sandbox off`: the user guide, `docs/user-guide/18-sandbox.md` beside that source
      ("No sandbox"); `none` is its alias in `crates/codegen/xai-grok-sandbox/src/profiles.rs`.
    - `--sandbox disabled`: the help of 1.0.104 alone ("or `enabled` / `disabled`"); the
      guide and the source at that commit do not name it.

08. **`orca:clone`** is `skip` unless step 4 read `ready`. It runs `orca repo list --json`
    and looks for the primary checkout's path, which one function now gives to it and to the
    `primary` check, among `result.repos[].path` (observed).

    - A warning naming `orca repo add --path <clone> --json` when the clone is not listed,
      or the list cannot be read.
    - A warning naming `orca repo set --repo id:<id> --external-worktree-visibility show`
      when the clone's `externalWorktreeVisibility` is anything but `show` (observed:
      `hide`; the command is read, not run).

09. **The package**: `tools` in `flake.nix` gains `pkgs.sqlite`, so the binary's `PATH` and
    the dev shell carry `sqlite3`.

10. **The pages**: `docs/user/troubleshooting.md` gains the four checks' rows and the
    sentence that with Orca on doctor runs `orca`, `sqlite3` and `ps` on this machine,
    writes only its own temporary directory, removed in every outcome, and leaves Orca's
    store, the harnesses' homes and the clone unchanged; `docs/user/config.md` gains
    `[orca]` `enabled` under the user's settings.

11. **The specs**: `specs/engine.md` UC9 and F11 take what the Orca spec's "What changes
    elsewhere" gives them of this step: doctor's lines for Orca and the commands they run,
    and `orca.enabled`. `specs/orca.md`: tick AC1 to AC5 and AC14.

12. **Tests**, in `orca_test.go`, in a doctored clone. No test is removed.

    - Every run sets `HOME`, `XDG_CONFIG_HOME` and `TMPDIR` to directories of the test, and
      `PATH` to one directory of the test that links each tool by the path the test
      resolved once: `git`, `gitleaks`, `ssh-keygen` and the stand-ins.
    - Each stand-in for `orca`, `sqlite3` and `ps` is a `sh` script of builtins only that
      appends its arguments to `"$0.args"`, prints the text the test gave it and exits with
      the status the test gave it; every path in it is quoted. The argument logs are in the
      stand-ins' directory, outside every tree a test compares.
    - AC1: with no `[orca]`, and with `enabled = false`, the output names no `orca` check
      and no stand-in was run.
    - AC14, AC4: at the minimum the `orca` line is `ok` and holds the installed version and
      the minimum that the repository's `orca-versions.toml` names; one patch below, it is
      `FAIL` and holds both. With `orca` absent from `PATH`, and with a state other than
      `ready`, it is `FAIL` and names the next step. Where `orca` is on `PATH` its log holds
      one `status`; where it is absent there is no log of it.
      Step 2's function, given stand-in ranges: above a stated maximum it reports so, and
      its text holds the version, the minimum and the maximum; with no maximum no version
      is too high.
    - AC2: from a payload that holds other keys, the line holds the six keys and none of
      the others' names or values, and a missing optional key prints `missing` under `ok`.
      `full-access` as the default, and as the override of `claude`, `codex` and `grok` in
      turn, is `FAIL` naming the agent; another agent at `full-access`, telemetry, artifact
      sharing and automatic updates on are each `warn`.
    - AC3: with no database, no row (the stand-in prints nothing), text that is no JSON,
      and no `sqlite3` on `PATH`, the check is `FAIL` and no `ok` line names it. The same
      for each permission key missing, null and of another type, and for an override whose
      value is no string. With no database, and with no `sqlite3` on `PATH`, there is no
      log of `sqlite3`. After every run of this list and of AC2's, the files under Orca's
      folder and the tree under `HOME` are byte for byte what they were and `TMPDIR` is
      empty; in each run where `sqlite3` ran, the path it got is outside both.
    - Step 6's copying function, called by the test with a step of its own, no clock and
      no second process: a step that copies and then lengthens the `-wal`, one that sets
      the database's modification time, and one that creates a `-wal` where there was
      none each report the change; the real step, with nothing changed, reports none.
    - AC3, with the dev shell's own `sqlite3` linked in place of the stand-in: the test
      makes a database in WAL mode whose file holds a default of `own` and whose `-wal`
      holds an update to `full-access` that no checkpoint has applied (`.dbconfig no_ckpt_on_close on`), and removes its `-shm`. The check is `FAIL` on `full-access`;
      the database and its `-wal` are byte for byte what they were, no `-shm` is beside
      them, and `TMPDIR` is empty.
    - AC5: one process list for each spelling of step 7's table, each `FAIL` naming the
      id, the harness and the spelling. A list passes that holds `codex --sandbox read-only`, `grok --sandbox enabled`, `claude --permission-mode acceptEdits`, a
      command that is no harness carrying a spelling, and a harness whose prompt holds a
      spelling inside other text.
    - AC4: a list without the clone is `warn` naming `repo add`; with it at `hide`, or with
      no visibility, `warn` naming `repo set` and its id; at `show`, `ok`, also when doctor
      runs in a linked worktree; with the runtime not `ready`, `skip`; with `orca` skipped
      by `[[doctor.skip]]` and the runtime `ready`, the clone's line is still printed.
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

About 220 added lines of product code, where the spec's order of building says 135: the new
file's head and the one status read (30), the range's function (18), `orca` (20),
`orca:settings` (70: the copy 18, the read and the types 22, the line and its findings 30),
`orca:processes` (37: the spellings 12, the match 25), `orca:clone` (28), the setting, the one
append and the shared primary path (12), the range file and `flake.nix` (5). Measured beside
it: the `harness:claude` check is 68 lines, `trust` 37 and `primary` 25, and plan 0092 added
182 against the spec's 70.

## Left for later plans

- `orca.reviewer` and the run-once form of `koryph role` (F13, AC15).
- The page for the supervisor, the user's guide to installing Orca and enabling a clone, and
  the recorded runs (F18, AC9 to AC13).

## Risks

- **Grok runs without a sandbox by default** (its user guide): the `--sandbox off` spellings
  catch only a flag that overrides a sandbox set in Grok's config or in `GROK_SANDBOX`, and a
  Grok process with no `--sandbox` flag passes. `--sandbox disabled` rests on the installed
  1.0.104's help alone, while Grok's source at `2bdd1d6` reads it as a custom profile's name;
  it is kept, because a wrong `FAIL` is seen and a missed bypass is not.
- **A release's notes do not yet carry the range** (F17): a later plan must add it before the
  next release, deriving the text from `orca-versions.toml`.
- **Orca's shapes are observations, not contracts**: the two commands' JSON, the database's
  path, its table and its keys are what 1.4.291 does. A release that changes one makes
  `orca` or `orca:settings` `FAIL`, and `orca:clone` warn.
- **A copy taken while Orca writes**: the database and its `-wal` are copied one after the
  other. A change of either file's size or modification time between the first copy and the
  last is `FAIL`; a write that leaves both as they were is not seen. Unreadable or malformed
  settings are `FAIL`.
- **A skipped status**: with `orca` skipped by `[[doctor.skip]]`, a low version or a runtime
  that is not ready prints no `FAIL`; `orca:clone` still follows the state that was read.
- **Not counted as a bypass**: Claude Code's `--allow-dangerously-skip-permissions`, which
  offers the mode without turning it on; Codex's `--ask-for-approval never`, under which its
  sandbox still holds; and what a harness takes from its own settings, a `-c` override or
  its environment instead of a flag.
- **`ps` gives a process's arguments as one line**: a prompt that holds a spelling as a word
  of its own reads as the flag and is `FAIL`; a harness started from a path with a space is
  not recognised. A release of a harness that adds a spelling is not covered until the table
  is.
- **Known limits**: on Linux Orca's folder is not looked up, so `orca:settings` is `FAIL`
  there, and the command `orca-ide` is not run (F19); a data folder moved with
  `ORCA_USER_DATA_PATH` or another profile is not read; a `~/.sqliterc` that changes
  `sqlite3`'s output makes the settings unreadable, which is `FAIL`.
- **The copy holds the whole profile database** for the length of the check, in a directory
  only the user can read.
- **Plan 0094** also changes `doctor.go`, `docs/user/troubleshooting.md` and
  `specs/engine.md`: the two never run at the same time.
- **This repository runs the pinned release**, so its own doctor prints these lines only
  after the next release.
