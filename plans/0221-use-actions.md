---
issue: none
spec: specs/credentials.md
status: approved
size: 420
files:
  - cmd/koryph/main.go
  - internal/job/use.go
  - internal/job/job.go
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
  - internal/cli/precommit_test.go
  - internal/cli/push_test.go
  - internal/cli/setup_test.go
  - assets/docs/workflow.md
  - docs/user/config.md
  - docs/dev/architecture.md
  - specs/go-structure.md
  - specs/engine.md
  - specs/credentials.md
skills: []
verify:
  - make lint
  - go test -count=1 -p 2 ./internal/settings ./internal/job ./internal/plan ./internal/doctor
  - go test -count=1 ./internal/cli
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
run = ["/Users/me/.nix-profile/bin/pass-cli", "run", "--"]   # must mask both output streams to be listed in show

[vault.bao]
read = ["/usr/local/bin/bao", "kv", "get", "-mount=secret", "-field=value"]   # the reference is added as the last word
keep = ["BAO_ADDR"]   # variables of the caller's that the vault's tool needs; the command does not get them

[project."/Users/me/src/example/.git"]
vault = "proton"
allow = ["create-host"]
show = ["create-host"]
credentials = { CLOUD_TOKEN = "pass://koryph/cloud/token" }
```

## Steps

1. **Settings.** `Config` gains `Action map[string]Action`. Refused: a name `koryph job` would refuse; no command; no
   credentials; a credential's name that is not `^[A-Z][A-Z0-9_]*$`, or one koryph sets itself (`PATH`, `HOME`, `USER`,
   `LOGNAME`, `LANG`, `TERM`, `TMP`, `TEMP`, `TMPDIR`, `TEMPDIR`, or any starting with `KORYPH_`), or one a shell or the loader keeps for itself (`UID`, `EUID`,
   `PPID`, `GROUPS`, `IFS`, `ENV`, `PWD`, `OLDPWD`, `SHELLOPTS`, or any starting with `BASH`, `LD_`, `DYLD_` or `NIX_`); a file that is not a
   clean path inside the project (`filepath.IsLocal`); a word 0 of `command` that holds a `/` and is not in `files`.

2. **Protected paths.** `ReachesProtected` and `DirectOnMain` become methods of `Config`. With an action, `flake.nix`,
   `flake.lock` and every action's `files` join the fixed list.

   - A done record is judged by the settings at its `Base:`, as now. A commit without a plan is judged at push by those
     at its **parent**, no longer by today's: a later plan can neither lift nor add protection for it. Engine UC7 1a
     gains that sentence.
   - An approval a delegate signed before a file became protected no longer counts, as for `koryph.toml` today: the
     merge is refused until the plan's
     status is set back to `draft` in a commit and an approver runs `koryph approve` and then `koryph merge`.

3. **A clean start.** Before it opens the repository, `koryph use` replaces its own environment, so that git and every
   later child get the same: `HOME`, `USER` and `LOGNAME` from the system's user record, looked up by user id, which fails
   without a record and never reads the environment; `PATH` of koryph's own tools' directories, Nix's standard ones, NixOS's
   `/run/current-system/sw/bin` among them, and the system's; `TERM=dumb`; `LANG=C.UTF-8`. The values `keep` may name are held aside. `cli.Build` gains the tools'
   directories and the user lookup, set in `main` and by the tests. The user's settings directory is `.config/koryph` in
   that home, whatever `XDG_CONFIG_HOME` says.

4. **`internal/job/use.go`.** `Use` resolves `refs/remotes/origin/<main>^{commit}` once and reads `koryph.toml` at that id.
   It refuses, before anything starts: arguments; no such ref; an unknown action, naming those there are; a file of the
   action that is not in that commit; no `credentials.toml`; no entry for this clone's common git directory; an action not
   in `allow`; a missing or empty reference; a vault without exactly one of `run` and `read`; a tool that is no absolute
   path of an executable; a name in `keep` that is one of the action's credentials or one koryph sets. Then, with signals
   already caught:

   1. it makes a directory of mode 0700, with a clone in it whose only branch is the main branch at that commit, and the
      action's private directory;
   2. it runs `nix develop --no-update-lock-file --command` in the clone to write the dev shell's environment to a file.
      No reference and no kept variable is there yet;
   3. it starts the vault's tool in the clone with that environment, `KORYPH_RUN_DIR` and the four variables for temporary
      files naming the private directory, a reference under each credential's name, and the kept variables;
   4. for `run`, the action's command follows the tool's words, behind `env -u NAME` for each kept variable. For `read`, a
      constant `sh` script gets the tool's words and the command as arguments. For each credential it runs the tool with
      the reference and keeps what it prints in a shell variable, which it exports with the shell's own `export`; it stops
      if a read fails; it unsets the kept variables and `exec`s the command. No value is a word of any command line;
   5. standard input is `/dev/null`, and the child leads a session of its own, so no tool can ask at the terminal.
      Standard output and error are koryph's own when `show` lists the action and the vault has `run`; else both are
      `/dev/null` itself, never a pipe through koryph, and one line says that the output is hidden;
   6. a signal goes to the process group of the child that runs, and no further step starts, also when it comes between
      two. koryph waits for the child, ends what is left of its process group,
      which may still hold a credential, then removes the directory, and exits with the child's status. Its own line names the action and the commit.

   `job.go`'s starting, signalling and status of a child are taken out into one function that both use.

5. **`koryph doctor`.** Every action of the pushed main branch, allowed or not, is checked for files that are missing
   there. For this clone, with the settings directory of step 3, each action of the pushed main branch the user allows is reported as configured, or
   with what is missing, by the same checks as `Use`. One not allowed is named as such and is no finding. No vault tool
   starts.

6. **Docs.** An action's files among the protected paths in `workflow.md`; `[action]` and `credentials.toml` in `config.md`, with what `show` asks the user to be sure of; the help of `koryph use`, which, as `koryph job`, has no make target; `job`'s row in the package map, its edge to `doctor` and the edge to the vault's tool in
   `architecture.md`. The spec's AC1 to AC10 are ticked by the tests below.

## Tests

The vault's tools are scripts the tests write. `nix` is a stand-in like the remote test's that also takes
`--no-update-lock-file`, its directory given through `cli.Build`. As `koryph use` replaces its environment and catches
signals, the tests run it in a process of its own.

| Test                 | Shows                                                                                                                                                                                                                                                   |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| settings, table      | each refusal of step 1, a reference in place of a name, `../` and `UID` among them (AC4)                                                                                                                                                                |
| approve and merge    | a glob that matches an action's file; an approval by a delegate from before the file was named (AC2)                                                                                                                                                    |
| commit guard         | a direct change of an action's file with `direct_on_main = ["*"]` (AC2)                                                                                                                                                                                 |
| push                 | a direct change is refused by its parent's settings after a later plan removed the action, and passes when the action came later; a done record a delegate signed is refused by the settings at its `Base:` after a later plan removed the action (AC2) |
| use, main's version  | the caller's branch, unpushed main, `PATH` with another git and nix, `GIT_DIR`, standard input, `HOME`, `XDG_CONFIG_HOME` and a stray reference: none reaches the tool or the command (AC1, AC7)                                                        |
| use, both kinds      | the command, passing and failing, gets the value; koryph's arguments, environment, output and files do not (AC5, AC6)                                                                                                                                   |
| use, two clones      | the same names lead to each clone's own reference; a worktree has its clone's (AC3)                                                                                                                                                                     |
| use, refusals, table | each refusal of step 4 leaves no start of the tool recorded (AC3, AC8)                                                                                                                                                                                  |
| use, output          | both streams hidden, shown, and hidden for `read` though `show` lists it (AC9)                                                                                                                                                                          |
| use, ends            | passes, fails, and SIGTERM while the dev shell is prepared and while the command runs: the status, no directory left, and no process the command left behind (AC10)                                                                                     |
| doctor               | configured, each thing missing, a file missing of an action not allowed, and no tool started (AC4)                                                                                                                                                      |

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

- `pass-cli` may not work in a session of its own, or not mask there. Once this is built the owner tries one action with
  it. The spec asks for that check before the release; it is wanted sooner because 0222 builds on it.
