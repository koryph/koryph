<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Architecture principles

What koryph is and its status: [README](../../README.md); why it is a thin layer:
[decision 0001](../decisions/0001-reboot.md). These principles govern every plan.

```mermaid
flowchart LR
  E[koryph engine<br/>cmd/koryph, internal/engine,<br/>embeds assets/] -->|flake input| D[project dev shell]
  D -->|koryph enter| K[project .koryph/<br/>rules, roles, docs, koryph.mk]
  D -->|koryph hook name| G[commit and push guards]
  D -->|koryph remote| R[compute runner]
  R --> P[(~/.config/koryph/hosts)]
  R -->|SSH, git bundles| H[hosts<br/>no agents, no keys]
  R -->|local host| L[this workstation]
  O[Orca plugin<br/>planned]:::planned
  classDef planned stroke-dasharray: 4 4
```

1. **A thin layer over Orca.** Use what Orca and the harnesses already do; add only what is
   missing. A feature Orca gains later is dropped from koryph.
2. **Deterministic code, judgment by the coordinating agent.** koryph counts, checks, places
   and reports; deciding what to work on, approving and reviewing stay with the agent and the
   owner.
3. **Generic.** Nothing about any one project lives in koryph. Facts a project owns (its
   tracker, its trust lists, its signing method) live in that project's repository; settings
   that belong to a person or machine (accounts, hosts, paths) live in that user's
   `~/.config/koryph/`.
4. **Agents run only on the user's own machines.** [Hosts](../../assets/docs/compute.md#host-rules).
5. **Components talk through contracts.** The engine and the plugin are separate components
   with versioned interfaces; neither reads the other's state.
6. **Built for parallel work.** No shared hotspot file that every feature edits; [plan
   sizing](../../assets/docs/plans.md#sizing-plans-for-parallel-work).
7. **Small and replaceable.** Before adding anything, check [decision 0001](../decisions/0001-reboot.md).

## The shared workflow

The binary embeds `assets/`, the shared workflow ([generated
files](../user/install.md#entering-the-dev-shell)); the
[engine spec](../../specs/engine.md) gives the whole design. Keep these files generic.

koryph's own repository runs on the engine like any project, with the `koryph` built from its
own tree in place of a pinned release until a release exists to pin: the dev shell's hook runs
`koryph enter`, the clone's hooks call `koryph hook`, and the `Makefile` includes the generated
`.koryph/koryph.mk` beside its own `help`, `test` and `package`. See
[test, lint and package targets](testing.md#targets).

```mermaid
flowchart LR
  A[assets/] -->|embedded| B[koryph built<br/>from the tree]
  B -->|koryph enter| K[.koryph/ generated,<br/>untracked]
  B -->|koryph hook| G[guards koryph's<br/>own commits]
  K -->|koryph.mk| W[workflow make targets]
```

The loop: [workflow](../../assets/docs/workflow.md).
