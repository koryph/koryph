---
issue: none
spec: specs/credentials.md
status: draft
size: 420
files:
  - internal/use/*
  - internal/settings/settings.go
  - internal/settings/settings_test.go
  - internal/plan/plan.go
  - internal/plan/record.go
  - internal/hook/precommit.go
  - internal/doctor/doctor.go
  - internal/cli/command.go
  - internal/cli/commands.go
  - internal/cli/use_test.go
  - internal/cli/helpers_test.go
  - internal/cli/help_test.go
  - internal/cli/doctor_test.go
  - internal/cli/approve_test.go
  - internal/cli/merge_test.go
  - internal/cli/push_test.go
  - docs/user/config.md
  - docs/user/commands.md
  - docs/dev/architecture.md
  - specs/credentials.md
skills: []
verify:
  - make lint
  - go test -count=1 -p 2 ./internal/settings ./internal/use ./internal/plan
  - go test -count=1 -run 'Use|Protected|Doctor|Approve|Merge|Push|Help|Budget|Shape' ./internal/cli
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0221: `koryph use`

A named action runs with its credentials, given by the vault's own tool. Spec: credentials UC1 to UC3, F1 to F4, AC1 to
AC10. The page for projects, the shared rules, the examples (AC11) and `ssh` keys from a vault are 0222.

## The two halves

`koryph.toml`, on the main branch:

```toml
[action.create-host]
command = ["scripts/create-host.sh", "small"]
files = ["scripts/create-host.sh", "scripts/lib.sh"]
credentials = ["CLOUD_TOKEN"]
```

`credentials.toml` beside the host pool, in the user's settings directory:

```toml
[vault.proton]
run = ["/Users/me/.nix-profile/bin/pass-cli", "run", "--"]   # masks what it prints

[vault.bao]
read = ["/usr/local/bin/bao", "kv", "get", "-mount=secret", "-field=value"]   # the reference is added as the last word
keep = ["BAO_ADDR"]   # variables of the caller's that the tool needs

[project."/Users/me/src/example/.git"]
vault = "proton"
allow = ["create-host"]
show = ["create-host"]
credentials = { CLOUD_TOKEN = "pass://koryph/cloud/token" }
```

## Steps

1. **Settings.** `Config` gains `Action map[string]Action`. Refused: a name `koryph job` would refuse; no command; no
   credentials; a credential's name that is not `^[A-Z][A-Z0-9_]*$`, or one of `PATH`, `HOME`, `TMPDIR`; a file that is
   not a clean relative path; a word 0 of `command` that holds a `/` and is not in `files`.
2. **Protected paths.** `ReachesProtected` and `DirectOnMain` become methods of `Config`. With an action, `flake.nix`,
   `flake.lock` and every action's `files` join the fixed list. The callers already hold the settings each must judge by:
   approval and merge main's, a push those at the done commit's `Base:`.
3. **`internal/use`.** `Run` refuses, in this order and before anything starts: arguments; no `origin/<main>`; an unknown
   action, naming those there are; no `credentials.toml`; no entry for this clone's common git directory; an action not in
   `allow`; a missing reference; a vault without exactly one of `run` and `read`; a tool that is no absolute path of an
   executable. Then:
   - it clones the commit of `origin/<main>` into a new directory of mode 0700 and makes the action's private directory
     beside the clone, named to the command as `KORYPH_RUN_DIR` and `TMPDIR`;
   - it runs, in the clone, `nix develop --command` followed by the vault's tool and the action's command. `nix` is taken
     from its standard places, as the host's job script does. The dev shell is so complete before the tool starts;
   - the environment holds only `HOME`, `USER` and `LOGNAME` from the system's user record, a standard `PATH`, `TERM=dumb`,
     `LANG`, the variables `keep` names, and one variable for each credential holding its reference;
   - standard input is empty, and the process has a session of its own, so no tool can ask at the terminal;
   - for `read`, a constant `sh` script reads each value into its variable, ends the action if one read fails, and `exec`s
     the command. For both kinds the variables of `keep` are taken from the command;
   - output is dropped, with one line saying so, unless `show` lists the action and the vault has `run`;
   - SIGINT, SIGTERM and SIGHUP go to the whole process group, and the directory is removed whichever way it ends;
   - the exit status is the action's. koryph's own line names the action and the commit.
4. **The settings directory** for `use` and its doctor check comes from the system's user record, not from `HOME` or
   `XDG_CONFIG_HOME`. The record is a field of `cli.Build`, as the clock is, so that tests can give their own.
5. **`koryph doctor`.** For each action of the main branch: a file that is not there; for this clone's entry a missing
   reference and a missing tool. An action the user has not allowed is no finding. It starts no vault tool.
6. **Docs.** `[action]` and `credentials.toml` in `config.md`; `koryph use` in `commands.md`; the package and its edge to
   the vault's tool in `architecture.md`. The spec's AC1 to AC10 are ticked by the tests below.

## Tests

The vault's tools are scripts the tests write; `nix` is the stand-in the test helpers already use, or one like it.

| Test                 | Shows                                                                                                  |
| -------------------- | ------------------------------------------------------------------------------------------------------ |
| settings, table      | each refusal of step 1, a reference in place of a name among them (AC4)                                |
| protected, table     | a helper, `flake.nix` and `flake.lock` with and without an action (AC2)                                |
| approve, merge, push | one case each on the existing fixtures: refused with a delegate's key (AC2)                            |
| use, main's version  | the caller's branch, unpushed main and environment hold others; origin's runs (AC1, AC7)               |
| use, both kinds      | the command gets the value; koryph's arguments, environment, output and files never hold it (AC5, AC6) |
| use, refusals, table | each refusal of step 3 leaves the tools' own record of starts empty (AC3, AC8)                         |
| use, output          | dropped, shown, and dropped for `read` with `show` (AC9)                                               |
| use, ends            | passes, fails, SIGTERM: status passed on and no directory left (AC10)                                  |
| doctor               | the three findings, and no tool started (AC4)                                                          |

## Known limits

- The command sees the real home directory, which the vault's tool needs, so a tool that writes a login there leaves it. The
  page of 0222 says to point such a tool at `KORYPH_RUN_DIR`.
- A dev shell whose entry needs a caller's variable does not work in an action.
- `origin/<main>` is as of the last fetch.

## Why koryph, not Orca

[Decision 0012](../docs/decisions/0012-credentials.md).

## Expected size

About 420 lines of product code, up from the 150 to 250 guessed before the design was reviewed: the protected paths, the
refusals and the doctor check were not in that guess. The product total stays about 2,000 lines below the ceiling.

## Risks

- `nix develop` hands down a variable the dev shell sets. An action's file or the flake can so replace what the caller
  could not; both are protected.
- Before the merge, one run by the owner with the real `pass-cli` checks that it masks and passes the exit status on.
