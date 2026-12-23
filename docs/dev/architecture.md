<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Architecture principles

What koryph is and its status: [README](../../README.md); why it exists beside Orca, Rex and the harnesses:
[below](#why-koryph-beside-orca-rex-and-the-harnesses). These principles govern every plan.

```mermaid
flowchart LR
  E[koryph engine<br/>cmd/koryph, internal/'s packages,<br/>embeds assets/] -->|flake input| D[project dev shell]
  D -->|koryph enter| K[project .koryph/<br/>rules, roles, docs, koryph.mk]
  D -->|koryph hook name| G[commit and push guards]
  D -->|koryph remote| R[compute runner]
  R --> P[(~/.config/koryph/hosts)]
  R -->|SSH, git bundles| H[hosts<br/>no agents, no keys]
  R -->|local host| L[this workstation]
```

1. **An engine that adds what is lacking.** koryph supplies the development process and the rules
   that govern it; what Orca, Rex and the harnesses already do, it uses. A feature Orca gains later is
   dropped from koryph.
2. **Deterministic code, judgment by the coordinating agent.** koryph counts, checks, places
   and reports; deciding what to work on, approving and reviewing stay with the agent and the
   owner.
3. **Generic.** Nothing about any one project lives in koryph. Facts a project owns (its
   tracker, its trust lists, its signing method) live in that project's repository; settings
   that belong to a person or machine (accounts, hosts, paths) live in that user's
   `~/.config/koryph/`.
4. **Agents run only on the user's own machines.** [Hosts](../../assets/docs/compute.md#host-rules).
5. **Components talk through contracts.** koryph's packages import as [Packages](#packages) says.
   koryph acts on Orca only through its commands and runtime; it may read Orca's files, as
   `koryph doctor` reads a copy of its settings database, and never writes its store or files
   directly ([Orca spec](../../specs/orca.md) F15, F16, F21).
6. **Built for parallel work.** No shared hotspot file that every feature edits; [plan
   sizing](../../assets/docs/plans.md#sizing-plans-for-parallel-work).
7. **Small and replaceable.** Before adding anything, check [decision 0001](../decisions/0001-reboot.md).

## Packages

koryph's Go code is `cmd/koryph`, which holds `main`; `assets`, which embeds the installed
files; and one package under `internal/` for each group of the
[package map](../../specs/go-structure.md#the-package-map): twelve groups by function and `cli`,
the entry. A group imports only groups above it; the spec says what each
holds.

```mermaid
flowchart BT
  report --> git --> settings
  settings --> plan & setup & format & release & job
  plan --> roles & hook & release
  format --> hook
  plan & setup & roles & job & hook --> workflow
  plan & setup & roles & release & job --> doctor
  hook & workflow & release & doctor & job & format & roles & setup --> cli --> main[cmd/koryph]
```

An arrow points from a group to one that imports it. `report` and `git` reach every group and
`settings` most; those arrows are left out but for the first of each.

## The shared workflow

The binary embeds `assets/`, the shared workflow ([generated
files](../user/install.md#entering-the-dev-shell)); the
[engine spec](../../specs/engine.md) gives the whole design. Keep these files generic.

koryph's own repository runs on its last release, a flake input that a plan moves after each
release: the dev shell's hook runs `koryph enter`, the clone's hooks call `koryph hook`, and the
`Makefile` includes the generated `.koryph/koryph.mk` beside its own `help`, `test` and
`package`. See
[test, lint and package targets](testing.md#targets).

```mermaid
flowchart LR
  A[assets/] -->|embedded| B[koryph's last release,<br/>a flake input]
  B -->|koryph enter| K[.koryph/ generated,<br/>untracked]
  B -->|koryph hook| G[guards koryph's<br/>own commits]
  K -->|koryph.mk| W[workflow make targets]
```

The loop: [workflow](../../assets/docs/workflow.md).

## Why koryph beside Orca, Rex and the harnesses

The harnesses write and run code, Orca and Rex host sessions and carry text between them, and git, Nix and GitHub
keep, build and publish the work. koryph supplies the development process a project runs on those tools, kept in the
repository rather than in any one session:

- **One loop for every change:** spec, plan with its `files:` and `verify:`, work on `plan/<slug>`, verification,
  review ([workflow](../../assets/docs/workflow.md)).
- **Rules its commands and hooks check:** an approval is a signed commit on the main branch that the trust lists
  verify; the hooks add the plan's trailers, scan for secrets and refuse a change the plan does not allow; a merge
  over the size target or the fix cycles needs a reason in the review note; approving, merging and pushing are the
  owner's unless `[autonomy]` delegates them. The review itself is the reviewer's judgment, not a check.
- **Roles:** one role per session, started by `koryph role` in Claude Code, Codex or Grok with the limits that
  harness offers; a read-only role's sandbox is requested, with its gaps under [known limits](security.md#known-limits).
- **Records:** a recorded job keeps its exit status and output, which Orca does not report
  ([0002](../decisions/0002-orca.md)).
- **A start:** `koryph onboard` writes the files the project owns, commits them, pushes once the owner confirms,
  enables the hooks and starts the onboarder. Run again after a refusal, it goes on from where it stopped: it
  commits only when no bootstrap commit exists and pushes only one that origin does not hold yet. The steward then
  starts the other roles on the owner's word.
- **Host pages:** the steward loads the page for its host, Rex, Orca or a plain terminal, and a supervisor in an
  Orca terminal loads Orca's; each names the commands that start, hand over and wake, and in a plain terminal the
  owner carries each hand-over. An action no recorded run showed is marked planned there. With `orca.enabled` on,
  `koryph doctor` checks Orca's settings; with `orca.configure` on as well, `koryph setup` sets its agent
  permissions.
- **Guides and compute:** the implementer and the reviewer of a plan load the language guides its files match;
  `koryph remote` runs a target on the user's own hosts.

## Components and what passes between them

A solid arrow is koryph's code running or being run; a dashed arrow is a step an installed page tells a role's
agent to take; a thick arrow is a person; an arrow ending in a circle is another tool acting on its own: a harness
reading koryph's files, or GitHub's workflow in koryph's own repository. Every edge is labelled; the two sequences after the drawing show the order of
E16 and E22 to E28 for one start each. Most commands exit 0, 2 for a usage error, 3 when refused and 4 when failed.
The exceptions: `koryph doctor` exits 1 when a check fails; `koryph enter` exits 0 even when a step fails;
`koryph role` and `koryph onboard`, once the harness starts, exit with its status, since koryph becomes it;
`koryph diff` with delta's; `koryph remote` with the target's status on the host, or 3 when ssh exits 255, as
for a host it cannot reach; `koryph job` with the line's own, or 128 plus the signal's number, and a job a signal
stops leaves no status in its record; `koryph use` with the action's own, or 128 plus the signal's number.

```mermaid
flowchart LR
  O([owner])
  subgraph M[the user's machine]
    N[Nix flake and dev shell]
    K[koryph binary]
    KD[.koryph/ generated]
    U[(user settings)]
    H[harness session<br/>Claude Code, Codex, Grok]
    G[git clone<br/>hooks, refs, worktrees]
    L[gitleaks]
    J[(job records)]
    X[Rex app]
    Q[Orca app<br/>terminals, Runs, mail]
    T[tracker command]
    S[[signing key]]
    V[vault's tool]
  end
  GH[GitHub<br/>origin, release tags]
  GA[GitHub Actions and Pages<br/>koryph's own repository]
  CH[compute hosts]
  N -->|E1 flake input, E2 koryph enter| K
  N -->|E33 koryph.lib calls| K
  K -->|E3 writes| KD
  H --o|E4 reads by path| KD
  K -->|E5 hook scripts, E7 trailers,<br/>E14 commits| G
  G -->|E6 hook calls| K
  K -->|E6 exit status| G
  K -->|E8 staged changes, commit ranges| L
  S -->|E9 ssh signature| G
  G -->|E10 signature status| K
  K -->|E11 push, E12 tag,<br/>E14 bootstrap push| GH
  GH -->|E13 tags, fetched main| K
  K -->|E14 flake lock, nix develop| N
  U -->|E15 roles, harnesses, orca, hosts| K
  K -->|E16 exec, argv, environment<br/>E17 orca line| H
  K -->|E18 status, output| J
  K -->|E19 git bundle, ssh or local| CH
  K -->|E34 references, a command| V
  K -->|E20 status, store copy<br/>E21 settings calls| Q
  H -.->|E22 orca CLI, E26 handoff mail| Q
  Q -.->|E23 typed wake, E24 mail<br/>E25 exitCode 0| H
  H -.->|E27 rex CLI, E28 typed report| X
  X -.->|E27 terminal input, screens,<br/>exit status| H
  H -.->|E29 read-only command| T
  O ==>|E30 types| H
  O ==>|E30 owner-only commands| K
  GH --o|E31 push to main| GA
```

Each edge and the file that shows it:

| #   | From → to                     | What passes                                                                                                                                                                                                                                                                                            | Source                                                                                                                                                   |
| --- | ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| E1  | Nix → koryph                  | the release, a flake input pinned by `flake.lock`; `koryph` on `PATH`                                                                                                                                                                                                                                  | code: `flake.nix`; page: `docs/user/install.md` "The flake"                                                                                              |
| E2  | Nix dev shell → koryph        | the shell hook runs `koryph enter`                                                                                                                                                                                                                                                                     | code: `flake.nix` shellHook                                                                                                                              |
| E3  | koryph → `.koryph/`           | the embedded rules, roles, docs, harness baseline and `koryph.mk`, with `.koryph/VERSION`; `/.koryph/` added to `info/exclude`                                                                                                                                                                         | code: `internal/setup/setup.go` `Enter`                                                                                                                  |
| E4  | harness → `.koryph/`          | files read by path: Codex and Grok load `AGENTS.md`, Claude Code through `CLAUDE.md`'s import; `AGENTS.md` points to `.koryph/AGENTS.md`                                                                                                                                                               | page: `docs/user/install.md`; code: `internal/doctor/doctor.go` `pointer`                                                                                |
| E5  | koryph → git                  | `koryph setup` writes each absent hook of five as `exec koryph hook <name> "$@"`                                                                                                                                                                                                                       | code: `internal/setup/setup.go` `InstallHooks`, `hookCall`                                                                                               |
| E6  | git → koryph                  | hook calls (`pre-commit`, `commit-msg`, `pre-push`, `pre-applypatch`, `applypatch-msg`); a non-zero exit refuses                                                                                                                                                                                       | code: `internal/cli/hooks.go`                                                                                                                            |
| E7  | koryph → git                  | on a `plan/<slug>` branch only: a `Plan:` trailer, and an `Issue:` trailer unless the plan's issue is `none`                                                                                                                                                                                           | code: `internal/hook/hooks.go`                                                                                                                           |
| E8  | koryph → gitleaks             | the staged changes at pre-commit; commit ranges at pre-push, before `koryph remote` sends a bundle to a host other than `local`, and on the bootstrap commit; exit 99 is a finding                                                                                                                     | code: `internal/hook/precommit.go`, `internal/hook/hooks.go`, `internal/job/remote.go`, `internal/doctor/onboard.go`; `internal/git/git.go` `SecretScan` |
| E9  | signing key → git             | `koryph approve` commits with `-c gpg.format=ssh -c user.signingkey=<key> commit -S`; the key is `PLAN_SIGNING_KEY` when set, else git's `user.signingkey`                                                                                                                                             | code: `internal/workflow/approve.go`; `internal/git/git.go` `SigningKey`                                                                                 |
| E10 | git → koryph                  | signature status (`%G?`) against `trust/approvers` as an allowed-signers file; `trust/delegates` also count when `autonomy.<step>` is `delegate`, no file reaches a protected path and the merge is not over `size_cap` times its size                                                                 | code: `internal/git/git.go` `SignedBy`, `withSigners`; `internal/plan/plan.go` `RequireSigned`                                                           |
| E11 | koryph → GitHub               | `koryph push`: `git fetch origin`, then `git push origin <main id>:<main ref>`; with `autonomy.push = "owner"` the owner confirms on the terminal or with `CONFIRM`                                                                                                                                    | code: `internal/workflow/push.go`; `internal/report/report.go` `Confirm`                                                                                 |
| E12 | koryph → GitHub               | `koryph release`: a signed tag `v<version>`, then `git push origin refs/tags/<tag>`                                                                                                                                                                                                                    | code: `internal/release/release.go`                                                                                                                      |
| E13 | GitHub → koryph               | `koryph outdated`: release tags from `git ls-remote`; `koryph stats`: main against the local remote-tracking ref of `origin`, as last fetched                                                                                                                                                          | code: `internal/release/outdated.go`; `internal/release/stats.go`                                                                                        |
| E14 | koryph → Nix, git, GitHub     | `koryph upgrade`: `nix flake lock`, then a `build(deps)` commit; `koryph onboard`: writes absent files, commits, pushes once the owner confirms, then `nix develop --command koryph setup`, `doctor`, `role onboarder`                                                                                 | code: `internal/release/upgrade.go`; `internal/doctor/onboard.go`                                                                                        |
| E15 | user settings → koryph        | `$XDG_CONFIG_HOME/koryph`, else `~/.config/koryph`: the harness and model per role, `[orca]` keys; the host pool is its `hosts` file; `credentials.toml`, always in `~/.config/koryph`                                                                                                                 | code: `internal/cli/command.go`; `internal/roles/roles.go` `Settings`; `internal/job/remote.go` `Places`                                                 |
| E16 | koryph → harness              | `koryph role` becomes (exec) `claude --agents <JSON> --agent koryph-<role>` \[`--settings` sandbox\] \[`--print`\] [prompt], `codex [exec] --sandbox ...` or `grok --sandbox ... [--single]`; environment inherited                                                                                    | code: `internal/roles/roles.go` `argv`, `start`                                                                                                          |
| E17 | koryph → harness              | with `orca.enabled`, a line in the supervisor's instructions giving `orca.supervisor_approves`                                                                                                                                                                                                         | code: `internal/roles/roles.go`                                                                                                                          |
| E18 | koryph → job record           | `koryph job`: the line in its own process group, without `CONFIRM`, `OVERSIZE` and make's variables; commit, status and output under git's common directory, `koryph/jobs`                                                                                                                             | code: `internal/job/job.go`                                                                                                                              |
| E19 | koryph → compute host         | `koryph remote`: a `git bundle` of `HEAD` and main into the job script, over `ssh` to a host, or a local shell for the host `local`; given DIR, a tar of it back on standard output; slots locked under `$XDG_CACHE_HOME/koryph/slots`, else `~/.cache/koryph/slots`                                   | code: `internal/job/remote.go` `job`, `Places`                                                                                                           |
| E20 | koryph → Orca                 | with `orca.enabled`, `koryph doctor`: `orca status --json`, `orca repo list --json`, `sqlite3` on a copy of Orca's settings store, `ps` for bypass flags; the minimum version from `orca-versions.toml`                                                                                                | code: `internal/doctor/doctor.go`; `internal/doctor/orca.go` `orcaChecks`                                                                                |
| E21 | koryph → Orca                 | with `orca.enabled` and `orca.configure`, `koryph setup`: `settings.getAgentLaunch` and `settings.mutateAgentLaunch` on the runtime's unix socket, endpoint and token from `orca-runtime.json`                                                                                                         | code: `internal/doctor/orca.go` `ConfigureOrca`, `orcaCall`                                                                                              |
| E22 | supervisor → Orca             | `orca orchestration run-create`, `task-create`, `worker-start`, `reply`, `send`, `task-update`; `approve` and `deny` only while `orca.supervisor_approves` is on; `orca terminal create`, `wait`, `read`, `close`                                                                                      | page: `assets/docs/orca.md` table, rule 12                                                                                                               |
| E23 | Orca → supervisor, steward    | text typed into the terminal: `You have <n> orchestration message` and a `check` command; the steward's too                                                                                                                                                                                            | page: `assets/docs/orca.md` "Be woken"; `assets/docs/orca-steward.md` "Be woken"                                                                         |
| E24 | worker → Orca → supervisor    | mail: `ask`, `worker_done`, a permission prompt as an `escalation`                                                                                                                                                                                                                                     | page: `assets/docs/orca.md` diagram, rule 12                                                                                                             |
| E25 | Orca → supervisor             | `terminal wait --for exit`: `exitCode` always 0, so a job's result is koryph's record (E18)                                                                                                                                                                                                            | page: `assets/docs/orca.md` "Wait for a job"; `docs/decisions/0002-orca.md`                                                                              |
| E26 | supervisor ↔ steward via Orca | handoff mail to `run:<id>`: a report or a question, and `steward: answer to <message>`                                                                                                                                                                                                                 | page: `assets/docs/orca-steward.md`                                                                                                                      |
| E27 | steward → Rex                 | `rex run`, `send` and `send-key enter` (terminal input), `block call program_status`, `block ls`, `events`, `capture` (screen), `wait` (exits with the child's status), `whoami`; `--autostart=false` and `REX_SERVER` unset on each; a command aimed at a pane names it by `-s` and its full block id | page: `assets/docs/rex.md`                                                                                                                               |
| E28 | supervisor → Rex → steward    | typed text starting `From supervisor <slug>:`                                                                                                                                                                                                                                                          | page: `assets/docs/rex.md` "A supervisor's first task"                                                                                                   |
| E29 | steward, onboarder → tracker  | the read-only tracker command the project names; its output only                                                                                                                                                                                                                                       | page: `assets/roles/steward.md`; `assets/roles/onboarder.md`                                                                                             |
| E30 | owner → harness, koryph       | a person, not code: the owner types into the steward's pane or terminal; runs the owner-only commands. In Claude Code the baseline denies `approve`, `merge`, `rebase`, `push`, `setup`, `onboard`, `release`, `host` to agents; a project may drop the rules of a step `[autonomy]` delegates         | page: `assets/docs/rex.md` "Steer", `assets/docs/terminal.md`; code: `assets/harness/claude/settings.json`; page: `docs/dev/security.md`                 |
| E31 | GitHub → Actions → Pages      | koryph's own repository only: a push to `main` runs `nix develop --command make site-build` and publishes `site/dist`                                                                                                                                                                                  | code: `.github/workflows/site.yml`                                                                                                                       |
| E32 | GitHub → Actions → Releases   | koryph's own repository only: a pushed `v*` tag runs `.github/release-tag.sh`, then `git archive`, keyless `cosign sign-blob` and `gh release create --verify-tag`                                                                                                                                     | code: `.github/workflows/release.yml`; spec: `specs/releases.md` F12 to F14                                                                              |
| E33 | project flake → `koryph.lib`  | `koryph.lib.image` and `koryph.lib.testRun`, called with the project's own pkgs                                                                                                                                                                                                                        | code: `nix/image.nix`, `nix/run.nix`; page: `assets/docs/containers.md`, `assets/docs/test-tiers.md`                                                     |
| E34 | koryph → vault's tool         | `koryph use`: the tool the user's `credentials.toml` names, in a private copy of origin's main branch and its dev shell; references in its environment, the action's command behind it, output to `/dev/null` unless shown. The tool gives the command the values, koryph none                         | code: `internal/job/use.go`                                                                                                                              |

### A steward starts a planner in Rex

```mermaid
sequenceDiagram
  actor O as owner
  participant St as steward
  participant K as koryph
  participant X as Rex
  participant P as planner
  O->>St: request, typed in its pane
  St->>K: koryph doctor, its steering line must say ok
  St->>X: whoami --json with REX_SERVER unset, names the local socket
  St->>X: run -s S -c clone --label planner -- nix develop --command koryph role planner
  X->>K: the pane runs nix develop, whose hook runs koryph enter, then koryph role planner
  K->>P: exec claude --agents JSON --agent koryph-planner
  loop until program_status shows the first idle
    St->>X: block call -s S -b ID program_status
  end
  St->>X: send -s S -b ID with the request, and only if it worked, send-key enter
  X->>P: terminal input, the request
  P->>P: writes plans/slug.md
  St->>X: wait -s S ID --json, in the background
  X-->>St: exit status of the pane's program
  St->>St: re-reads git, never trusts a report
```

Every Rex command carries `--autostart=false`, with `REX_SERVER` unset; one aimed at a pane names it by `-s` and
its full block id, while `whoami` names neither and `run`, `block ls` and `events` name only the session. In Codex or Grok the hand-over waits for the role's ready reply on `capture` instead of the first idle, as plan 0200's recorded runs showed.
Sources: `assets/roles/steward.md`, `assets/docs/rex.md`, `internal/roles/roles.go`, `flake.nix`.

### A supervisor in Orca asks the steward

Plan 0200's recorded run showed each step (onboarding AC15).

```mermaid
sequenceDiagram
  actor O as owner
  participant St as steward
  participant Q as Orca
  participant Su as supervisor
  participant G as git
  participant W as worker
  participant J as recorded job
  St->>Q: terminal list, no supervisor-slug tab
  St->>Q: run-create or run-list, the steward's Run
  St->>Q: terminal create --title supervisor-slug, role line
  St->>Q: terminal wait --for tui-idle
  St->>Q: send --type handoff, the first task
  Q->>Su: mail, the first task
  Su->>Q: run-create, its own Run
  Su->>G: git worktree add -b plan/slug
  Su->>Q: terminal create in the worktree, role line
  Su->>Q: terminal wait --for tui-idle
  Su->>Q: task-create, then worker-start
  W->>Q: ask, worker_done, escalation
  Q->>Su: typed wake, then check
  Su->>Q: send to the steward's Run, a question for the owner
  Q->>St: typed wake, then check
  St->>O: the question
  O->>St: the answer, sent on with the time
  St->>Q: send to the supervisor's Run, steward answer to the id
  Q->>Su: typed wake
  Su->>Q: terminal create, job line, for each verify command
  Q->>J: runs koryph job
  Su->>Q: terminal wait --for exit
  Su->>J: reads koryph's record, as Orca's exitCode is always 0
```

A worker is a role that writes and runs in Claude Code and that the supervisor has no sub-agent for, handed a Task; a recorded job is a command line, such as a
`verify:` command, a role that runs once in Codex or Grok, or the reviewer with `orca.reviewer = "job"`.
Sources: `assets/docs/orca-steward.md`, `assets/docs/orca.md`, `assets/roles/supervisor.md`,
`docs/decisions/0002-orca.md`.
