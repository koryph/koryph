<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# koryph: actors and shared requirements

What every spec of koryph inherits. A spec names the parts it relies on and repeats none.

## Actors

| Actor       | Who it is                                                                                    |
| ----------- | -------------------------------------------------------------------------------------------- |
| Owner       | The person who owns a project: approves, merges, pushes and releases, or delegates           |
| Delegate    | Whoever holds a key in `trust/delegates`, acting for the owner where a step allows it        |
| Contributor | A person working in a clone of a project, with their own harnesses                           |
| Agent       | A session started in one role: designer, planner, implementer, reviewer, auditor, supervisor |
| Project     | A repository that consumes koryph through its flake                                          |
| Remote      | The platform that hosts a project's `origin`, with its own permissions                       |
| Maintainer  | The owner of koryph's own repository                                                         |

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

| Id  | Category        | Requirement                                                                                             | Observed by                                           | Gate |
| --- | --------------- | ------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- | ---- |
| N1  | Portability     | Runs and passes its tests on `aarch64-darwin` and `x86_64-linux`. **Status:** planned: `aarch64-linux`  | the `verify:` commands of a plan that name a platform | yes  |
| N2  | Testability     | The tests need no terminal, no network and no host configuration, and every clock they read is injected | the review of each plan                               | no   |
| N3  | Maintainability | koryph's product code is expected within 10,000 lines; past it is a warning                             | `koryph doctor`, each merge record                    | no   |
| N4  | Maintainability | No line of koryph's product or test code is wider than 120 characters                                   | `koryph lint`                                         | no   |
| N5  | Observability   | A refusal says what was refused, why, what to do next and who does it                                   | the review of each plan                               | no   |

Availability, recovery time and point, storage and scale are not stated: koryph runs as a
command in a clone and offers no service.

## Components

| Component | What it is                                                             | Spec                                                |
| --------- | ---------------------------------------------------------------------- | --------------------------------------------------- |
| Engine    | The `koryph` binary, built by the flake: the one deployment unit       | [engine](engine.md)                                 |
| Assets    | The rules, roles and docs the binary embeds and writes into `.koryph/` | [engine](engine.md)                                 |
| Planned   | Containers and test tiers a project can take from koryph               | [containers](containers.md), [tiers](test-tiers.md) |

## Open questions

To confirm with the owner:

- The definitions of Delegate and Maintainer, and P3's wording.
- That availability, recovery, storage and scale need no requirement.
- N5: nothing checks every message for the form. Suggested default: leave it to review.
