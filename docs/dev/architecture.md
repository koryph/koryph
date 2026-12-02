<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Architecture principles

**Status:** the shared workflow and the compute runner are implemented; the plugin and the CLI
are planned. These principles govern every plan.

```mermaid
flowchart LR
  U[Owner or contributor] --> O[Orca<br/>runs the harnesses]
  O --- P[koryph plugin<br/>guards, pinning, panels]
  U --> C[koryph CLI and skills<br/>configure projects]
  C --> O
  P --> R[koryph compute runner]
  R -->|SSH, git bundles| H[Compute hosts<br/>no agents, no keys]
  C -.config outside repos.-> K[(~/.config/koryph)]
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
