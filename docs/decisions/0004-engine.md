<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0004: koryph is a Go engine that projects consume

**Date:** 2026-12-03 · **Status:** accepted (owner, 2026-12-03); amended 2026-12-18: no Orca plugin is planned, and koryph starts each standalone role session itself; amended 2026-12-21: the quality target was met at 1.1.0 (2026-12-19), as the owner answered on 2026-12-21, so other projects may adopt koryph; amended 2026-12-21: the steward may start a supervisor on the owner's word. Supersedes most of
[0003](0003-project-assets.md); behaviour is in the [engine spec](../../specs/engine.md).

## Context

An independent review of the shell version (commit `bf21750`) found a tool that works on its main paths but carries the cost
of copying itself into every project: a lock, checksums, `init`, `update`, `check`, a pin, a
release notice and a repair command exist only to manage the copies, and six of the review's
ten defects were in that machinery. The guards are 1,624 lines of shell beside 517 lines of
Go, with checksum checking written three times across the two. The owner then set the
direction below.

## Decided by the owner

| Choice                                                                                                                                                          | Instead of                                                   | Why                                                                                                                             |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------- |
| koryph is a tool projects consume. Only this repository changes it; a project asks for a change in koryph's tracker                                             | files copied into each project and committed                 | One source of every guard. A project cannot weaken or fork what governs it.                                                     |
| All logic is Go                                                                                                                                                 | a Go CLI beside shell hooks and scripts                      | One language, one test framework, no second copy of logic, no GNU and BSD differences.                                          |
| A project takes koryph as a Nix flake input, and updates it by updating that input                                                                              | `koryph init` and `koryph update` writing copies             | The flake lock already pins a version by hash.                                                                                  |
| OS package managers (Homebrew, apt and others) come later, for bootstrapping a project that has no flake yet                                                    | Nix only                                                     | A new project needs the tool before it has a dev shell.                                                                         |
| koryph governs its own development with its own release once the engine is complete enough                                                                      | self-hosting before the engine is right                      | The engine must be right first.                                                                                                 |
| No other project adopts koryph until it meets its quality target, and the loop that gets it there converges                                                     | adopting, then fixing                                        | A loop with no fixed target and no stop rule iterates without arriving.                                                         |
| koryph is public. Its tree and its history name no project that consumes it, so the owner rewrote its history before publishing it                              | a private repository carrying its full history               | Nothing in it is secret, and a public flake input needs no credentials on any contributor's machine, CI runner or compute host. |
| Every rule and constraint an agent needs is in koryph's rules and roles; none lives in a harness's memory                                                       | rules one session remembers and writes into its briefs       | Another session, harness or person must be able to run the same process from the repository alone.                              |
| koryph installs an agent definition for every SDLC role: design, planning, implementation, review, audit and supervision, with more added as projects need them | role pages that a session briefs agents from by hand         | The constraints of a role are applied by the harness's own mechanism, the same way in every project.                            |
| How much koryph does without the owner (approving plans, merging, pushing) is a setting of each project                                                         | a fixed rule that only the owner approves, merges and pushes | Projects, and stages of one project, differ in how much autonomy is safe.                                                       |

## How it is carried out

| Choice                                                                                                                                                                                                                                                                          | Instead of                                                                    | Why                                                                                                                                                                            |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| The flake lock is the only lock                                                                                                                                                                                                                                                 | `lock.toml`, `SHA256SUMS`, the pin, the release notice                        | Nothing is copied, so nothing can drift.                                                                                                                                       |
| Every operation is a `koryph` command; git hooks are one-line calls to it                                                                                                                                                                                                       | make targets from an installed `workflow.mk`                                  | One interface. A project's own `Makefile` calls `koryph` where it wants to.                                                                                                    |
| Agent rules, roles and docs are embedded in the binary; each dev-shell entry writes them to an ignored `.koryph/` that harnesses read by path                                                                                                                                   | committed copies; a link into the Nix store                                   | Harnesses import files, not command output. A generated directory works under every package manager and is never committed.                                                    |
| The package carries the tools koryph runs (git, the secret scanner)                                                                                                                                                                                                             | a tool list each project imports into its dev shell                           | A consumer adds one input, not a list to keep in step.                                                                                                                         |
| Go tests against real git in temporary repositories replace the shell suite; each of its assertions maps to a Go test before it is deleted                                                                                                                                      | keeping a shell suite for a Go engine                                         | The suite is the only record of what the guards do. It is also the last shell.                                                                                                 |
| koryph's product code, the tracked files its `koryph.toml` names neither tests, docs nor uncounted, is expected within the total of [N3](../../specs/project.md#non-functional-requirements-for-all-of-koryph); past it is a warning                                            | growth without a limit                                                        | The engine does what the shell version did not: autonomy, roles, the user's harnesses, review independence, provenance. A fixed number makes each further addition a decision. |
| koryph stays on its shell version until one cutover plan switches it to the engine                                                                                                                                                                                              | replacing shell piece by piece under the running workflow                     | The running guards and the new engine never mix, so there is no half-ported state to reason about.                                                                             |
| A plan's review record is the message of the commit that marks it done: the note as its body, the measured numbers as trailers                                                                                                                                                  | git notes kept in one clone; the tracker                                      | The record travels with `main` and adds no file. The tracker is optional per project and holds coordination only.                                                              |
| A fix cycle is bound by scope and a falling count of open gating findings: it changes only what its accepted findings name, and a plan has a set number of cycles, three by default; past them a stated reason and a warning ([review](../../assets/docs/review.md#refinement)) | one fix round for every plan; rounds without a limit; a shrinking line budget | A line budget stopped needed fixes over a single line. Scope keeps each cycle small without a count; the cycle number is a setting, tuned from the recorded numbers.           |

## Consequences

- From 0003 these stay: overrides in `koryph.toml` read from `main`, the two trust lists, the
  `Issue:` trailer rule, the facade rule, the size gate.
  Everything about installed files, their lock, upgrade, doctor as a shell script, repair and
  the compute runner as an installed script is superseded.
- A commit needs the `koryph` binary, which comes with the project's dev shell. The shell version's
  hooks already needed that shell's tools.
- The shell version's tags are removed: no release before the first public one can be
  installed.
- The interface is the command names, their exit statuses, the `koryph.toml` keys and the
  doctor check names.
- [0001](0001-reboot.md) still bounds the scope: koryph defines roles, gates and records. It
  starts each standalone role session with `koryph role`, under Orca too, where
  `orca orchestration worker-start` takes only an agent Orca knows or a terminal already open
  ([0002](0002-orca.md)); a role that is a harness's sub-agent is the supervisor's to start.
  It schedules no harness session: the owner starts each supervisor, or the steward on the owner's word
  ([onboarding](../../specs/onboarding.md) F5).

## Revisit when

- A harness cannot read rules from a generated directory.
- koryph becomes public: add package-manager builds. Outcome (2026-12-21): koryph is public and
  taken through Nix only; package-manager builds stay a later goal, as the table above says.
