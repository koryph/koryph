---
issue: none
spec: specs/engine.md
status: approved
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
  - f=site/dist/workflow/workflow/index.html && test "$(sed -n '/id="autonomy"/,/id="guard-rails"/p' $f | grep -c '<pre class="mermaid">')" = 1 && for m in guided batched autonomous; do sed -n '/id="autonomy"/,/id="guard-rails"/p' $f | sed -n '/<pre class="mermaid">/,/<\/pre>/p' | grep -q $m || exit 1; done
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0103: the release's trim plan

The audit of 0.2.0 returned what to delete or merge ([engine](../specs/engine.md) UC16 step 3).
This plan is the three trims the owner chose beside the one 0102 carries. Each removes lines
and changes no behaviour. It is built after 0101, which names `.agents/skills` itself in the
workflow page's list of protected paths, the list step 2 links.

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

   - **The approver's key.** The section repeats no list of paths: the list is the workflow page's, which
     it links, and the comparison with `koryph.toml` and `trust/` goes with it. Its first two
     sentences become:

     > A plan whose `files:` could match a
     > [protected path](../../assets/docs/workflow.md#autonomy) takes an approver's key at the
     > approval and at the merge, in every autonomy mode: a plan that changes a skill, and one
     > that changes the lock or the link alone. Two of those paths are `.gitattributes` files,
     > which can change how git shows a skill's files.

     The sentence on the main branch stays, with its commit guard and its push guard.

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

4. **The drawn diagram** ([site](../specs/site.md) AC4). The built page holds a diagram as its
   text, which the reader's browser draws, so the last `verify:` command cannot see a slip in
   the diagram's syntax. After `make site-build` the reviewer runs `make site`, opens
   `http://localhost:4321/workflow/workflow/#autonomy` in a browser and confirms that the
   Autonomy section draws one diagram, with no error in its place, naming guided, batched and
   autonomous. The review note says what was seen.

## Expected size

One added line of product code, the rewritten statement, for four removed, where the audit
counted 3 saved. The pages lose about 13 lines:

| Page                      | Lines | What                                                                        |
| ------------------------- | ----- | --------------------------------------------------------------------------- |
| `assets/docs/workflow.md` | 11    | three diagrams of 16 lines and their spacing, for one of 7                  |
| `docs/user/skills.md`     | 2     | the section, about 8 lines after 0101, in about 7; the waiver's sentence, 1 |

The audit counted 5 for the skills page.

## Risks

- **One diagram carries three modes**, told apart by the labels on its edges and nodes; the
  table stays the statement of who takes each step.
- **The last `verify:` command reads the built page's text**: it finds one diagram between the
  Autonomy heading and the next, naming the three modes, where today it finds three. That the
  diagram draws is step 4's, seen by a person or an agent with a browser and by no command.
- **This repository runs the pinned release**, so its own `.koryph/docs/workflow.md` takes the
  one diagram only after the next release and `koryph upgrade`.
- **0101 also lists `assets/docs/workflow.md` and `docs/user/skills.md`**: this plan starts
  after 0101 is merged. 0102 lists none of this plan's files, and 0100 lists
  `docs/user/install.md` alone of the user pages. The old drafts 0016 (`internal/*`,
  `docs/user/*`) and 0018 (`docs/user/*`) reach `outdated.go` and the skills page by their
  globs and are not being built.
