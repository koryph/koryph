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
4. **Agents run only on the user's own machines.** Compute hosts receive committed code as git
   bundles over SSH and run build, test and service jobs; they hold no keys and run no agents.
5. **Components talk through contracts.** The engine and the plugin are separate components
   with versioned interfaces; neither reads the other's state.
6. **Built for parallel work.** No shared hotspot file that every feature edits; a change that
   crosses components is a contract plan, then one plan per component.
7. **Small and replaceable.** Before adding anything, check [decision 0001](../decisions/0001-reboot.md).

## The shared workflow

`assets/` holds the shared workflow (agent rules, roles, docs, the Claude baseline and the make
include), which the binary embeds and `koryph enter` writes into a project's `.koryph/`; the
[engine spec](../../specs/engine.md) gives the whole design. Keep these files generic.

Until the [self-hosting plan](../../plans/0054-engine-self-hosting.md), koryph's own repository
tracks the files of its last shell release under `.koryph/`: their hooks guard koryph's commits,
its dev shell takes their tools and shell hook beside the `koryph` built from the tree, and
`make push` runs their `plan.sh push`. The other targets of its `Makefile` call the engine's
commands. koryph's agents read the released rules in `.koryph/AGENTS.md`; `assets/AGENTS.md` is
the next version.

```mermaid
flowchart LR
  A[assets/] -->|embedded| B[koryph built<br/>from the tree]
  B -->|Makefile targets| W[review, merge, approve,<br/>lint, fmt, remote]
  T[tracked .koryph/<br/>last shell release] -->|hooks, make push| G[guards koryph's<br/>own commits]
```

The loop: [workflow](../../assets/docs/workflow.md).
