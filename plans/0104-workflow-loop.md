---
issue: none
spec: specs/engine.md
status: approved
size: 1
files:
  - assets/docs/workflow.md
verify:
  - make lint
  - make test
  - d=$(mktemp -d) && git clone -q . "$d" && cd "$d" && koryph enter && make site-build && awk '/<pre class="mermaid">/{b=1} b&&/^ *R --&gt;\|gating findings:.fix cycle, as refinement allows\| I(<\/pre>)?$/{x=1} b&&/^ *M --&gt;\|batched:.next plan\| A(<\/pre>)?$/{y=1} b&&/^ *O --&gt;\|autonomous:.next plan\| A(<\/pre>)?$/{z=1} b&&/<\/pre>/{exit} END{exit !(x&&y&&z)}' site/dist/workflow/workflow/index.html && cd / && rm -rf "$d"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0104: the workflow diagram shows its loops

The workflow page says every change "goes through this loop" above a diagram that runs in one
line from the spec to `origin/main` ([engine](../specs/engine.md) F8 names the page). The page
describes two ways back that the diagram leaves out: the fix cycle (F18, UC6) and the next
plan's approval (UC4, UC11). This plan draws both and changes no sentence. It is built after
0103 is merged.

## Steps

1. **The three edges** (`assets/docs/workflow.md`, the diagram under `# Development workflow`).
   Three lines are added, each after the line that defines its first node, and nothing else in
   the block changes:

   ```mermaid
   flowchart LR
     P[owner and planning session<br/>write spec, then plan] -->|koryph approve, signed| A[owner or delegate approves]
     A --> W[supervisor assigns worktree<br/>plan/slug]
     W --> I[implementer<br/>hooks guard commits, local verify]
     I --> V[supervisor runs verify]
     V --> R[independent reviewer]
     R -->|gating findings: fix cycle, as refinement allows| I
     R --> M[owner or delegate: koryph review, koryph merge<br/>fast-forward, re-verifies if main moved,<br/>plan marked done]
     M -->|batched: next plan| A
     M -->|koryph push, owner or delegate| O[origin/main]
     O -->|autonomous: next plan| A
   ```

   - `R -->|gating findings: fix cycle, as refinement allows| I`. The review's open gating
     findings go back to the implementer, and the edges already there take the fix through the
     supervisor's verify to the reviewer again. The label promises no cycle: refinement can
     stop with findings open. Its rules stay step 5's sentence and its link to
     [refinement](../assets/docs/review.md#refinement); the diagram draws none of its stops.
   - `M -->|batched: next plan| A` and `O -->|autonomous: next plan| A`. Which step the next
     plan follows is [Autonomy](../assets/docs/workflow.md#autonomy)'s: the merge in the
     batched mode and the push in the autonomous mode. Its diagram, as 0103 leaves it, holds
     the same two labels. Autonomy names no return for the guided mode, so none is drawn.
     Approval is the destination because a plan is approved only when it is next to be built
     (refinement). A change with no plan yet enters at the first node, as today.

   No test reads the diagram: `internal/engine/roles_test.go` reads the page for its
   `## Autonomy` heading alone. No test is added or removed.

2. **The drawn diagram** ([site](../specs/site.md) AC4). The built page holds a diagram as its
   text, which the reader's browser draws, so no command sees a slip in its syntax. The
   reviewer runs `make site` in the plan's worktree, opens
   `http://localhost:4321/workflow/workflow/` in a browser and confirms that the first diagram
   is drawn, with no error in its place, and shows the three edges back. The review note says
   what was seen.

## How it is verified

The third `verify:` command builds a clone of the commit as the site's workflow builds it and
reads the built page's first Mermaid block alone, which ends at its first `</pre>`: it passes
only when that block holds each of the three new edges as a whole line, so an edge to another
node does not pass. Autonomy's diagram holds the line `M -->|batched: next plan| A` too and is
not read. The page's HTML writes `>` as `&gt;`, and the block's last line ends in `</pre>`. A
pattern matches a label's `: ` with `:.` because the front matter is YAML, where `: ` would end
the command.

## Expected size

No product line: the page is Markdown and gains three lines. `size:` is 1 because approval
refuses 0. 0103 changed the same page's Autonomy diagrams with 4 lines added and 15 removed.

## Risks

- **No return is drawn for the guided mode**, as Autonomy draws none: its owner approves each
  plan, at the node both returns end at.
- **The two labels name modes the page defines further down**, in Autonomy, and are the
  labels 0103's diagram gives the same edges: if 0103 merges with other labels, this plan's
  two lines and their patterns take them before it is approved.
- **The fix cycle's stops are not drawn**: the review that ends with findings not fewer, the
  scope review and `Past the cycles` are refinement's diagram.
- **The command reads the first Mermaid block of the page**: a diagram put above this one
  would be read in its place.
- **A failing run of the third `verify:` command leaves its clone** in the temporary
  directory: it is removed only when every check passes.
- **This repository runs the pinned release**, so its own `.koryph/docs/workflow.md` takes
  the three edges only after the next release and `koryph upgrade`.
- **0103 also lists `assets/docs/workflow.md`**, for the Autonomy section, and is approved and
  not merged: this plan is approved and started after 0103 is merged. The drafts 0093 and 0097
  list none of this plan's files, nor do the old drafts 0016 and 0018.
