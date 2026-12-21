---
issue: none
spec: specs/project.md
status: approved
size: 1
files:
  - README.md
  - docs/dev/architecture.md
  - docs/dev/security.md
  - docs/decisions/README.md
  - docs/decisions/0001-reboot.md
  - docs/decisions/0003-project-assets.md
  - docs/decisions/0004-engine.md
  - docs/user/install.md
  - docs/user/README.md
  - specs/project.md
skills: []
verify:
  - make lint
  - make site-build
  - node --input-type=module -e 'import {readFileSync} from "node:fs"; const s=process.cwd()+"/site/node_modules/"; const p=(await import(s+"dompurify/dist/purify.es.mjs")).default; Object.assign(p,{addHook(){},removeHook(){},removeHooks(){},sanitize:(t)=>t}); const m=(await import(s+"mermaid/dist/mermaid.core.mjs")).default; const b=[...readFileSync(process.argv[1],"utf8").matchAll(/^```mermaid\n([\s\S]*?)^```$/gm)].map((x)=>x[1]); for (const d of b) await m.parse(d); const k=b.map((d)=>d.split(/\s/)[0]).join(","); console.log(k); if (k!=="flowchart,flowchart,flowchart,flowchart,sequenceDiagram,sequenceDiagram") process.exit(1); const e=new Set((b[3]||"").match(/\bE[0-9]+\b/g)); console.log(e.size); if (e.size!==31) process.exit(1)' docs/dev/architecture.md
  - if grep -q -e 'v0.1.0' -e 'built from this tree' -e 'signals the supervisor when' README.md; then exit 1; fi; grep -q "koryph's last release" README.md && grep -q 'docs/decisions/0007-cockpit-hosts.md' README.md && grep -q '(docs/user/orca.md)' README.md
  - if grep -q -i 'thin layer' docs/dev/architecture.md; then exit 1; fi; grep -q '^## Why koryph beside Orca, Rex and the harnesses$' docs/dev/architecture.md && grep -q '^## Components and what passes between them$' docs/dev/architecture.md && grep -qxF '1. **An engine that adds what is lacking.** koryph supplies the development process and the rules' docs/dev/architecture.md
  - test "$(grep -c '^| E[0-9][0-9]* ' docs/dev/architecture.md)" -eq 31 && for n in $(seq 1 31); do test "$(grep -c "^| E$n " docs/dev/architecture.md)" -eq 1 || exit 1; done
  - grep -qxF '  hook & workflow & release & doctor & job & format & roles & setup --> cli --> main[cmd/koryph]' docs/dev/architecture.md
  - for r in 0001-reboot 0002-orca 0004-engine; do grep -Eq "^\| \[$r\.md\]\($r\.md\) .*\| accepted; amended +\|$" docs/decisions/README.md || exit 1; done
  - if grep -r -q -F -e 'The spike rejects Orca' -e '1.25 per shell line' docs/decisions; then exit 1; fi; has() { tr '\n' ' ' < "$1" | tr -s ' ' | grep -q -F -e "$2"; }; o="Outcome (2026-12-21)$(printf '\072')"; a=docs/decisions/0003-project-assets.md; has $a "$o koryph is public ([0004](0004-engine.md)), so updating needs no credentials." && has $a "$o it has two modules under [0010](0010-dependencies-and-command-line.md), and 0004 holds its size to [N3](../../specs/project.md#non-functional-requirements-for-all-of-koryph)." && has $a "$o koryph is public; a release is a signed tag of source that a project builds through its flake, and no binary is published ([0004](0004-engine.md))." && has docs/decisions/0004-engine.md "$o koryph is public and taken through Nix only; package-manager builds stay a later goal, as the table above says." && grep -Eq 'amended 2026-12-21. the quality target was met at 1\.1\.0 \(2026-12-19\), as the owner answered on 2026-12-21, so' docs/decisions/0004-engine.md
  - has() { tr '\n' ' ' < "$1" | tr -s ' ' | grep -q -F -e "$2"; }; for p in 'Shell commands that name `~/.config/koryph/` are denied too.' 'denies `git reset --hard`, `npx`, `sudo`,' 'a bare `sh`, `bash` or `zsh` and each with `-`, `-s`, `-e` or `-eu`,' 'reading `.env` files, editing `.koryph/`,' '`git update-ref` and signing or skipping hooks in `git commit`.' 'asks before `curl` and `wget`'; do has docs/dev/security.md "$p" || exit 1; done
  - has() { tr '\n' ' ' < "$1" | tr -s ' ' | grep -q -F -e "$2"; }; if has specs/project.md 'builds for `aarch64-linux`'; then exit 1; fi; has specs/project.md 'Its flake also declares `aarch64-linux`; building and testing there is a later goal.' && tr '\n' ' ' < specs/project.md | grep -q 'planned. building and testing on `aarch64-linux`, which the flake declares'
  - has() { tr '\n' ' ' < "$1" | tr -s ' ' | grep -q -F -e "$2"; }; has docs/user/install.md '`koryph completion bash` or `koryph completion zsh` prints a completion script; load it with `source <(koryph completion zsh)`, in zsh after `compinit`.' && has docs/user/README.md '](../dev/architecture.md#components-and-what-passes-between-them)'
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0202: documentation brought up to date, and the component map

Before the next release the pages must say what `main` does, and a maintainer must see in one place how koryph
relates to the harnesses, the cockpit hosts, git, Nix, the tracker and GitHub, and what passes between them. This
plan corrects pages only and adds a section on why koryph exists and a component map to `docs/dev/architecture.md`.
Every finding below was checked against `main` at `b22df8f`.

## Decided before this plan

- **By the owner,** each answer typed in the coordinating Claude Code session on 2026-12-21. No time was recorded
  for any of them.
  - Principle 1: asked "How should koryph's first principle describe itself?", the owner chose "Engine adding what's
    lacking" and wrote: "Engine adding what's lacking -- we can describe why we need koryph in addition to Orca, Rex,
    etc. koryph supplies the SDLC processes and other opinions that drive our development. Understand how koryph adds
    differentiation and accelerates the usage of Orca, Rex and other tools when starting and building within a
    project."
  - 0004's adoption rule: asked "Has koryph met that target, so the page can say so with a date?", the owner chose
    "Met, as of 1.1.0" (the option's text: "Record it as satisfied with the 1.1.0 release on 2026-12-19.").
  - `aarch64-linux`: asked whether koryph was ever built there, the owner answered: "It has not been built but is
    aspirational." The plan reads it as: the flake declares the system, and building there is a later goal.
  - The diagram's place: the owner chose "Both pages" (the option's text: "In the maintainers' architecture page,
    with a link from the user docs index.").
- **By the planner, open to the owner's change:**
  - 0001's first revisit trigger ("The spike rejects Orca") is dropped.
  - 0004's port-ratio trigger ("1.25 per shell line") is dropped: the port ended with the cutover.
  - The fired triggers of 0003 and 0004 get their outcome recorded in place, in each record; no new decision.
  - Principle 1 keeps its existing scope: "a feature Orca gains later is dropped" stays about Orca, and is not widened
    to every tool.
  - The "why" section says what koryph supplies and what its code and pages show; it claims no speed-up, since nothing
    measured one.
  - The tracker stays unnamed in the map ("the tracker command the project names"): koryph is generic.
  - The baseline's missing deny for `koryph host NAME on|off` is out of scope (see Risks).

## Why two plans

Approved plan 0200 is open and lists `plans/0200-live-runs.md`, `assets/docs/orca-steward.md`, `assets/docs/rex.md`,
`docs/decisions/0006-onboarding-steward.md`, `docs/decisions/0007-cockpit-hosts.md`, `docs/user/config.md`,
`docs/user/orca.md`, `specs/engine.md`, `specs/onboarding.md` and `specs/orca.md`. Plans whose `files:` overlap never
run at the same time, and 0200's recorded runs may change those very pages. So:

- **0202 (this plan)** touches only files 0200 does not list.
- **0203 (follow-on, drafted after 0200 merges)** takes the rows marked "0203" below and re-audits the files 0200
  changed.

Size is not the reason: both are page-only. Disjoint files do not lift the limit of one supervisor at a time in a
project (see Risks).

## Not touched: installed pages

No file under `assets/` changes. `TestBudget` puts the supervisor's start at 32,656 of 32,768 bytes, so any added byte
to `assets/AGENTS.md`, `assets/docs/review.md`, `assets/docs/orca.md` or `assets/roles/supervisor.md` risks failing it.
No stale sentence was found in an installed page that 0200 does not already list; the component map lives in
`docs/dev/`, which is not installed.

## What is stale

| Page                                        | Sentence or section                                                                                                                                                                                             | What the code or pages say                                                                                                                                                                                                                                                                                                                                                            | Remedy (exact text in the steps)                                                           | Plan |
| ------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ | ---- |
| `README.md` L10-12                          | "`v0.1.0` is its first release; plans/ show what comes next."                                                                                                                                                   | True of history, but `VERSION` is `1.1.0` and `flake.nix` L9 pins `v1.1.0`; the sentence reads as the current state                                                                                                                                                                                                                                                                   | Drop the clause                                                                            | 0202 |
| `README.md` L14-16                          | Running jobs under Orca ... "**Status:** planned"                                                                                                                                                               | The supervisor under Orca has recorded runs (plans 0128, 0181; `docs/user/orca.md`). Still open there: the steward in Orca, orca AC19's recorded run, the steps `docs/user/orca.md` marks planned, and the limits in `assets/docs/orca.md`. Orca and Rex are optional hosts (0007)                                                                                                    | One sentence linking 0007 and the user guide; no status claim, which the linked pages own  | 0202 |
| `README.md` L21                             | `nix develop   # the pinned toolchain and koryph built from this tree`                                                                                                                                          | `flake.nix` L8-9, L88: the dev shell runs koryph's last release                                                                                                                                                                                                                                                                                                                       | "koryph's last release"                                                                    | 0202 |
| `docs/dev/architecture.md` L7, principle 1  | "why it is a thin layer"; "**A thin layer over Orca.** ..."                                                                                                                                                     | 0001 amended 2026-12-18: koryph is the Go engine of 0004; 0007: Orca is one optional host; `specs/project.md` L29-31: none required                                                                                                                                                                                                                                                   | Principle 1 as the owner decided; the opening line links the new "why" section             | 0202 |
| `docs/dev/architecture.md` first diagram    | Engine, dev shell, guards, compute runner only                                                                                                                                                                  | No harness, Orca, Rex, GitHub, tracker or signing key appears, though the code reaches each (edges below)                                                                                                                                                                                                                                                                             | Keep it as the build view; add the component map and two sequences                         | 0202 |
| `docs/dev/architecture.md` "Packages"       | `hook & workflow & release & doctor & job & format --> cli`                                                                                                                                                     | `go list`: `cli` also imports `roles` and `setup`                                                                                                                                                                                                                                                                                                                                     | Add `roles` and `setup` to that line                                                       | 0202 |
| `docs/dev/security.md` "Agent permissions"  | The Claude baseline "denies ... and asks before editing `AGENTS.md` or harness settings"                                                                                                                        | `assets/harness/claude/settings.json` also denies `git reset --hard`, `npx`, `sudo`, a bare `sh`, `bash` or `zsh` and each with `-`, `-s`, `-e` or `-eu`, shell commands naming `~/.config/koryph/` (none for `~/.ssh`, which only a read rule covers), reading `.env*`, editing `/.koryph/`, `git update-ref`, `git commit -S`, `--gpg-sign`, `-n`; it asks before `curl` and `wget` | Name those groups in two sentences; the file owns the patterns                             | 0202 |
| `docs/decisions/README.md` 0002 row         | Status cell empty                                                                                                                                                                                               | `0002-orca.md` L7: accepted 2026-12-05, amended twice 2026-12-10                                                                                                                                                                                                                                                                                                                      | `accepted; amended`                                                                        | 0202 |
| `docs/decisions/README.md` 0001, 0004 rows  | `accepted`                                                                                                                                                                                                      | Both records: "accepted; amended 2026-12-18"                                                                                                                                                                                                                                                                                                                                          | `accepted; amended`                                                                        | 0202 |
| `docs/decisions/0001-reboot.md` "Revisit"   | "The spike rejects Orca, or a plan needs machinery this decision rules out."                                                                                                                                    | The spike (plan 0000) is done; 0002 accepted Orca and 0007 made it optional                                                                                                                                                                                                                                                                                                           | Keep only the second trigger (planner)                                                     | 0202 |
| `docs/decisions/0003-project-assets.md`     | Consequence "Updating needs the CLI, which needs access to this repository while it is private"; revisit "more than one dependency or about 1,500 lines" and "koryph becomes public: add downloadable binaries" | koryph is public (0004; `specs/project.md` L33). A release is a signed source tag, no binary (`internal/release/release.go` `Release`; `specs/project.md` L26). Two modules (0010); product 10,952 lines (`koryph stats`), held to N3                                                                                                                                                 | An outcome sentence on each of the three bullets (planner); status line unchanged          | 0202 |
| `docs/decisions/0004-engine.md` "Revisit"   | "koryph becomes public: add package-manager builds."                                                                                                                                                            | Public; 0004's own table keeps OS package managers as a later goal; `specs/engine.md` out of scope: "Package-manager builds outside Nix"                                                                                                                                                                                                                                              | An outcome sentence: public, Nix only, package-manager builds still a later goal (planner) | 0202 |
| `docs/decisions/0004-engine.md` "Revisit"   | "A plan's Go lines pass 1.25 per shell line they replace. ..."                                                                                                                                                  | The port ended at the cutover (plan 0052); no shell line is left to replace                                                                                                                                                                                                                                                                                                           | Drop the bullet (planner)                                                                  | 0202 |
| `docs/decisions/0004-engine.md` status line | The table row "No other project adopts koryph until it meets its quality target ..."                                                                                                                            | The owner's answer of 2026-12-21 (see "Decided before this plan"): met at 1.1.0 (2026-12-19)                                                                                                                                                                                                                                                                                          | An amendment on the status line, attributed to the owner; the row stays as the choice made | 0202 |
| `docs/user/README.md`                       | No page shows how koryph relates to Orca, Rex and the harnesses                                                                                                                                                 | The map is new (step 1)                                                                                                                                                                                                                                                                                                                                                               | One index row                                                                              | 0202 |
| `docs/user/install.md`                      | No mention of `koryph completion`                                                                                                                                                                               | `internal/cli/commands.go` "completion": prints the bash or zsh script; `source <(koryph completion SHELL)`, in zsh after `compinit`                                                                                                                                                                                                                                                  | One sentence under "Entering the dev shell"                                                | 0202 |
| `specs/project.md` L35-36                   | "It also builds for `aarch64-linux`, where it is not tested yet."                                                                                                                                               | `flake.nix` L14-18 declares the system; nothing on `main` records a build there; the owner: never built                                                                                                                                                                                                                                                                               | "Its flake also declares `aarch64-linux`; building and testing there is a later goal."     | 0202 |
| `specs/project.md` N1                       | "**Status:** planned: `aarch64-linux`"                                                                                                                                                                          | As above                                                                                                                                                                                                                                                                                                                                                                              | "**Status:** planned: building and testing on `aarch64-linux`, which the flake declares"   | 0202 |
| `specs/engine.md` L718                      | Out of scope: "Windows."                                                                                                                                                                                        | Compatible with `specs/project.md` L36 ("a later goal"), but silent on `specs/project-assets.md` L35 (nothing may block it)                                                                                                                                                                                                                                                           | "Windows, a later goal of [project](project.md): nothing here may block it."               | 0203 |
| `specs/engine.md` L583                      | AC3 "**Status:** planned: `aarch64-linux`"                                                                                                                                                                      | Same as N1                                                                                                                                                                                                                                                                                                                                                                            | Same wording as N1                                                                         | 0203 |

Checked and found current: architecture principle 5 (doctor reads a copy of Orca's store, setup reads its runtime file
and calls its socket, nothing writes Orca's files: `internal/doctor/orca.go`); the twelve package groups;
`docs/dev/testing.md` targets; `docs/dev/context.md` (no nested `AGENTS.md` exists, so "planned" holds);
`docs/user/install.md` "Entering the dev shell" against `internal/setup/setup.go`.

## The edges

Each edge, what passes, the condition it holds under, and its source. "Code" is koryph's binary; "page" is an installed
page a role's agent follows. The drawing labels all 31; Diagrams 2 and 3 show the order of E16 and E22 to E28.

| #   | From → to                     | What passes                                                                                                                                                                                                                                                                                            | Source                                                                                                                                                            |
| --- | ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| E1  | Nix → koryph                  | the release, a flake input pinned by `flake.lock`; `koryph` on `PATH`                                                                                                                                                                                                                                  | code: `flake.nix` L9, L88; page: `docs/user/install.md` "The flake"                                                                                               |
| E2  | Nix dev shell → koryph        | the shell hook runs `koryph enter`                                                                                                                                                                                                                                                                     | code: `flake.nix` shellHook                                                                                                                                       |
| E3  | koryph → `.koryph/`           | the embedded rules, roles, docs, harness baseline and `koryph.mk`, with `.koryph/VERSION`; `/.koryph/` added to `info/exclude`                                                                                                                                                                         | code: `internal/setup/setup.go` `Enter`                                                                                                                           |
| E4  | harness → `.koryph/`          | files read by path: Codex and Grok load `AGENTS.md`, Claude Code through `CLAUDE.md`'s import; `AGENTS.md` points to `.koryph/AGENTS.md`                                                                                                                                                               | page: `docs/user/install.md` L80-89; code: `internal/doctor/doctor.go` `pointer`                                                                                  |
| E5  | koryph → git                  | `koryph setup` writes each absent hook of five as `exec koryph hook <name> "$@"`                                                                                                                                                                                                                       | code: `internal/setup/setup.go` `InstallHooks` L96-100, `hookCall`                                                                                                |
| E6  | git → koryph                  | hook calls (`pre-commit`, `commit-msg`, `pre-push`, `pre-applypatch`, `applypatch-msg`); a non-zero exit refuses                                                                                                                                                                                       | code: `internal/cli/hooks.go`                                                                                                                                     |
| E7  | koryph → git                  | on a `plan/<slug>` branch only: a `Plan:` trailer, and an `Issue:` trailer unless the plan's issue is `none`                                                                                                                                                                                           | code: `internal/hook/hooks.go` L63-107                                                                                                                            |
| E8  | koryph → gitleaks             | the staged changes at pre-commit; commit ranges at pre-push, before `koryph remote` sends a bundle to a host other than `local`, and on the bootstrap commit; exit 99 is a finding                                                                                                                     | code: `internal/hook/precommit.go` L37, `internal/hook/hooks.go` L173, `internal/job/remote.go`, `internal/doctor/onboard.go`; `internal/git/git.go` `SecretScan` |
| E9  | signing key → git             | `koryph approve` commits with `-c gpg.format=ssh -c user.signingkey=<key> commit -S`; the key is `PLAN_SIGNING_KEY` when set, else git's `user.signingkey`                                                                                                                                             | code: `internal/workflow/approve.go` L156; `internal/git/git.go` `SigningKey` L181                                                                                |
| E10 | git → koryph                  | signature status (`%G?`) against `trust/approvers` as an allowed-signers file; `trust/delegates` also count when `autonomy.<step>` is `delegate`, no file reaches a protected path and the merge is not over size                                                                                      | code: `internal/git/git.go` `SignedBy`, `withSigners`; `internal/plan/plan.go` `RequireSigned` L194-215                                                           |
| E11 | koryph → GitHub               | `koryph push`: `git fetch origin`, then `git push origin <main id>:<main ref>`; with `autonomy.push = "owner"` the owner confirms on the terminal or with `CONFIRM`                                                                                                                                    | code: `internal/workflow/push.go` L42, L74-80; `internal/report/report.go` `Confirm`                                                                              |
| E12 | koryph → GitHub               | `koryph release`: a signed tag `v<version>`, then `git push origin refs/tags/<tag>`                                                                                                                                                                                                                    | code: `internal/release/release.go` L78, L92                                                                                                                      |
| E13 | GitHub → koryph               | `koryph outdated`: release tags from `git ls-remote`; `koryph stats`: main against the local remote-tracking ref of `origin`, as last fetched                                                                                                                                                          | code: `internal/release/outdated.go`; `internal/release/stats.go`                                                                                                 |
| E14 | koryph → Nix, git, GitHub     | `koryph upgrade`: `nix flake lock`, then a `build(deps)` commit; `koryph onboard`: writes absent files, commits, pushes once the owner confirms, then `nix develop --command koryph setup`, `doctor`, `role onboarder`                                                                                 | code: `internal/release/upgrade.go` L119-137; `internal/doctor/onboard.go` L630-721                                                                               |
| E15 | user settings → koryph        | `$XDG_CONFIG_HOME/koryph`, else `~/.config/koryph`: the harness and model per role, `[orca]` keys; the host pool is its `hosts` file                                                                                                                                                                   | code: `internal/cli/command.go` L45; `internal/roles/roles.go` `Settings`; `internal/job/remote.go` `Places` L44-47                                               |
| E16 | koryph → harness              | `koryph role` becomes (exec) `claude --agents <JSON> --agent koryph-<role>` \[`--settings` sandbox\] \[`--print`\] [prompt], `codex [exec] --sandbox ...` or `grok --sandbox ... [--single]`; environment inherited                                                                                    | code: `internal/roles/roles.go` `argv`, `start`                                                                                                                   |
| E17 | koryph → harness              | with `orca.enabled`, a line in the supervisor's instructions giving `orca.supervisor_approves`                                                                                                                                                                                                         | code: `internal/roles/roles.go` L446-448                                                                                                                          |
| E18 | koryph → job record           | `koryph job`: the line in its own process group, without `CONFIRM`, `OVERSIZE` and make's variables; commit, status and output under git's common directory, `koryph/jobs`                                                                                                                             | code: `internal/job/job.go`                                                                                                                                       |
| E19 | koryph → compute host         | `koryph remote`: a `git bundle` of `HEAD` and main into the job script, over `ssh` to a host, or a local shell for the host `local`; slots locked under `$XDG_CACHE_HOME/koryph/slots`, else `~/.cache/koryph/slots`                                                                                   | code: `internal/job/remote.go` `job` L180-203, `Places`                                                                                                           |
| E20 | koryph → Orca                 | with `orca.enabled`, `koryph doctor`: `orca status --json`, `orca repo list --json`, `sqlite3` on a copy of Orca's settings store, `ps` for bypass flags; the minimum version from `orca-versions.toml`                                                                                                | code: `internal/doctor/doctor.go` L100; `internal/doctor/orca.go` `orcaChecks`                                                                                    |
| E21 | koryph → Orca                 | with `orca.enabled` and `orca.configure`, `koryph setup`: `settings.getAgentLaunch` and `settings.mutateAgentLaunch` on the runtime's unix socket, endpoint and token from `orca-runtime.json`                                                                                                         | code: `internal/doctor/orca.go` `ConfigureOrca`, `orcaCall`                                                                                                       |
| E22 | supervisor → Orca             | `orca orchestration run-create`, `task-create`, `worker-start`, `reply`, `send`, `task-update`; `approve` and `deny` only while `orca.supervisor_approves` is on; `orca terminal create`, `wait`, `read`, `close`                                                                                      | page: `assets/docs/orca.md` table, rule 12                                                                                                                        |
| E23 | Orca → supervisor, steward    | text typed into the terminal: `You have <n> orchestration message` and a `check` command; for the steward, planned                                                                                                                                                                                     | page: `assets/docs/orca.md` "Be woken"; `assets/docs/orca-steward.md` "Be woken"                                                                                  |
| E24 | worker → Orca → supervisor    | mail: `ask`, `worker_done`, a permission prompt as an `escalation`                                                                                                                                                                                                                                     | page: `assets/docs/orca.md` diagram, rule 12                                                                                                                      |
| E25 | Orca → supervisor             | `terminal wait --for exit`: `exitCode` always 0, so a job's result is koryph's record (E18)                                                                                                                                                                                                            | page: `assets/docs/orca.md` "Wait for a job"; `docs/decisions/0002-orca.md`                                                                                       |
| E26 | supervisor ↔ steward via Orca | handoff mail to `run:<id>`: a report or a question, and `steward: answer to <message>`; planned                                                                                                                                                                                                        | page: `assets/docs/orca-steward.md`                                                                                                                               |
| E27 | steward → Rex                 | `rex run`, `send` and `send-key enter` (terminal input), `block call program_status`, `block ls`, `events`, `capture` (screen), `wait` (exits with the child's status), `whoami`; `--autostart=false` and `REX_SERVER` unset on each; a command aimed at a pane names it by `-s` and its full block id | page: `assets/docs/rex.md`                                                                                                                                        |
| E28 | supervisor → Rex → steward    | typed text starting `From supervisor <slug>:`                                                                                                                                                                                                                                                          | page: `assets/docs/rex.md` "A supervisor's first task"                                                                                                            |
| E29 | steward, onboarder → tracker  | the read-only tracker command the project names; its output only                                                                                                                                                                                                                                       | page: `assets/roles/steward.md` L26; `assets/roles/onboarder.md` L35-43                                                                                           |
| E30 | owner → harness, koryph       | a person, not code: the owner types into the steward's pane or terminal; runs the owner-only commands. In Claude Code the baseline denies `approve`, `merge`, `push`, `setup`, `onboard`, `release` to agents; a project may drop the rules of a step `[autonomy]` delegates                           | page: `assets/docs/rex.md` "Steer", `assets/docs/terminal.md`; code: `assets/harness/claude/settings.json`; page: `docs/dev/security.md`                          |
| E31 | GitHub → Actions → Pages      | GitHub's own workflow, drawn with a circle end; koryph's own repository only: a push to `main` runs `nix develop --command make site-build` and publishes `site/dist`                                                                                                                                  | code: `.github/workflows/site.yml`                                                                                                                                |

## Steps

One commit per step. Run `koryph fmt` on each changed file. The text below is exact; `koryph fmt` may re-pad tables
and the checks allow for that.

1. **Why koryph, and the component map.** `docs/dev/architecture.md`:

   - the opening line: "why it is a thin layer:\\n[decision 0001](../decisions/0001-reboot.md)." becomes "why it exists
     beside Orca, Rex and the harnesses:\\n[below](#why-koryph-beside-orca-rex-and-the-harnesses)."

   - principle 1 becomes:

     ```markdown
     1. **An engine that adds what is lacking.** koryph supplies the development process and the rules
        that govern it; what Orca, Rex and the harnesses already do, it uses. A feature Orca gains later is
        dropped from koryph.
     ```

   - the packages diagram's line becomes `  hook & workflow & release & doctor & job & format & roles & setup --> cli --> main[cmd/koryph]`.

   - at the end of the page, this text; its edge table is the one above without line numbers:

````markdown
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
stops leaves no status in its record.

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
  end
  GH[GitHub<br/>origin, release tags]
  GA[GitHub Actions and Pages<br/>koryph's own repository]
  CH[compute hosts]
  N -->|E1 flake input, E2 koryph enter| K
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

| #   | From → to                     | What passes                                                                                                                                                                                                                      | Source                                                                                                    |
| --- | ----------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| E1  | Nix → koryph                  | the release, a flake input pinned by `flake.lock`; `koryph` on `PATH`                                                                                                                                                            | code: `flake.nix`; page: `docs/user/install.md` "The flake"                                       |
| E2  | Nix dev shell → koryph        | the shell hook runs `koryph enter`                                                                                                                                                                                               | code: `flake.nix` shellHook                                                                               |
| E3  | koryph → `.koryph/`           | the embedded rules, roles, docs, harness baseline and `koryph.mk`, with `.koryph/VERSION`; `/.koryph/` added to `info/exclude`                                                                                                   | code: `internal/setup/setup.go` `Enter`                                                                   |
| E4  | harness → `.koryph/`          | files read by path: Codex and Grok load `AGENTS.md`, Claude Code through `CLAUDE.md`'s import; `AGENTS.md` points to `.koryph/AGENTS.md`                                                                                        | page: `docs/user/install.md`; code: `internal/doctor/doctor.go` `pointer`                          |
| E5  | koryph → git                  | `koryph setup` writes each absent hook of five as `exec koryph hook <name> "$@"`                                                                                                                                                 | code: `internal/setup/setup.go` `InstallHooks`, `hookCall`                                       |
| E6  | git → koryph                  | hook calls (`pre-commit`, `commit-msg`, `pre-push`, `pre-applypatch`, `applypatch-msg`); a non-zero exit refuses                                                                                                                 | code: `internal/cli/hooks.go`                                                                             |
| E7  | koryph → git                  | on a `plan/<slug>` branch only: a `Plan:` trailer, and an `Issue:` trailer unless the plan's issue is `none`                                                                                                                    | code: `internal/hook/hooks.go`                                                                    |
| E8  | koryph → gitleaks             | the staged changes at pre-commit; commit ranges at pre-push, before `koryph remote` sends a bundle to a host other than `local`, and on the bootstrap commit; exit 99 is a finding                                                                            | code: `internal/hook/precommit.go`, `internal/hook/hooks.go`, `internal/job/remote.go`, `internal/doctor/onboard.go`; `internal/git/git.go` `SecretScan` |
| E9  | signing key → git             | `koryph approve` commits with `-c gpg.format=ssh -c user.signingkey=<key> commit -S`; the key is `PLAN_SIGNING_KEY` when set, else git's `user.signingkey`                                                                     | code: `internal/workflow/approve.go`; `internal/git/git.go` `SigningKey`                       |
| E10 | git → koryph                  | signature status (`%G?`) against `trust/approvers` as an allowed-signers file; `trust/delegates` also count when `autonomy.<step>` is `delegate`, no file reaches a protected path and the merge is not over size              | code: `internal/git/git.go` `SignedBy`, `withSigners`; `internal/plan/plan.go` `RequireSigned` |
| E11 | koryph → GitHub               | `koryph push`: `git fetch origin`, then `git push origin <main id>:<main ref>`; with `autonomy.push = "owner"` the owner confirms on the terminal or with `CONFIRM`                                                              | code: `internal/workflow/push.go`; `internal/report/report.go` `Confirm`                      |
| E12 | koryph → GitHub               | `koryph release`: a signed tag `v<version>`, then `git push origin refs/tags/<tag>`                                                                                                                                              | code: `internal/release/release.go`                                                              |
| E13 | GitHub → koryph               | `koryph outdated`: release tags from `git ls-remote`; `koryph stats`: main against the local remote-tracking ref of `origin`, as last fetched                                                                                    | code: `internal/release/outdated.go`; `internal/release/stats.go`                                         |
| E14 | koryph → Nix, git, GitHub     | `koryph upgrade`: `nix flake lock`, then a `build(deps)` commit; `koryph onboard`: writes absent files, commits, pushes once the owner confirms, then `nix develop --command koryph setup`, `doctor`, `role onboarder`            | code: `internal/release/upgrade.go`; `internal/doctor/onboard.go`                       |
| E15 | user settings → koryph        | `$XDG_CONFIG_HOME/koryph`, else `~/.config/koryph`: the harness and model per role, `[orca]` keys; the host pool is its `hosts` file                                                                                            | code: `internal/cli/command.go`; `internal/roles/roles.go` `Settings`; `internal/job/remote.go` `Places` |
| E16 | koryph → harness              | `koryph role` becomes (exec) `claude --agents <JSON> --agent koryph-<role>` [`--settings` sandbox] [`--print`] [prompt], `codex [exec] --sandbox ...` or `grok --sandbox ... [--single]`; environment inherited               | code: `internal/roles/roles.go` `argv`, `start`                                                           |
| E17 | koryph → harness              | with `orca.enabled`, a line in the supervisor's instructions giving `orca.supervisor_approves`                                                                                                                                   | code: `internal/roles/roles.go`                                                                  |
| E18 | koryph → job record           | `koryph job`: the line in its own process group, without `CONFIRM`, `OVERSIZE` and make's variables; commit, status and output under git's common directory, `koryph/jobs`                                                     | code: `internal/job/job.go`                                                                               |
| E19 | koryph → compute host         | `koryph remote`: a `git bundle` of `HEAD` and main into the job script, over `ssh` to a host, or a local shell for the host `local`; slots locked under `$XDG_CACHE_HOME/koryph/slots`, else `~/.cache/koryph/slots`                                          | code: `internal/job/remote.go` `job`, `Places`                                                   |
| E20 | koryph → Orca                 | with `orca.enabled`, `koryph doctor`: `orca status --json`, `orca repo list --json`, `sqlite3` on a copy of Orca's settings store, `ps` for bypass flags; the minimum version from `orca-versions.toml`                         | code: `internal/doctor/doctor.go`; `internal/doctor/orca.go` `orcaChecks`                            |
| E21 | koryph → Orca                 | with `orca.enabled` and `orca.configure`, `koryph setup`: `settings.getAgentLaunch` and `settings.mutateAgentLaunch` on the runtime's unix socket, endpoint and token from `orca-runtime.json`                                 | code: `internal/doctor/orca.go` `ConfigureOrca`, `orcaCall`                                               |
| E22 | supervisor → Orca             | `orca orchestration run-create`, `task-create`, `worker-start`, `reply`, `send`, `task-update`; `approve` and `deny` only while `orca.supervisor_approves` is on; `orca terminal create`, `wait`, `read`, `close`               | page: `assets/docs/orca.md` table, rule 12                                                                |
| E23 | Orca → supervisor, steward    | text typed into the terminal: `You have <n> orchestration message` and a `check` command; for the steward, planned                                                                                                              | page: `assets/docs/orca.md` "Be woken"; `assets/docs/orca-steward.md` "Be woken"                          |
| E24 | worker → Orca → supervisor    | mail: `ask`, `worker_done`, a permission prompt as an `escalation`                                                                                                                                                               | page: `assets/docs/orca.md` diagram, rule 12                                                              |
| E25 | Orca → supervisor             | `terminal wait --for exit`: `exitCode` always 0, so a job's result is koryph's record (E18)                                                                                                                                     | page: `assets/docs/orca.md` "Wait for a job"; `docs/decisions/0002-orca.md`                               |
| E26 | supervisor ↔ steward via Orca | handoff mail to `run:<id>`: a report or a question, and `steward: answer to <message>`; planned                                                                                                                                 | page: `assets/docs/orca-steward.md`                                                                       |
| E27 | steward → Rex                 | `rex run`, `send` and `send-key enter` (terminal input), `block call program_status`, `block ls`, `events`, `capture` (screen), `wait` (exits with the child's status), `whoami`; `--autostart=false` and `REX_SERVER` unset on each; a command aimed at a pane names it by `-s` and its full block id | page: `assets/docs/rex.md`                                                                                |
| E28 | supervisor → Rex → steward    | typed text starting `From supervisor <slug>:`                                                                                                                                                                                    | page: `assets/docs/rex.md` "A supervisor's first task"                                                    |
| E29 | steward, onboarder → tracker  | the read-only tracker command the project names; its output only                                                                                                                                                                 | page: `assets/roles/steward.md`; `assets/roles/onboarder.md`                                   |
| E30 | owner → harness, koryph       | a person, not code: the owner types into the steward's pane or terminal; runs the owner-only commands. In Claude Code the baseline denies `approve`, `merge`, `push`, `setup`, `onboard`, `release` to agents; a project may drop the rules of a step `[autonomy]` delegates | page: `assets/docs/rex.md` "Steer", `assets/docs/terminal.md`; code: `assets/harness/claude/settings.json`; page: `docs/dev/security.md` |
| E31 | GitHub → Actions → Pages      | koryph's own repository only: a push to `main` runs `nix develop --command make site-build` and publishes `site/dist`                                                                                                           | code: `.github/workflows/site.yml`                                                                        |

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
its full block id, while `whoami` names neither and `run`, `block ls` and `events` name only the session. In Codex or Grok the hand-over waits for the role's ready reply on `capture` instead of the first idle; the page
marks that **Status:** planned.
Sources: `assets/roles/steward.md`, `assets/docs/rex.md`, `internal/roles/roles.go`, `flake.nix`.

### A supervisor in Orca asks the steward

**Status:** planned: no recorded run has shown a steward in Orca.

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
````

Sources of the "why" section, bullet by bullet: `assets/docs/workflow.md`; `internal/workflow/approve.go`,
`internal/plan/plan.go` `RequireSigned`, `internal/hook/hooks.go`, `internal/hook/precommit.go`,
`internal/workflow/merge.go` L178-189, `assets/docs/workflow.md#autonomy`; `internal/roles/roles.go` `argv`,
`docs/dev/security.md` "Known limits"; `internal/job/job.go`, `docs/decisions/0002-orca.md` table;
`internal/doctor/onboard.go` `Onboard`, `publish`, `assets/roles/steward.md`; `assets/docs/rex.md`,
`assets/docs/orca.md`, `assets/docs/orca-steward.md`, `assets/docs/terminal.md`, `internal/doctor/orca.go`;
`internal/roles/guides.go`, `internal/cli/budget_test.go` (guides load for the implementer and reviewer),
`internal/job/remote.go`.

`docs/user/README.md`, a row after "Running under Orca":
`| [How koryph fits with Orca, Rex and your harnesses](../dev/architecture.md#components-and-what-passes-between-them) | Choosing a cockpit host or harness, or tracing what passes between them |`

2. **README.**

   - "`v0.1.0` is its first release; [plans/](plans/) show what comes next." becomes "[plans/](plans/) show what comes
     next."
   - The Orca paragraph becomes: "Orca and Rex are optional cockpit hosts that show each session
     ([decision](docs/decisions/0007-cockpit-hosts.md)); a supervisor under Orca: [user guide](docs/user/orca.md)."
   - "koryph built from this tree" becomes "koryph's last release".

3. **Decisions.**

   - `docs/decisions/README.md`: the Status cells of 0001, 0002 and 0004 become `accepted; amended`.
   - `0001-reboot.md`, "Revisit when": "A plan needs machinery this decision rules out."
   - `0003-project-assets.md`, three bullets each gain a sentence:
     - after "while it is private.": "Outcome (2026-12-21): koryph is public ([0004](0004-engine.md)), so updating
       needs no credentials."
     - after "passes about 1,500 lines.": "Outcome (2026-12-21): it has two modules under
       [0010](0010-dependencies-and-command-line.md), and 0004 holds its size to
       [N3](../../specs/project.md#non-functional-requirements-for-all-of-koryph)."
     - after "add downloadable binaries.": "Outcome (2026-12-21): koryph is public; a release is a signed tag of
       source that a project builds through its flake, and no binary is published ([0004](0004-engine.md))."
   - `0004-engine.md`:
     - the bullet "A plan's Go lines pass 1.25 per shell line they replace. ..." is removed, all four lines.
     - after "add package-manager builds.": "Outcome (2026-12-21): koryph is public and taken through Nix only;
       package-manager builds stay a later goal, as the table above says."
     - the status line, after "standalone role session itself", on the same line: "; amended 2026-12-21: the quality
       target was met at 1.1.0 (2026-12-19), as the owner answered on 2026-12-21, so other projects may adopt
       koryph."

4. **Security and install.**

   - `docs/dev/security.md`, the Claude Code bullet: "`pass-cli` and reading `~/.ssh` and `~/.config/koryph/`, and asks
     before editing `AGENTS.md` or harness settings." becomes "`pass-cli` and reading `~/.ssh` and
     `~/.config/koryph/`. Shell commands that name `~/.config/koryph/` are denied too. It also denies
     `git reset --hard`, `npx`, `sudo`, a bare `sh`, `bash` or `zsh` and each with `-`, `-s`, `-e` or `-eu`, reading
     `.env` files, editing `.koryph/`, `git update-ref` and signing or skipping hooks in `git commit`. It asks before
     editing `AGENTS.md` or harness settings, and asks before `curl` and `wget`."
   - `docs/user/install.md`, after the paragraph that ends "([starting a role](config.md#starting-a-role)).": "`koryph completion bash` or `koryph completion zsh` prints a completion script; load it with `source <(koryph completion zsh)`, in zsh after `compinit`." Keep each code span on one line.

5. **Project spec.** `specs/project.md`: "It also builds for `aarch64-linux`, where it is not tested yet." becomes "Its
   flake also declares `aarch64-linux`; building and testing there is a later goal." N1's "**Status:** planned:
   `aarch64-linux`" becomes "**Status:** planned: building and testing on `aarch64-linux`, which the flake declares".

## How the checks were tested

In a scratch copy of `main`'s `README.md`, `docs/` and `specs/` at `8aab266`, never the repository, with the site's
`node_modules` linked in: with every remedy of the steps applied, the ten content checks (`verify:` entries 3 to 12)
all pass. With one remedy left out at a time, for each of 21 (among them the whole edge table, each of the three
security sentences, and the owner's attribution in 0004 alone), exactly its own check fails and the rest pass. A copy with a
semicolon in a sequence message, and one with only one sequence, each fail entry 3. Entry 3 parses every diagram on
the page with the site's own Mermaid (12.4.1, `site/node_modules`, which `make site-build` installs first), with
DOMPurify's browser hooks stubbed since Node has no DOM, and requires the page's diagrams in order: four flowcharts,
then two sequence diagrams. The site renders Mermaid in the browser (`astro-mermaid`), so `make site-build` alone
parses none of them.

In fix cycle 1, in a scratch copy of the branch's pages at `653dedf` with the cycle's fixes applied, the ten content
checks pass; each of these, left out alone, fails exactly its own check: the component drawing replaced by a copy of
the build drawing (entry 3, which now also needs 31 distinct edge labels in the drawing), the Orca user-guide link
(entry 4), principle 1 (entry 5), the E14 row replaced by a second E15 row (entry 6, which now needs each of E1 to E31
once), the first outcome of 0003 emptied with its date kept (entry 9, which now needs each outcome's whole sentence),
and the bash and `compinit` parts of the completion sentence (entry 12, which now needs the whole sentence).

Entry 3 and `make site-build` both rely on the `node` and `npm` the site build already uses, from the machine, not the
dev shell, which carries neither; `make site-build` runs `npm ci`, which may fetch packages. No flake change.

## Expected size

No product line; `size: 1` is the least the form allows. Docs: about 180 added lines in `architecture.md` (the "why"
section, about 28; prose and the three diagrams, about 115; the edge table, 33), about 40 added and 20 removed
across the other nine files. No test changes: the one sentence-finding test, `TestRoleLinks`, reads installed pages
only, and no installed page changes.

## Risks

- **One supervisor at a time.** 0200's supervisor may still run. Disjoint `files:` do not lift the cockpit's limit of
  one supervisor per project: 0202 starts once 0200's supervisor has ended, or on the owner's word.
- **The table drifts.** Line numbers move with every change; the page cites file and function names only.
- **Rendering, not only parsing.** Entry 3 shows each diagram parses; the reviewer still opens the page in `make site`
  once to see the wide component drawing.
- **Dashed edges read as guarantees.** The prose says they are steps the agent follows, and Diagram 3 carries its
  page's planned status.
- **0200 merges first and changes `rex.md` or `orca-steward.md`.** Then Diagrams 2 and 3 are checked against the new
  pages before this plan's review.
- **Left for a plan of its own:** `docs/dev/security.md` says changing the host pool is the owner's, but the Claude
  baseline does not deny `koryph host NAME on|off`. That is a change to `assets/harness/claude/settings.json`, outside
  this plan.

## Open questions for the owner

None left. The planner's decisions above stand unless the owner changes them.
