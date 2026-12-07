---
issue: none
spec: specs/engine.md
status: draft
size: 1
files:
  - assets/docs/workflow.md
  - docs/user/skills.md
  - internal/engine/outdated.go
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0103: the release's trim plan

The audit of 0.2.0 returned what to delete or merge ([engine](../specs/engine.md) UC16 step 3).
This plan is the three trims the owner chose beside the one 0102 carries. Each removes lines
and changes no behaviour.

## Steps

1. **One autonomy diagram** (`assets/docs/workflow.md`, Autonomy). The three diagrams, one after
   each mode's paragraph, become one, placed after the third paragraph. The table and the three
   paragraphs, which say when the owner reviews, stay word for word:

   ```mermaid
   flowchart LR
     A[approve] --> I[implement, verify, review<br/>agents] --> M[merge<br/>guided: the owner reviews each change]
     M --> P[push<br/>batched: the owner reviews the batch] --> R[release<br/>the owner, in every mode]
     M -->|batched: next plan| A
     P -->|autonomous: next plan| A
   ```

   Who takes each step in each mode is the table's and is not repeated in the diagram.

2. **The skills page** (`docs/user/skills.md`).

   - **The approver's key.** The section no longer lists the protected paths, nor compares them
     with `koryph.toml` and `trust/`: the list is the workflow page's, which it links. It keeps
     what is the skills' own: that such a plan takes an approver's key at the approval and at
     the merge in every autonomy mode, why the two `.gitattributes` files are among the paths,
     and the sentence on the main branch with its two guards. Its first sentence becomes:

     > A plan whose `files:` could match a skill, the lock, the link, or the `.gitattributes` of
     > the root or of `.agents/` takes an approver's key at the approval and at the merge, in
     > every autonomy mode: they are among the
     > [protected paths](../../assets/docs/workflow.md#autonomy).

   - **Exceptions and the shell waiver.** The last sentence goes ("While the setting is on,
     Claude Code runs no skill's inline shell, the exception's included."): the paragraph's
     first sentence says it, and its second what a project with the exception does.

3. **`koryph outdated`** (`checkRelease` in `internal/engine/outdated.go`). The three statements
   that cut the running version's number, compare the newest release with it and then treat a
   running pre-release apart become one, and the comment above them goes:

   ```go
   newer := newest != "" && compareVersions(newest, Release) > 0
   ```

   `compareVersions` already puts a pre-release before the release of its number, which
   `TestVersionOrder` covers, and the newest release is never a pre-release. `TestOutdated`
   passes unchanged, and no test is added or removed.

## Expected size

One added line of product code, the rewritten statement, for four removed. The pages lose about
12 lines: 10 of diagrams, and about 2 on the skills page, where the audit counted 5. The audit
counted 3 for `outdated.go`.

## Risks

- **One diagram carries three modes**, told apart by the labels on its edges and nodes; the
  table stays the statement of who takes each step.
- **Steps 1 and 2 change pages the site renders**: `make site-build` checks the skills page's
  link to the workflow page's Autonomy heading.
- **This repository runs the pinned release**, so its own `.koryph/docs/workflow.md` takes the
  one diagram only after the next release and `koryph upgrade`.
- **No other open plan lists these files.** 0101 changes other files of `internal/engine`, and
  0102 none of these: the three may be built in any order.
