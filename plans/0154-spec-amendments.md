---
issue: none
spec: specs/go-structure.md
status: approved
size: 1
files:
  - specs/go-structure.md
  - specs/language-guides.md
verify:
  - make lint
  - test "$(mdformat --wrap no --number - <specs/go-structure.md | git hash-object --stdin)" = c8b5b5850816b510241c2ae087e089de5c7a693c
  - test "$(mdformat --wrap no --number - <specs/language-guides.md | git hash-object --stdin)" = 6c1f2de4ec8369f41cf6127ce5e5a60d41b9069f
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0154: the go-structure and language-guides specs take the owner's 2026-12-14 amendments

On 2026-12-14 the owner accepted two amendments, drafted against `96fe50a`:

- `../research_notes/drafts/spec-go-structure-amendment.md`, changes 1 to 8: the ten rows of
  moves become three plans, drafted while the one before builds and built one at a time; the
  code added since the spike gets its homes (`orca.go`, `orca-versions.toml` and `skills.go`
  in `doctor`, the skills' path constants in `settings`, `compareVersions` in `release`,
  `branch()` in `git`). One change from the draft: `stats.go` goes to `release`, not `cli`,
  with its tests moved or added as needed. Option B (change 9) is not taken.
- `../research_notes/drafts/spec-language-guides-amendment.md`, changes 1 to 6: guides in
  koryph's own words with no licence or adaptation statement; `go fix -diff` a `[[tool]]`
  entry of the Go guide; row 4 split into 4a and 4b; the other guides built in parallel once
  4a has merged.

Today `specs/go-structure.md` still says a move builds only when no other plan is open and
lists ten move rows, and `specs/language-guides.md` still asks each guide to state its
sources' licences and calls `go fix -diff` a preview command until measured. This plan writes
the accepted text into both specs, with no proposal, option or `(unconfirmed)` mark. It is
docs only.

```mermaid
flowchart LR
  A[0133 merged:<br/>language-guides.md line 575] --> P[0154: both specs<br/>take the amendments]
  P --> M[0155: the first move<br/>of Go structure]
  P --> G[language guides row 3,<br/>then 4a]
```

**Precondition:** plan 0133 has merged. Its `files:` hold `specs/language-guides.md`, where it
rewrites the paragraph under the order of building (line 575 on `96fe50a`); this plan edits the
order's intro, flowchart and table just above it. Built on 0133's result, the two never meet in
one file at once. The language-guides `verify:` entry is the hash of the file on 0133's
result, so it fails on `96fe50a`'s.

## Steps

Each step names the amendment's change and quotes the new text; table rows are given
unpadded, and step 3 pads them. The two hash entries of `verify:` hash each file as
`mdformat --wrap no` prints it, each paragraph on one line, as the trial's result: how prose
is wrapped and tables padded does not change a hash, and an amendment left out, a word
changed, a line of a list or diagram moved or an edit outside the steps does. `make lint`
checks the format: on the steps' output before step 3 it exits 2.

1. **`specs/go-structure.md`**, the go-structure amendment:

   - **Change 1, preamble.** The paragraph "Every statement is the owner's decision of
     2026-12-06, …" becomes:

     > Every statement is the owner's decision of 2026-12-06, on the
     > [spike](../plans/0096-go-code-review-spike.md) or on a question this spec put, or a
     > finding of one of the spike's two analyses that the other does not dispute. The
     > grouping of the moves into three plans, the drafting of a move's plan while the move
     > before builds, plans building and merging one at a time, and the homes of the code
     > added since the spike are the owner's decisions of 2026-12-14. The spike's notes are in
     > `../research_notes/Go code review spike/`, beside the repository.

     The homes join the sentence because, confirmed, they carry no `(unconfirmed)` mark and
     need a source as every statement does.

   - **Change 2, UC2.** The whole use case, heading to flowchart, becomes:

     ```markdown
     ### UC2 Move the package groups of one plan

     - **Actor:** maintainer, through a plan; an implementer builds it.
     - **Goal:** the groups the plan names are in their own packages, and nothing behaves
       differently.
     - **Preconditions:** the plan's rows are next in the [order](#order-of-building).
     - **Criteria:** AC5, AC6.
     - **Main flow:**
       1. The planner writes the move's plan, with the size of F5, while the move before builds.
       2. Once the move before has merged, the plan is measured again on the main branch and
          approved.
       3. The implementer moves the groups' code as F4 allows.
       4. Every test passes.
       5. The review card shows the gross lines against `size:`.
     - **Extensions:**
       - 3a. Another plan is building: the move's build waits (F4).
       - 3b. The move needs a change of behaviour: it stops (F4).
       - 3c. Another group uses a declaration of these, or these a declaration still in
         `internal/engine`: F2.
       - 4a. A test calls package code: F4.
     ```

     ```mermaid
     flowchart LR
       D[draft and review the plan<br/>while the move before builds] --> Q{the move before merged?}
       Q -- no --> D
       Q -- yes --> P[measure again on main; approve:<br/>says it is a move; size: its gross lines]
       P --> O{another plan building?}
       O -- yes --> W[the build waits]
       W --> O
       O -- no --> M[move the groups: exports, qualifiers<br/>and moved files' paths only]
       M --> B{a change of behaviour needed?}
       B -- yes --> S[stop: that change<br/>is another plan]
       B -- no --> T[every test passes, changed only<br/>as F4 allows]
       T --> C[the card: gross lines against size:]
     ```

   - **Change 3, the package map.**

     - The intro's last sentence is followed by: "Code added since: the user's Orca and the
       skills' checks are in `doctor`, and `koryph stats` and the version order in
       `release`."

     - Row `release`, column "Holds": "Release, release next, outdated, upgrade; `koryph stats`; the version order".

     - Row `doctor`, column "Holds": "Every check of `koryph doctor`, the skills' among them;
       the user's Orca: its checks, its range file and the settings `koryph setup` writes".

     - The flowchart's lines become (arrows `plan --> release` and `release --> doctor`
       added; `stats.go` adds none):

       ```text
       report --> git --> settings
       settings --> plan & setup & format & release
       git --> job
       plan --> roles & hook & release
       format --> hook
       plan & setup & roles & job --> workflow
       plan & setup & roles & release --> doctor
       hook & workflow & release & doctor & job & format --> cli --> main[cmd/koryph]
       ```

   - **Change 4, F2's table.**

     - Row 2's first cell becomes "The glob match `matches` and `directOnMain`
       (`precommit.go`); the protected paths `protected` and `reachesProtected` (`plan.go`),
       and the skills' paths `skillsDir` and `skillsLink` (`skills.go`) that `protected`
       lists"; its other cells are unchanged.
     - Row 3 becomes "The scissors pattern `scissors` (`hooks.go`); `identAuthor`,
       `signingKey`, `requireCleanMain`, and the checkout's branch `branch` (`precommit.go`) |
       `git` | `hook` and `workflow` both read a commit message's scissors line; `workflow`,
       `release` and `doctor` share the rest, and `requireCleanMain` calls `branch`".
     - Row 5's last cell becomes "`hook`, `workflow` and `doctor` share them, and `release`'s
       `koryph stats` reads the counted lines".
     - After the `verifyEnv` row: "The version order `compareVersions` and its patterns
       `versionNumber` and `preRelease` (`outdated.go`) | `release` | `release next` and
       `doctor`'s Orca range and version checks use them; `release` is the lower of the two".

   - **Change 5, F4.** The whole requirement becomes:

     ```markdown
     - **F4 Staged, pure moves** (UC2; AC5, AC6). The code moves in three plans, rows 2 to 4 of the
       [order](#order-of-building), each moving the groups its row names, together. A move changes
       no behaviour: only where code is, the exports and the qualifiers. A test changes only in its
       package clause, imports and qualifiers; a test that calls package code and needs nothing
       else moves with that code. Two exceptions: the suite's `orcaMinimum` opens
       `orca-versions.toml` at its new path and fails the test when the file cannot be read or
       decoded; and the stats tests are moved or added as needed when `stats.go` moves with
       `release`. A case that calls its code moves to `release`, making there the repositories it
       reads; a case that also runs the built binary, as `koryph doctor`'s total beside
       `collectStats`'s, is split, and the binary's assertion stays in the end-to-end suite. A case
       that runs the binary and names a declaration of `stats.go`, as `statsHelp`, the type `stats`
       and its `text`, stays there and asserts the same through the command's output alone.

       - The next move's plan may be drafted and reviewed while the move before builds. It is
         measured again on the main branch and approved once that move merges. Plans build and
         merge one at a time.
       - The state change of F3 is not a move. It is a step of row 2, after `settings` moves, in
         its own commit, so every later move carries code that already takes its state.
       - Four tests call package code and need nothing else; each moves with its code: the
         protected paths with `settings`, the version order with `release`, Orca's range
         (`TestOrcaRange`) and the steady copy (`TestSteady`) with `doctor`.
       - Three tests call package code on the end-to-end suite's fixtures; the state step changes
         each, and no move does but the stats tests' under the second exception:
         - the slot lock's probe inside `TestRemote`: the lock becomes a parameter and the probe a
           test that needs neither the fixtures nor `TestMain`; it moves with `job`, and
           `TestRemote`'s end-to-end cases stay with the suite;
         - `TestRoleOrcaPage`'s subtest on the Orca link: its `readFirst` assertion becomes a test
           of the embedded supervisor page that needs no fixture, and moves with `roles`;
         - its assertions on the installed pages, the supervisor's link and every other role's
           lack of it, stay in the end-to-end suite;
         - the stats tests, which set six package variables before calling `collectStats`: they
           pass that state in, and the second exception places each case.
       - The end-to-end suite stays in one package with its one `TestMain`, and ends in `cli`. The
         budget test runs `koryph brief` on its fixtures and is part of it. The test of all guides
         needs no fixture and moves with `frontMatter`, in `plan`.
     ```

   - **Change 6, F5.** The requirement becomes: "**F5 A move's size** (UC2; AC6). A move
     plan's `size:` states the gross lines its moves add as koryph counts them, without
     renames, and the plan says it is a move. Row 2's `size:` is the added lines of its whole
     diff, with its moves' gross and its state step's added lines given beside it as
     estimates. How size is counted does not change ([engine](engine.md) F16)."

   - **Change 7, order of building.**

     - Intro: "Each row is one plan. A row's plan may be drafted and reviewed while the row
       before builds; rows build and merge one at a time, and a move builds only as F4
       allows. Sizes are added product lines. A move's is gross: the read-only analysis's
       estimate for its groups, raised by the lines their files have gained since and by the
       files added since. The planner measures each before approval."

     - Flowchart:

       ```mermaid
       flowchart LR
         R[1 the size rule] --> A[2 report, git, settings;<br/>then the state]
         A --> B[3 plan, setup, format, roles,<br/>job, hook, release with stats]
         B --> C[4 workflow, doctor, cli;<br/>internal/engine gone]
         C --> E[5 to 8: returned errors,<br/>types, splits]
         E --> T[9 test tables]
         T --> H[10, 11: help, completion]
         H --> P[12, 13: progress, diagnostics]
       ```

     - Table, 13 rows in place of 20; rows 5, 6 and 8 to 13 carry old rows 12, 13 and 15 to
       20 word for word, and row 7 adds `stats` to old row 14:

       | #   | Plan                                                                                                                                                                                                                                                    | `size:`                                                              |
       | --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
       | 1   | The size rule on the planner's page and in the review's refinement (F27)                                                                                                                                                                                | 1; it adds no product line                                           |
       | 2   | Move `report`, `git` and `settings`, with the declarations F2 gives them; then, in its own commit, state passed in, the slot lock's probe and `TestRoleOrcaPage`'s case on their own, the stats tests' state passed in, and `role`'s directory (F3, F4) | about 900 to 1,250: the moves 700 to 900 gross, the state 200 to 340 |
       | 3   | Move `plan` with the declarations F2 gives it; then `setup`, `format`, `roles`, `job`, `hook` and `release`, `koryph stats` with it                                                                                                                     | about 2,750 to 3,450 gross                                           |
       | 4   | Move `workflow` and `doctor`, the Orca and skills checks with it; move the dispatch and the end-to-end suite into `cli`; `internal/engine` is gone (F1)                                                                                                 | about 1,850 to 2,200 gross                                           |
       | 5   | Old row 12                                                                                                                                                                                                                                              | 300 to 490                                                           |
       | 6   | Old row 13                                                                                                                                                                                                                                              | 75 to 125                                                            |
       | 7   | Returned errors, batch 3: `approve`, `merge`, `push`, `release`, `release next`, `upgrade`, `stats`; explicit cleanup (F6, F8)                                                                                                                          | 240 to 390                                                           |
       | 8   | Old row 15                                                                                                                                                                                                                                              | 150 to 240                                                           |
       | 9   | Old row 16                                                                                                                                                                                                                                              | 1; it adds no product line; tests about -60 to -300                  |
       | 10  | Old row 17                                                                                                                                                                                                                                              | 150 to 250                                                           |
       | 11  | Old row 18                                                                                                                                                                                                                                              | 60 to 90                                                             |
       | 12  | Old row 19                                                                                                                                                                                                                                              | 65 to 110                                                            |
       | 13  | Old row 20                                                                                                                                                                                                                                              | 160 to 250                                                           |

     - From "How three figures were reached:" to "about 600 to 1,150 (N1)." becomes:

       ```markdown
       How the figures were reached:

       - Rows 1 and 9 add no product line. `koryph approve` refuses a plan without a positive
         `size:`, so each states 1.
       - Row 2: the read-only analysis estimated 450 to 650 for `settings` and the state. `config.go`
         was 215 lines; with the declarations of F2 and the call sites that gain a qualifier its move
         was 300 to 400, and `report` and `git` 280 to 360. Since then `run.go` and `config.go` gained
         36 lines, F2 gained `branch`, `skillsDir` and `skillsLink`, and `orca.go`, `skills.go` and
         `stats.go` brought about 63 lines that call the base groups: the moves are about 700 to 900.
         The state's 150 to 250 is raised by the growth of `internal/engine`, 3,557 to 4,892 lines,
         to about 200 to 340.
       - Row 3: the analysis's 2,210 to 2,870 for these groups, plus 175 lines their files gained,
         `stats.go` 345, and about 8 call sites in `orca.go` and `skills.go`.
       - Row 4: the analysis's 1,070 to 1,410 for `workflow`, `doctor` and the dispatch, plus 40
         lines their files gained, `orca.go` 427, `orca-versions.toml` 6 and `skills.go` 312.
       - Rows 5 to 7: the read-only analysis estimated 620 to 1,000 for all returned errors. It is
         divided by each batch's share of the 242 calls that stop a command today: 118, 30 and 94.

       The moves are about 5,300 to 6,550 gross, and rows 2 to 4 with row 2's state about 5,500 to
       6,900; their net is measured by each plan.
       ```

   - **Change 8, AC5 and AC6.**

     - "- [ ] AC5: once row 2 of the order merges, the slot lock's probe and
       `TestRoleOrcaPage`'s `readFirst` assertion replace no package variable and use none of
       the end-to-end suite's fixtures, and no stats test assigns a package variable; once row
       3 merges, both run in packages without the suite's `TestMain`."
     - "- [ ] AC6: a move's change to test files is package clauses, imports, qualifiers, the
       tests F4 moves with their code and F4's two exceptions, `orcaMinimum` and the stats
       tests, alone, in row 2's move commit as in rows 3 and 4; every test passes after each
       row; and each row's measured product lines are within its stated `size:`."

   Nothing else in the file changes: change 9 (option B), the amendment's reasons and its
   flagged items are not spec text.

2. **`specs/language-guides.md`**, the language-guides amendment:

   - **Change 1, preamble.** Its first sentence becomes: "Every statement is the owner's
     decision of 2026-12-06 (on question 7 of the
     [spike](../plans/0096-go-code-review-spike.md), on a guide page's requirements or on a
     question this spec put) or of 2026-12-14 (on building plans in parallel where files and
     dependencies allow, on guides in koryph's own words that adapt nothing, and on `go fix`
     as a `[[tool]]` entry), or a finding of the research a decision rests on." The rest of
     the paragraph is unchanged.

   - **Change 2, guides in koryph's own words.**

     - UC7's criteria: "AC4 to AC8, AC28, AC31, AC33, AC34, AC36."

     - UC7's extensions 1a and 1b become one: "1a. A source the research did not read (PEP
       257, PEP 484, every TypeScript source): the plan reads it before the page cites it
       (F11)."

     - F8 becomes: "**F8 Sources** (UC7; AC5, AC31). A guide is written in koryph's own words
       and carries the Apache-2.0 header every koryph page does. It cites and links each
       authoritative reference, in the order they win where they differ, and the project's own
       page wins over all. It copies and adapts no source's text, and states no source's
       licence and nothing about adaptation. A guide links one level deep and restates no guide
       it links."

     - F11's references: "(UC7; AC5, AC31)".

     - F11's table: column 2's title becomes "Cited and linked as sources"; column 3's title,
       column 4 (but the `go` row, change 3) and the paragraph after the table are unchanged.
       Columns 2 and 3 become:

       | Guide        | Cited and linked as sources                                                                                                                                       | Linked or named only                                                                |
       | ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
       | `bash`       | Google's Shell Style Guide                                                                                                                                        | ShellCheck's findings (a tool: run, never copied)                                   |
       | `go`         | go.dev: Effective Go, Code Review Comments, module layout, the errors and `slog` posts, table tests; Google's Go Style Guide; Uber's guide where those are silent | JetBrains' `go-modern-guidelines`, read and cited; koryph neither ships nor runs it |
       | `rust`       | The Rust API Guidelines and the Rust Style Guide                                                                                                                  | Microsoft's Pragmatic Rust Guidelines (too long to load)                            |
       | `python`     | PEP 8; Google's Python Style Guide; PEP 257 and PEP 484, once read                                                                                                | None                                                                                |
       | `javascript` | MDN's JavaScript code style                                                                                                                                       | ESLint's recommended rules. Google's guide is no longer updated                     |
       | `typescript` | Google's TypeScript Style Guide and the TypeScript handbook, once read                                                                                            | typescript-eslint's recommended rules (a tool: run, never copied)                   |
       | `svelte`     | Svelte's and SvelteKit's docs for models                                                                                                                          | Svelte's official best-practices skill, named as one to authorise                   |

     - N5: "| N5 | Compliance | Text copied or adapted from a source: 0 | the review of the
       guide's plan | no |".

     - AC5's clause "its references by URL with their licences, in order of authority;"
       becomes "its references, each linked, in order of authority;".

     - AC31 becomes: "- [ ] AC31: each guide's page carries the Apache-2.0 header, cites and
       links each source, and holds no text copied or adapted from any source and no statement
       of a source's licence or of adaptation."

     - AC32 is deleted; its number is not reused.

     - Out of scope: "Judging a source's licence beyond what the guide's plan records." is
       deleted.

   - **Change 3, `go fix -diff` an entry.**

     - F9's first bullet under the table becomes: "A preview command becomes an entry only
       when its check is measured to fail, with an exit status other than 0, on a finding.
       The Go guide lists `go fix` as a `[[tool]]` entry whose check is `go fix -diff`: at the
       Go version koryph's dev shell pins, it exits 1 when it has a change to show, and the Go
       guide's plan records that measure."
     - F11's `go` row, column 4: "gofmt, `go vet`, staticcheck and `go fix`, entries (F9)".
     - AC27 becomes: "- [ ] AC27: the Go guide lists `go fix` as a `[[tool]]` entry whose
       check is `go fix -diff`, and its plan records that `go fix -diff` exits other than 0, at
       the Go version koryph's dev shell pins, when it has a change to show."
     - AC26 and UC3 1a are unchanged.

   - **Change 4, F22** becomes: "**F22 koryph's own checks** (UC3; AC30). koryph's repository
     adds staticcheck to its own checks: staticcheck joins the dev shell and a staticcheck
     entry its `koryph.toml`, beside the `golines` and `go vet` entries it holds."

   - **Change 5, order of building.**

     - Intro: "Each row is one plan, except row 4, which is two, 4a and 4b, and row 6, which is
       six. A plan builds once the plans its arrows come from have merged; plans whose
       prerequisites have merged and whose `files:` share nothing build together. Guides,
       pages and tests add no product line, and `flake.nix` does; `koryph approve` refuses a
       plan without a positive `size:`, so such a plan states 1."

     - The flowchart's last three lines become:

       ```text
       B --> G[4a the Go guide and<br/>the one test of all guides]
       G --> S[6 the Bash guide]
       G --> O[6 the other five guides,<br/>one plan each, in parallel]
       S --> L[4b loading]
       G --> K[5 koryph's own checks]
       ```

     - Row 4 becomes two rows:

       - "| 4a | The Go guide and the one test of all guides: `go` as the model for the others,
         with its `[[tool]]` entries, `go fix`'s among them, measured, and the test of F4 (F4
         to F11, F21) | 1 |"
       - "| 4b | Loading: `guides:`, `skills:` and their three, composition and the skills'
         lines, the planner's index, the pages' sentences, doctor's check and `info` line, the
         budget test's report of the starts with the guides shipped by then, the audit's step,
         the decision record and the skills spec's Problem sentence unmarked as planned (F2,
         F4, F5, F12 to F17, F19, F23) | The planner's to argue: the spike estimated about 60
         lines for an earlier form, without the index, `skills:`, the three or the `info` line
         |"

     - Row 6's plan cell: "The other six guides, one plan each, in any order, once 4a has
       merged: `bash`, `rust`, `python`, `javascript`, `typescript`, `svelte`. Each plan reads
       its sources first. They share no file with each other or with 4b, and build in
       parallel; 4b waits for `bash`".

     - Rows 1, 2, 3 and 5 and 0133's paragraph after the table are unchanged.

   - **Change 6, AC35 and AC37.** "from row 4." becomes "from row 4b." in both.

   Nothing else in the file changes.

3. **Format** both files with `koryph fmt specs/go-structure.md specs/language-guides.md`,
   which pads the tables.

## Expected size

1: no product line. Measured in a scratch clone of `96fe50a` with 0133's tip `bd81974`'s two
specs, after `koryph fmt`, by `git diff --numstat` against `bd81974`:
`specs/go-structure.md` +150 −107, `specs/language-guides.md` +56 −50 (docs, `*.md`).
`koryph approve` refuses a `size:` that is not positive, so it states 1.

## Trial

The steps were applied by a script to the two specs as they stand at `bd81974`, the tip of
branch `plan/0133-role-start-budget`, in a scratch clone of `96fe50a`, then formatted with a
`koryph` built from that clone. Every replacement matched its old text exactly once. A second
`koryph fmt` left both hashes unchanged.

- Applied and formatted: `make lint` exit 0; both hash entries exit 0.
- Applied, before step 3: `make lint` exit 2.
- F5 and F22 of each spec rewrapped to other line breaks, then formatted: both hash entries
  exit 0.
- `96fe50a`'s `specs/go-structure.md` and `bd81974`'s `specs/language-guides.md`: both hash
  entries exit 1.
- F2's row 2 without the skills' paths, "three plans" made "four plans" in the preamble, or
  two lines of the Go package map's flowchart joined into one: the go-structure entry exits 1.
  The joined lines pass `make lint`.
- F22 left as on `bd81974`, F8 or AC31 without the clause on licences and adaptation, or F19
  taken out of its list and formatted: the language-guides entry exits 1.

If 0133 merges with a `specs/language-guides.md` other than `bd81974`'s, the steps are applied
to it again and its hash replaced before approval.

## Risks

- **Plans that cite old rows.** Plan 0135 names "row 4 (loading, with the Go guide)" as its
  precondition (now 4a), and plan 0133 says AC22 waits for the planner's index "(row 4)" (now
  4b). Those plans' texts are theirs to change; this plan changes only the specs.
- **Parallel building and one at a time.** language-guides now builds plans whose files share
  nothing together, and go-structure's moves build one at a time; each spec states its own
  rule, and neither names the other's plans.

## Open questions for the owner

1. **The issue.** No tracker issue was named for this work; `issue: none` until one is.
2. **The stats tests.** F4's second exception reads "moved or added as needed" as: a case that
   calls `stats.go`'s code moves to `release` and makes its repositories there; a case that also
   runs the built binary is split; a case that runs the binary and names `stats.go`'s
   declarations stays end to end and asserts through the command's output. Accept the wording,
   or name another.
3. **Rows 3 and 4 are uneven.** With `stats.go` in `release`, row 3 (2,750 to 3,450) is larger
   than row 4 (1,850 to 2,200); `release` and `stats.go` in row 4 would give 1,950 to 2,550 and
   2,650 to 3,100. The steps keep `release` in row 3, as accepted.
