---
issue: none
spec: specs/engine.md
status: draft
size: 1
files:
  - assets/docs/workflow.md
verify:
  - make lint
  - make test
  - d=$(mktemp -d) && git clone -q . "$d" && cd "$d" && koryph enter && make site-build && awk '/<pre class="mermaid">/{b=1} b&&/R --&gt;\|gating findings:.fix cycle\| I/{x=1} b&&/M --&gt;\|next plan\| A/{y=1} b&&/<\/pre>/{exit} END{exit !(x&&y)}' site/dist/workflow/workflow/index.html && cd / && rm -rf "$d"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0104: the workflow diagram shows its loops

The workflow page says every change "goes through this loop" above a diagram that runs in one
line from the spec to `origin/main` ([engine](../specs/engine.md) F8 names the page). The page
describes two ways back that the diagram leaves out: the fix cycle (F18, UC6) and the next
plan's approval (UC4). This plan draws both and changes no sentence. It is built after 0103 is
merged.

## Steps

1. **The two edges** (`assets/docs/workflow.md`, the diagram under `# Development workflow`).
   Two lines are added, each after the line that defines its first node, and nothing else in
   the block changes:

   ```mermaid
   flowchart LR
     P[owner and planning session<br/>write spec, then plan] -->|koryph approve, signed| A[owner or delegate approves]
     A --> W[supervisor assigns worktree<br/>plan/slug]
     W --> I[implementer<br/>hooks guard commits, local verify]
     I --> V[supervisor runs verify]
     V --> R[independent reviewer]
     R -->|gating findings: fix cycle| I
     R --> M[owner or delegate: koryph review, koryph merge<br/>fast-forward, re-verifies if main moved,<br/>plan marked done]
     M -->|next plan| A
     M -->|koryph push, owner or delegate| O[origin/main]
   ```

   - `R -->|gating findings: fix cycle| I`. The review's open gating findings go back to the
     implementer, and the edges already there take the fix through the supervisor's verify to
     the reviewer again. What bounds the cycles stays step 5's sentence and its link to
     [refinement](../assets/docs/review.md#refinement); the diagram repeats none of its stops.
   - `M -->|next plan| A`. A plan is approved only when it is next to be built (refinement) and
     its branch starts from `main` with no stacking (step 3), so the merge is what lets the
     next plan be approved. The Autonomy section draws the next plan's edge too and says where
     each mode's owner stands in it. A change with no plan yet enters at the first node, as
     today.

   No test reads the diagram: `internal/engine/roles_test.go` reads the page for its
   `## Autonomy` heading alone. No test is added or removed.

2. **The drawn diagram** ([site](../specs/site.md) AC4). The built page holds a diagram as its
   text, which the reader's browser draws, so no command sees a slip in its syntax. The
   reviewer runs `make site` in the plan's worktree, opens
   `http://localhost:4321/workflow/workflow/` in a browser and confirms that the first diagram
   is drawn, with no error in its place, and shows both edges back. The review note says what
   was seen.

## How it is verified

The third `verify:` command builds a clone of the commit as the site's workflow builds it and
reads the built page's first Mermaid block alone, which ends at its first `</pre>`: it passes
only when that block holds both new edges. The Autonomy section also holds `next plan` edges
and is not read. The page's HTML writes `>` as `&gt;`. The pattern matches the label's `: ` with
`:.` because the front matter is YAML, where `: ` would end the command.

## Expected size

No product line: the page is Markdown and gains two lines. `size:` is 1 because approval
refuses 0. 0103 changed the same page's Autonomy diagrams with 4 lines added and 15 removed.

## Risks

- **The next plan's edge ends at approval, not at the first node.** A plan may be written
  before it is next and waits as a draft; the first node is the owner's, and the batched and
  autonomous modes run plan after plan without the owner. If the owner wants the edge to end
  at planning, the edge's last letter and the pattern's change.
- **The fix cycle's stops are not drawn**: the review that ends with findings not fewer, the
  scope review and `Past the cycles` are refinement's diagram.
- **The command reads the first Mermaid block of the page**: a diagram put above this one
  would be read in its place.
- **This repository runs the pinned release**, so its own `.koryph/docs/workflow.md` takes
  the two edges only after the next release and `koryph upgrade`.
- **0103 also lists `assets/docs/workflow.md`**, for the Autonomy section, and is approved and
  not merged: this plan is approved and started after 0103 is merged. The drafts 0093 and 0097
  list none of this plan's files, nor do the old drafts 0016 and 0018.
