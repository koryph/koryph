<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Architecture principles

What koryph is and its status: [README](../../README.md); why it is a thin layer:
[decision 0001](../decisions/0001-reboot.md). These principles govern every plan.

```mermaid
flowchart LR
  C[koryph CLI<br/>cmd/koryph, internal/koryph] -->|installs| K[project .koryph/<br/>hooks, scripts, workflow.mk,<br/>nix tools, docs]
  K -->|Makefile includes workflow.mk,<br/>make remote| R[compute runner<br/>scripts/remote.sh]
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
5. **Components talk through contracts.** The plugin, the configurator and the compute runner
   are separate components with versioned interfaces; none reads another's state.
6. **Built for parallel work.** No shared hotspot file that every feature edits; a change that
   crosses components is a contract plan, then one plan per component.
7. **Small and replaceable.** Before adding anything, check [decision 0001](../decisions/0001-reboot.md).

## The shared workflow

`assets/` holds the next version of the shared workflow, exactly as a project installs it in
`.koryph/` (layout and overrides: [project assets spec](../../specs/project-assets.md)). koryph
guards its own commits with its installed release, as any project does: `Makefile`, `flake.nix`
and `core.hooksPath` use `.koryph/`, and only the dev shell also takes the tools of `assets/`.
koryph's agents read the released rules in `.koryph/AGENTS.md`; `assets/AGENTS.md` is the next
version. A change to a guard or a rule means changing `assets/`, releasing, then a
`koryph update` plan here. Keep
these files generic.

```mermaid
flowchart LR
  A[assets/<br/>next version] -->|tested by the suite| S[CLI built<br/>from the tree]
  R[released CLI] -->|koryph init, update| K[.koryph/]
  K -->|Makefile include,<br/>hooks, dev shell| G[guards koryph's<br/>own commits]
```

The loop:
[workflow](../../assets/docs/workflow.md).
