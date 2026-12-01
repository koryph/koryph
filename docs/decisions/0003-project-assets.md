<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0003: koryph installs and upgrades project assets

**Date:** 2026-12-01 · **Status:** accepted (owner's answers of 2026-12-01; built by plans 0004
to 0016). The number 0002 stays reserved for the Orca decision.

## Context

The shared workflow was copied between koryph and the first project by hand (about 930 lines), and each
project ran its 21-second test suite on every change. An independent review of the first CLI
plan found it carried about twice the machinery its goals needed. What koryph must do, in the
owner's words:

- simplify project setup and maintenance;
- give agents basic troubleshooting;
- extend Orca without reinventing it;
- capture the governance workflows that keep a secure, consistent process across projects;
- be able to evolve itself and upgrade the tooling for several months.

## Decision

Behaviour is specified in [project-assets](../../specs/project-assets.md). The choices and
what they replaced:

| Choice                                                                                                                                                          | Instead of                                             | Why                                                                                                                                                                                                                                                      |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| koryph is a scaffolding tool: files are copied into the project and committed there                                                                             | a flake or package dependency on koryph                | A checkout must not need a private repository. Only koryph tests the files.                                                                                                                                                                              |
| A Go CLI with the files embedded                                                                                                                                | TypeScript, Python, Rust, shell                        | One static binary is one version; the standard library covers embedding, hashing, JSON and tests; only the Go toolchain is added. The Orca plugin must be TypeScript in its own repository either way, so the CLI shares file formats with it, not code. |
| Installed files are whole files under `.koryph/`, read-only, with a checksum each                                                                               | managed blocks in project files; three-way merge       | spec-kit's managed blocks and upgrades overwrote users' text; OpenSpec removed its blocks; copier's three-way merge has recurring edge cases.                                                                                                            |
| Project overrides are declared in `koryph.toml`, read from `main`; prose and build overrides in project files that pull in the installed ones                   | editing installed files; replacing whole files         | BMAD and OpenSpec keep tool-owned and user-owned files apart. Reading from `main` means a branch cannot loosen a rule.                                                                                                                                   |
| Shared agent rules in `.koryph/AGENTS.md`, pointed to from the project's `AGENTS.md`                                                                            | a managed block; starter text only                     | Whole-file updates. The rules that matter are also enforced mechanically.                                                                                                                                                                                |
| Upgrade notes carried out by the implementing agent, proven by doctor                                                                                           | coded migrations of project-owned files                | Angular's and Nx's coded migrations break on customised projects; Nx and BMAD now ship agent-run steps.                                                                                                                                                  |
| An upgrade is one generated plan through the normal loop                                                                                                        | an owner-only fast path onto `main`                    | No second route onto `main` for the guards to recognise.                                                                                                                                                                                                 |
| Doctor is an installed shell script that reuses the guards' own functions; it reports and never fixes                                                           | doctor inside the CLI                                  | A blocked agent, sandbox or new contributor has no CLI. brew, flutter and expo doctors all report only.                                                                                                                                                  |
| Repair is a separate confirmed command (`make repair` from git, `koryph repair` from the CLI's copy) that doctor names                                          | doctor fixing what it finds                            | Doctor must be safe to run anywhere, any number of times. Confirmation belongs only where something is discarded.                                                                                                                                        |
| koryph develops under its own last release (`assets/` is source, `.koryph/` is installed)                                                                       | hooks running from the working copy being edited       | A hook under development can neither block nor weaken koryph's own commits.                                                                                                                                                                              |
| The lock records the koryph version and the minimum Orca                                                                                                        | an exact Orca version or a tested range                | Orca releases almost daily and already refuses a plugin that needs a newer host.                                                                                                                                                                         |
| A project can pin its koryph version in `koryph.toml`; the CLI looks up the latest release tag at most daily and doctor and the dev shell show the saved answer | automatic upgrades; network calls from hooks or doctor | Upgrades stay a reviewed plan. OpenSpec found that an updater unaware of newer releases reports everything as up to date.                                                                                                                                |
| Separate `trust/approvers` and `trust/authors`                                                                                                                  | one `allowed_signers`                                  | A few contributors will join; committing and approving are different rights.                                                                                                                                                                             |
| The `Issue:` trailer is written only when the plan names an issue                                                                                               | `Issue: none` on every commit                          | The plan already holds the id.                                                                                                                                                                                                                           |
| The Orca plugin lives in its own repository, created after the spike, set up with this CLI                                                                      | a `plugin/` directory here                             | Orca requires the plugin manifest at the repository root. It is also the second project that proves the CLI is generic.                                                                                                                                  |
| The CLI may call the Orca CLI only as one step of a setup or upgrade it owns (a facade)                                                                         | one-to-one wrappers of Orca commands                   | A wrapper duplicates Orca's interface and breaks with its releases.                                                                                                                                                                                      |
| The first two releases also ship: an auditor role (`v0.1.0`), change size at merge, a file-size lint and a CI re-check (`v0.2.0`)                               | prose rules only                                       | OpenAI's Codex teams, Bun and Gemini CLI enforce size and structure mechanically and run recurring clean-up reviews. CI does not depend on local hooks.                                                                                                  |
| The compute runner ships as an installed script, early in the sequence                                                                                          | a separate component now                               | It is 113 generic lines today, and it is how each later plan proves itself on Linux as well as macOS.                                                                                                                                                    |
| Scripts depend only on the tools the dev shell pins; installed files are byte-exact with no symbolic links                                                      | relying on the host's bash and utilities               | macOS ships bash 3.2 and BSD utilities; Linux ships GNU ones. Windows stays possible later.                                                                                                                                                              |

## Consequences

- `workflow.mk` targets, hook arguments, `lib.sh`, the `koryph.toml` keys and the doctor check
  names are an interface. A breaking change needs upgrade notes.
- Every project carries about a thousand lines it never edits or tests.
- Updating needs the CLI, which needs access to this repository while it is private.
- Each release costs one generated plan per project.

## Revisit when

- A project needs to change an installed file's content rather than configure it.
- Upgrade notes are repeatedly applied wrongly: consider coded migrations for that step.
- The CLI needs more than one dependency or passes about 1,500 lines.
- koryph becomes public: add downloadable binaries.
