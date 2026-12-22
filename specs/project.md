<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph: actors and shared requirements

What every spec of koryph inherits. A spec names the parts it relies on and repeats none.

## Objectives

- One person runs several AI coding harnesses across several projects at once, on their own
  subscriptions and their own machines. Source: [README](../README.md).
- koryph stays a thin layer of roles, gates and records around a signed plan. It has no
  scheduler, no queue and no daemon. Source: [0001](../docs/decisions/0001-reboot.md),
  [0004](../docs/decisions/0004-engine.md).
- A project's governance stays secure and consistent across projects, is simple to set up and can
  be upgraded over months. Source: [0003](../docs/decisions/0003-project-assets.md).
- Utilisation is not a goal: work starts only from a signed plan. Source:
  [0001](../docs/decisions/0001-reboot.md).

## Users and markets

- The users are an owner who runs their own projects and the contributors who work in clones of
  them with their own harnesses. Source: [Actors](#actors),
  [0003](../docs/decisions/0003-project-assets.md).
- A project takes koryph as a Nix flake input pinned by its `flake.lock`. A release is signed
  source with no built binary. Source: [install](../docs/user/install.md),
  [releases](releases.md).
- The harnesses supported are `claude`, `codex` and `grok`. Orca and Rex are optional cockpits and
  none is required. Source: `internal/roles/roles.go`,
  [0007](../docs/decisions/0007-cockpit-hosts.md).
- GitHub is the only remote supported. Source: [releases](releases.md).
- koryph is public under Apache-2.0, with its docs at `koryph.build`. Source:
  `LICENSE`, `site/public/CNAME`, [0004](../docs/decisions/0004-engine.md).
- It runs and is tested on `aarch64-darwin` and `x86_64-linux`. Its flake also declares
  `aarch64-linux`; building and testing there is a later goal. Windows is a later goal.
- The market is solo developers and small teams who use Nix and run agents on their own machines.

## Team

- One maintainer owns the repository: the only approver, who accepts every decision and signs every
  release. Source: `trust/approvers`, [decisions](../docs/decisions/README.md),
  `internal/release/release.go`.
- No contributor is listed yet; a few are expected to join. Source: `trust/authors`,
  [0003](../docs/decisions/0003-project-assets.md).
- Agents do the work in roles. Approve, merge and push are delegated to the delegate's key.
  Source: `koryph.toml`, `trust/delegates`.
- A change is reviewed by a different harness than the one that made it. Source:
  `koryph.toml`.
- Tests and lint run on the maintainer's machine and its pool hosts. The remote builds the site and,
  from a release's tag, the release's signed source archive. Source: `.github/workflows/site.yml`,
  `.github/workflows/release.yml`, `Makefile`.

## Constraints

- All logic is Go in one static binary, built only by Nix, but for the Nix functions of the
  flake's lib, which build a project's images and run its upper test tiers. Source:
  [0004](../docs/decisions/0004-engine.md), `flake.nix`, [engine](engine.md).
- Two Go modules are allowed; any other needs a decision record. The command line uses the
  standard library, and completion covers bash and zsh only. Source:
  [0010](../docs/decisions/0010-dependencies-and-command-line.md).
- Every new mechanism needs a plan and a decision record checked against decision 0001. History
  stays linear. Source: [0001](../docs/decisions/0001-reboot.md).
- Harnesses run on the coordinating machine; remote hosts are compute only. Source:
  [0002](../docs/decisions/0002-orca.md).
- koryph ships no skill, and a person reads each skill before a harness can load it. Source:
  [0005](../docs/decisions/0005-skills.md).
- No budget and no deadline constrains koryph.

## Actors

| Actor       | Who it is                                                                                                        |
| ----------- | ---------------------------------------------------------------------------------------------------------------- |
| Owner       | The person who owns a project: approves, merges, pushes and releases, or delegates                               |
| Delegate    | Whoever holds a key in `trust/delegates`, acting for the owner where a step allows it                            |
| Contributor | A person working in a clone of a project, with their own harnesses                                               |
| Agent       | A session started in one role: onboarder, steward, designer, planner, implementer, reviewer, auditor, supervisor |
| Project     | A repository that consumes koryph through its flake                                                              |
| Remote      | The platform that hosts a project's `origin`, with its own permissions                                           |
| Maintainer  | The owner of koryph's own repository                                                                             |

## Requirements for all of koryph

- **P1 Generic.** koryph names no consuming project, in its tree or in any commit reachable
  from the public `main`. A project's settings are its own files and each user's
  `~/.config/koryph/`.
- **P2 No rule in memory.** A session is started with a role and a plan and needs nothing
  else: no rule or constraint of the workflow lives in a harness's memory or in a
  hand-written brief.
- **P3 Consumed, never changed.** Nothing of koryph's is committed in a project: what governs
  a project is generated from the binary.

## Non-functional requirements for all of koryph

Each is a target. It gates only where the Gate column says so.

| Id  | Category        | Requirement                                                                                                                                              | Observed by                                           | Gate |
| --- | --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- | ---- |
| N1  | Portability     | Runs and passes its tests on `aarch64-darwin` and `x86_64-linux`. **Status:** planned: building and testing on `aarch64-linux`, which the flake declares | the `verify:` commands of a plan that name a platform | yes  |
| N2  | Testability     | The tests need no terminal, no network and no host configuration, and every clock they read is injected                                                  | the review of each plan                               | yes  |
| N3  | Maintainability | koryph's product code is expected within 15,000 lines; past it is a warning                                                                              | `koryph doctor`, each merge record                    | no   |
| N4  | Maintainability | No line of koryph's product or test code is wider than 120 characters                                                                                    | `koryph lint`                                         | yes  |
| N5  | Observability   | A refusal says what was refused, why, what to do next and who does it                                                                                    | the review of each plan                               | no   |

N2 does not cover the checks of the flake's lib: each is a target of its own and needs a Linux
host, one of them with rootless Podman.

Availability, recovery time and point, storage and scale are not stated: koryph runs as a
command in a clone and offers no service.

## Components

| Component   | What it is                                                                                 | Spec                                                |
| ----------- | ------------------------------------------------------------------------------------------ | --------------------------------------------------- |
| Engine      | The `koryph` binary, built by the flake: the one deployment unit                           | [engine](engine.md)                                 |
| Assets      | The rules, roles and docs the binary embeds and writes into `.koryph/`                     | [engine](engine.md)                                 |
| Nix library | `koryph.lib`: builds a project's images and runs its upper test tiers. **Status:** planned | [containers](containers.md), [tiers](test-tiers.md) |
