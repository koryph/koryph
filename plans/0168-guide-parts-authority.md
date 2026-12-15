---
issue: none
spec: specs/language-guides.md
status: approved
size: 1
files:
  - specs/language-guides.md
verify:
  - make lint
  - test "$(mdformat --wrap no --number - <specs/language-guides.md | git hash-object --stdin)" = 5f889bfd0ceb6670bc3ff4c44e38665733ae7d4c
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0168: the language-guides spec takes the owner's 2026-12-15 decisions on tests, parts and authority

The guide drafts for Bash, Rust, Python, JavaScript, TypeScript and Svelte each asked the owner
three things the spec leaves open: whether a guide names a test tool, where a pattern goes that
none of F10's parts fits, and which source wins where they differ, which F11 says only for Go.
This plan writes the owner's answers, under [Decisions](#decisions), into
`specs/language-guides.md`. It is docs only.

```mermaid
flowchart LR
  A[0154 merged:<br/>the spec's 2026-12-14 text] --> P[0168: tests, parts<br/>and authority]
  P --> G[the four other active<br/>guides' plans follow it]
```

**Precondition:** plan 0154 has merged. It rewrites the preamble's first sentence and F11's
table, both of which this plan's steps edit; the steps quote the text as 0154 leaves it.

## Decisions

The owner decided on 2026-12-15:

1. "Tests: guides other than Go stay neutral on test tools; each says how tests are named and
   written per its sources and leaves the runner to the project's own page (it may name a
   runner only where a naming convention depends on it, saying so)."
2. "Parts: a guide keeps F10's six parts and may add a part its language needs (Types, Code,
   Expressions, Components, Reactivity...)."
3. "Order of authority for every language other than Go: formatter's output, then the
   language maintainers' own guide, then the other guide F11 cites for it; a language whose
   maintainers publish no guide skips that rank. Go keeps the order F11 already states,
   unchanged: plan 0168 must not edit Go's order sentence or verify that it is gone."
4. "Every other former open question: the draft's own proposal, as drafted." The plan has no
   tracker issue: `issue: none`.
5. "Scope: Python and JavaScript guides are parked; nothing may depend on them."

## Steps

Each step quotes the old text and the text it gains or becomes. Nothing else in the file
changes.

1. **Preamble.** In the first sentence, "and on `go fix` as a `[[tool]]` entry), or a finding"
   becomes "and on `go fix` as a `[[tool]]` entry) or of 2026-12-15 (on test tools, a guide's
   parts, the order of authority and the parked Python and JavaScript guides), or a finding".
   Every statement of the spec names its decision there.

2. **F6**, its second bullet (decision 1). After "A project that chose one says so in its own
   page (F17)." it gains: "Every other guide names no test tool, runner or assertion library, except a runner where a naming convention depends on it, and then says so. It says how tests are named and written where its sources give that guidance, and says so where they give none."

3. **F10** (decision 2). After "checks, for reviewers (what no tool sees), sources." it gains:
   "A guide keeps these six guide parts and may add one its language needs, such as types,
   code, expressions, components or reactivity."

4. **F11** (decisions 3 and 5).

   - The lead "(UC7; AC5, AC31). Seven:" becomes "(UC7; AC5, AC31). Seven. Five are active:
     `go`, `bash`, `rust`, `typescript` and `svelte`. `python` and `javascript` are parked: no plan builds them and nothing depends on them."

   - For every guide but Go, column 2 lists its sources in their rank; Go's cell keeps its
     order and the Go sentence below ranks them. Three cells change; the `bash`, `go`,
     `javascript` and `svelte` cells are unchanged:

     | Guide        | Cited and linked as sources                                                 |
     | ------------ | --------------------------------------------------------------------------- |
     | `rust`       | The Rust Style Guide, then the Rust API Guidelines                          |
     | `python`     | PEP 8, with PEP 257 and PEP 484 once read; then Google's Python Style Guide |
     | `typescript` | The TypeScript handbook, once read; then Google's TypeScript Style Guide    |

   - The paragraph after the table: the Go sentence, "The Go guide's order of authority:
     gofmt's output, then Code Review Comments and Google's guide, then Effective Go, then
     Uber's only where those are silent.", is unchanged and is followed by: "Every other
     guide's order of authority is its formatter's output, then its language maintainers' own
     guides, then the other guide this table cites for it, in the order the table lists them.
     A rank with no guide is skipped: the maintainers of Bash and JavaScript publish none, and
     Rust and Svelte have no other." The Svelte sentence is unchanged.

   - TypeScript's "Tools it lists" cell, "As `javascript`, and `tsc --noEmit`", becomes "The
     project's ESLint with typescript-eslint's recommended rules, Prettier or its equivalent,
     and `tsc --noEmit`".

5. **Order of building** (decision 5).

   - The intro's "and row 6, which is six" becomes "and row 6, which is four".
   - In the diagram, "6 the other five guides,<br/>one plan each, in parallel" becomes "6 the
     other three guides,<br/>one plan each, in parallel".
   - Row 6's "The other six guides, one plan each, in any order, once 4a has merged: `bash`,
     `rust`, `python`, `javascript`, `typescript`, `svelte`." becomes "The other four active
     guides, one plan each, in any order, once 4a has merged: `bash`, `rust`, `typescript`,
     `svelte`."

6. **AC5** (decisions 1 and 5). "AC5: each of the seven guides holds" becomes "AC5: each of the five active guides of F11 holds", and "no pattern that a tool it names rewrites or reports" becomes "no pattern that a check it lists under F9 rewrites or reports": a guide may then explain a naming convention its runner depends on (F6).

7. **AC25** (decision 1). "AC25: every tool a guide names has exactly one form of F9." becomes
   "AC25: every tool a guide lists as a check (formatter, linter, fixer or type checker) has exactly one form of F9; a test runner it names only where a naming convention depends on it (F6) needs none."

8. **Format** with `koryph fmt specs/language-guides.md`, which pads the table.

The hash entry hashes the spec as `mdformat --wrap no` prints it, each paragraph on one line:
how prose is wrapped and the table padded does not change it, and a step left out, a word
changed or an edit outside the steps does. `make lint` checks the format.

## Expected size

1: no product line. Measured in the trial by `git diff --no-index --numstat`, formatted spec
before and after: `specs/language-guides.md` +20 −22 (docs, `*.md`). `koryph approve` refuses a
`size:` that is not positive, so it states 1.

## Trial

To rerun on main before approval, once 0154 has merged. In a scratch clone of `d56814c`,
`specs/go-structure.md` and `specs/language-guides.md` were set to 0154's result, its branch
tip `d2aba02`: both of 0154's hash entries exited 0. A script applied steps 1 to 7, each old
text matching exactly once, and `koryph fmt` formatted the spec.

- Both verify entries parse as plain YAML strings and pass `sh -n`.
- Applied and formatted: `make lint` exit 0; the hash entry exit 0.
- The spec as 0154 leaves it: the hash entry exits 1.
- One of each mutation, the hash entry exits 1: the preamble's clause, F6's "and then says so" or "and says so where they give none", F11's skip sentence, F11's parked sentence or AC25's runner clause removed; F6's "or assertion library" dropped or its ban back to "neutral on test tools"; F6's "where its sources give that guidance" back to "as its sources do"; F11's "until a project uses them" restored; AC5's "a check it lists under F9" back to "a tool it names" or "under F9" dropped; AC25's "or type checker" dropped or its list back to "every formatter, linter and fixer a guide names"; "reactivity"
  dropped from F10; "guide parts" back to "pattern parts"; the old TypeScript sources or tools
  cell restored; Go's order sentence edited; row 6's intro back to "six", the diagram's to
  "five" or the row's list given `python` and `javascript` again; AC5's "seven" or AC25's
  "every tool" restored.
- The new sentences wrapped across lines at other points: the hash entry exits 0.

## Risks

- **Guide plans that differ.** The Bash, Rust, TypeScript and Svelte guide plans follow this
  plan's ranks and test rule; one drafted against other text changes to match. Go's order is
  unchanged, so plan 0134 does not change. The Python and JavaScript guides are parked:
  nothing here depends on them.
