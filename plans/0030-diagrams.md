---
issue: none
spec: none
status: approved
size: 60
files:
  - AGENTS.md
  - docs/README.md
  - docs/dev/context.md
  - docs/dev/workflow.md
  - docs/dev/architecture.md
  - assets/docs/compute.md
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0030: Diagrams beside prose

Owner, 2026-12-02: prose that describes a process, graph or relationship comes with a Mermaid
diagram. 0026 and 0027 removed four diagrams as repeats of their prose; this puts them back,
drawn as built.

## Steps

1. **`AGENTS.md`:** the Markdown rule says that prose describing a process, graph or
   relationship comes with a Mermaid diagram. `docs/dev/context.md` and `docs/README.md` drop
   any weaker wording of it.
2. **`docs/dev/workflow.md`:** the loop from spec to `origin/main`, with who acts at each step.
3. **`docs/dev/context.md`:** the route from `AGENTS.md` through the indexes to one page, and to
   the plan and its spec.
4. **`docs/dev/architecture.md`:** components as built (CLI, installed assets, compute runner,
   hosts) and the Orca plugin marked planned.
5. **`assets/docs/compute.md`:** the workstation sending a git bundle over SSH to each host, and
   the same job script running locally when enabled.

Each diagram matches its prose; neither states something the other contradicts.

## Expected size

About 60 lines added: four diagrams of 8 to 12 lines, a few lines of rule.

## Risks

None; docs only.
