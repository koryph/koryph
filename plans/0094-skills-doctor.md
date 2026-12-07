---
issue: none
spec: specs/skills.md
status: approved
size: 280
files:
  - internal/engine/skills.go
  - internal/engine/skills_test.go
  - internal/engine/doctor.go
  - internal/engine/plan.go
  - internal/engine/approve_test.go
  - internal/engine/merge_test.go
  - internal/engine/precommit_test.go
  - internal/engine/push_test.go
  - assets/docs/workflow.md
  - docs/user/skills.md
  - docs/user/config.md
  - docs/user/troubleshooting.md
  - docs/decisions/0005-skills.md
  - specs/skills.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0094: doctor checks every skill

A project's skills sit in one committed directory behind an approver's key, and nothing checks
what a skill holds. This plan gives `koryph doctor` one check, `skills`, that reads every skill
in the checkout and fails on what the spec refuses: more than instructions and references,
hidden content, a broken format and a wrong link. It also puts the two `.gitattributes` files
that can change how git shows a skill's files behind the approver's key
([spec](../specs/skills.md), UC3, UC6, F3, F5, F10 to F13, F15; AC4, AC8, AC13, and AC18 but
for the lock).

Left to the next plans: the lock's checks (F15, the rest of AC18), a name already installed
(F12), the reports of HTML comments and remote links, the same refusals at the fetch (AC5 to
AC7, AC19), the attributes the fetch's review diff reads (F8) and the watch's warning (AC10).

Step 3's inline-shell boundaries are F10's "holds inline shell" made exact, and step 5's string
tags and duplicated keys are F13's `name` and `description` made exact; neither adds a rule.

```mermaid
flowchart TD
  D[koryph doctor: skills] --> I[git ls-files -s:<br/>index modes 100755, 120000, 160000]
  I --> W[one walk of .agents/skills/ in the checkout,<br/>untracked files included, no link followed,<br/>no submodule entered]
  W --> A[git check-attr diff:<br/>text or binary, as git shows each file]
  A --> S[each skill: its files]
  S --> C[contents, F10, less the skill's<br/>skill.allow exceptions]
  S --> H[hidden content, F12]
  S --> F[format and limits, F13]
  S --> L[the link .claude/skills,<br/>while a skill exists]
  C --> R{a finding?}
  H --> R
  F --> R
  L --> R
  R -- yes --> X[FAIL, naming each skill or path]
  R -- no --> Y{past a limit of F13?}
  Y -- yes --> N[warn]
  Y -- no --> O[ok, naming the skills]
```

## Steps

01. **The paths** (F5). `protected` in `plan.go` gains `.gitattributes` and
    `.agents/.gitattributes`, two exact paths; `reachesProtected` and the commit and push
    guards already read that list, so the approval, the merge and the refusal on the main
    branch follow with no other code. `.agents/skills/` and `.claude/skills` each get one name,
    which `protected` and the check both use. The cut `readPlan` makes of a plan's front matter
    becomes one function, which the check also calls. The check is `internal/engine/skills.go`
    and its tests `skills_test.go`.

02. **Reading the checkout** (F3, F15). The check reads the working tree it runs in, so it sees
    a skill no commit holds yet, with three reads and no more:

    - one `git ls-files -s -z` of the two paths, for the index modes;
    - one walk of `.agents/skills/` that follows no link and enters no path the index holds as
      `160000`;
    - one `git check-attr -z --stdin diff` of the files walked, for step 4.

    A directory directly under `.agents/skills/` is a skill, named by its folder; a plain file
    there is in no skill and is not read. A file is a link when the filesystem says so or the
    index holds it as `120000`, and executable when the filesystem gives it any execute bit or
    the index holds it as `100755`. Only a regular file that is no link is opened: a link's
    target is never read. A file or directory that cannot be read, and an entry that is neither
    a directory, a regular file nor a link, is a finding that names its path. The exceptions
    are those of the config `doctor` has already loaded, none when `koryph.toml` does not load.
    The check runs no `git` against another machine and writes nothing.

03. **Contents** (F10, F11). Each finding is lifted only by a `[[skill.allow]]` entry whose
    `name` is the skill's and whose `may` holds the kind:

    | Finding                                                                                        | `may`           |
    | ---------------------------------------------------------------------------------------------- | --------------- |
    | A file under the skill's `scripts/`; an executable file; a file whose first two bytes are `#!` | `scripts`       |
    | The front-matter key `allowed-tools`; the file `agents/openai.yaml` (F12)                      | `allowed-tools` |
    | The front-matter key `hooks`                                                                   | `hooks`         |
    | Inline shell in `SKILL.md`                                                                     | `shell`         |
    | The front-matter key `shell`, `context`, `agent` or `model`                                    | none            |

    A key is a top-level key of `SKILL.md`'s front matter, matched exactly, as Claude Code
    matches it. `shell` in `may` lifts inline shell alone, never the key `shell`. Inline shell
    is looked for in `SKILL.md`, the file Claude Code runs it from, in its two forms (read at
    its skills page, 2026-12-06):

    - `!` directly followed by a backtick, at the start of a line or directly after white
      space, with or without a closing backtick; after any other character, as in
      `` KEY=!`x` ``, it is no finding, since Claude Code leaves that as text;
    - a line whose first characters, after any indentation, are three or more backticks
      directly followed by `!`.

    Nothing in steps 4 to 6 has an exception.

04. **Hidden content** (F12). Findings, each naming the file and, for a character, its code
    point:

    - a link anywhere under `.agents/skills/`, one in place of a skill's folder included;
    - a submodule entry, reported from the index: each path under `.agents/skills/` that it
      holds as `160000`;
    - a file named `.gitattributes` anywhere inside a skill;
    - in a file git treats as text: a tag character (U+E0000 to U+E007F), a zero-width
      character (U+200B, U+200C, U+200D, U+FEFF and no other) or a bidirectional control
      (Unicode's `Bidi_Control`, which Go's `unicode` package holds: U+061C, U+200E, U+200F,
      U+202A to U+202E, U+2066 to U+2069);
    - in a file git treats as text: a control character (Unicode's category Cc,
      `unicode.IsControl`) other than a tab, a line feed and a carriage return directly before
      a line feed; a lone carriage return hides what stands before it on a terminal's line.

    A file git treats as binary is read by neither scan. Text or binary is what `git diff`
    shows, observed in git 2.56.1: the file's `diff` attribute decides when it is `set` (text)
    or `unset` (binary, which the `binary` macro gives); otherwise, a driver's name included,
    the file is binary when a NUL byte is among its first 8,000 bytes. The `text` attribute
    does not change it.

05. **Format and limits** (F13). `SKILL.md` exists and opens with front matter, cut as a plan's
    is: `---` as its first line, then a closing `---` line. The YAML between decodes as a
    mapping of string keys, in which a duplicated key does not parse, and `name` and
    `description` are scalars whose resolved tag is `!!str`: `name: 123`, `description: true`,
    a null and a list are not. Findings: any of those not so; a `name` that is not 1 to 64
    characters of `a-z`, `0-9` and `-`, or is not the folder's name; a `description` that is
    empty or over 1,024 characters. The format's further rules for hyphens are not F13's and
    are not checked. Warnings: a `SKILL.md` of more than 500 lines, naming the skill; the
    descriptions of all skills together over 8,000 characters, naming the total. A character
    is a Unicode code point and a line ends in a line feed. The four figures were read again
    at their sources, the skill format's specification and Codex's skills page, on 2026-12-06.

06. **The link** (F2, F15), checked while at least one skill exists. `.claude/skills` passes
    only as a symbolic link whose target is exactly `../.agents/skills` and which the index
    holds as `120000`. Every other state is a finding that names `.claude/skills`:

    - missing: the finding gives the command `ln -s ../.agents/skills .claude/skills`;
    - a real directory: its skills move into `.agents/skills/` in a plan;
    - a link with another target, an absolute path to the same directory included;
    - the right link, which the index does not hold as `120000`: it is not tracked;
    - a plain file the index holds as `120000`: the checkout has no symbolic links and is not
      served;
    - any other file, tracked or not: it is not a symbolic link.

07. **The check** (F15; AC12's last clause). `doctor` gains one check, `skills`, after
    `pointer`. With a finding it is `FAIL`, every finding in its one line; with warnings alone,
    `warn`; otherwise `ok` with the skills' names, or `none`, and no word on what a skill is
    worth. Its `Next:` is to correct the skill through a plan, or to ask the owner for an
    exception in `koryph.toml`. `[[doctor.skip]]` applies to it as to any check.

08. **The pages**: [skills](../docs/user/skills.md) says what doctor checks in place of its
    `planned` mark: the table of step 3, the rules of steps 4 to 6 and the limits under
    [Risks](#risks). `docs/user/troubleshooting.md` gains the `skills` row, and decision
    `0005-skills.md` the row for the mechanical checks, which is the record a new check needs
    ([review](../assets/docs/review.md#runaway-checks)). The two `.gitattributes` paths join
    the protected paths where each page lists them: the skills page's section on the
    approver's key, `workflow.direct_on_main` in `docs/user/config.md` and the signatures rule
    of `assets/docs/workflow.md`.

09. **The specs**: [engine](../specs/engine.md) UC9 step 1 names the skills check, and its F15
    lists the two `.gitattributes` paths among the protected ones; tick
    [skills](../specs/skills.md) AC4, which step 10 covers again for the two paths, AC8 and
    AC13, and AC20, which `TestHarness` in `doctor_test.go` already covers with the setting
    absent and `false`; no test is added for it.

10. **Tests**, in `skills_test.go`. The fixture's primary checkout stays clean on the main
    branch, where one passing skill and the link are committed; each case changes one thing in
    a linked worktree of it, entered, on a branch that is no plan's, and runs `koryph doctor`
    there. Each asserts the `skills` line by its name and doctor's exit status: 1 with
    `FAIL  skills:` naming the finding, 0 with `ok    skills:` or `warn  skills:`. Links are
    made as links and index modes are set with `git update-index`, never left to the host's
    `core.symlinks` or `core.fileMode`.

    - AC8: the skill, written with no command and with no lock, holding `SKILL.md`, a
      reference file and an image, passes, and so does a second, untracked one;
      `ok    skills: <names>` is the whole line. Each of these fails, naming the skill and the
      finding: the key `allowed-tools`; the key `hooks`; `` !`x` `` at a line's start, after a
      space and after a tab; an indented ```` ```! ```` fence; a file under `scripts/`; an
      untracked file with an execute bit; a file the index holds as `100755` with no execute
      bit on disk; a first line `#!/bin/sh`. `` KEY=!`x` `` passes;
    - the exceptions (F11; AC5 and AC19 as doctor meets them): each of those passes with an
      exception on the main branch that names the skill and its kind, and fails with one that
      names another kind or another skill, and with the right one committed only on the
      worktree's branch; `agents/openai.yaml` fails, and passes with `allowed-tools`; the keys
      `shell`, `context`, `agent` and `model` each fail with all four kinds allowed;
    - AC18, hidden content: a link inside the folder to a file that would fail, of which the
      line names the link alone; a link in place of a skill's folder; an index entry of mode
      `160000` whose directory holds a file that would fail, of which the line names the entry
      alone; a `.gitattributes` at the skill's top and one in a folder below it; U+E0041,
      U+200B, U+200C, U+200D, U+FEFF and U+202E, an escape character, a lone carriage return
      and a NUL after 8,000 bytes of text, each in a text file: each fails, naming the file. A
      file of tabs and CR LF line ends passes;
    - git's classification (AC6 as doctor meets it): a file with a NUL among its first 8,000
      bytes that holds U+200B and an escape character passes; so does a text file holding
      both that the root `.gitattributes` gives `-diff`, and one it gives `binary`; a file
      with a NUL among its first bytes that the root `.gitattributes` gives `diff` fails;
    - read failures: a named pipe in a skill's folder fails, naming the path, and is not
      opened. A permission fault has no test: its outcome depends on the user the tests run
      as;
    - AC18, the format: no `SKILL.md`; no front matter; front matter that is not YAML; a
      duplicated `name`; no `name`; `name: 123` in a folder `123`; a `name` other than the
      folder's; one with an upper-case letter; one of 65 characters; no `description`;
      `description: true`; an empty one; one of 1,025 characters: each fails. A name of 64
      characters and a description of 1,024 two-byte characters pass;
    - the warnings (AC7 as doctor meets it): a `SKILL.md` of 501 lines gives `warn  skills:`
      naming the skill, and 500 lines give `ok`; eight valid skills whose descriptions hold
      8,001 characters together give `warn  skills:` naming that total, and 8,000 give `ok`;
      doctor exits 0 in each;
    - AC18, the link: with the skill unchanged, `.claude/skills` missing (the line holds the
      `ln -s` command), a real directory, a link to another directory, a link to the absolute
      path of `.agents/skills`, the right link untracked, a plain file the index holds as
      `100644` and an untracked plain file each fail, naming `.claude/skills`; with no skill
      and no link the line is `ok    skills: none`;
    - AC13: in a clone of the fixture with `core.symlinks` set true, and in a new worktree of
      it, `.claude/skills` is a link the index holds as `120000` that resolves to
      `.agents/skills`, `git ls-files` lists each of the skill's files once and none under
      `.claude/skills/`, and the check passes; in a clone with `core.symlinks` set false
      before its checkout the check fails and says the checkout has no symbolic links;
    - F15: with the fixture's skill present, `koryph doctor` prints `ok    skills: <name>` and
      leaves every file, the index, the refs and the git configuration as they were;
    - F5 and AC4, in the tests 0091 wrote for the other protected paths, each gaining
      `.gitattributes` and `.agents/.gitattributes`: `TestProtected` (`*` reaches both, `.git*`
      the first and `.agents/*` the second; `*.md`, `.gitattributes.md` and
      `docs/.gitattributes` reach neither); `TestMergeSkills` (with `approve` and `merge`
      delegated, a plan that lists either is refused a delegate's key at the approval and at
      the merge, and an approver's key completes both); the commit guard's and the push
      guard's tables (a commit of either on the main branch is refused with `.git*` and
      `.agents/*` in `workflow.direct_on_main`, and so is a push of one made outside a plan).

## Why koryph, not Orca

No harness scans a skill's content when it installs or loads one
([what exists already](../specs/skills.md#what-exists-already)); Claude Code's
`claude plugin validate` reports only front matter that does not parse (read). Orca installs
its own skills and reads no project's. git supplies what the check asks of it: the index modes
and which files it shows as text.

## Expected size

About 280 added lines of product code, inside the 270 to 300 an independent review of this
plan gave: reading the checkout, the index and the attributes, with its named read failures
(65), contents and exceptions (55), hidden content (40), format and limits (50), the link
(35), the check's line and messages (35). The spec's 250 did not count the attribute query,
the read failures, the YAML tags or the link's other file types; the two protected paths and
the `.gitattributes` finding add about five lines within it. Measured beside it: doctor's
`harness:claude` check, one file and two kinds of rule, is 60 lines, and 0091 landed 72 lines
where its review gave 90 to 125. Tests and pages are not counted.

## Risks

- **A check of bytes sees no attack written as prose**: the approver's reading stays the
  control ([decision](../docs/decisions/0005-skills.md)).
- **A harness loads a skill before any check**: one started in the worktree where a skill is
  written loads it at once, and nothing runs doctor at a merge. The check reports to whoever
  runs `koryph doctor` and prevents nothing (UC3).
- **`ok    skills` is that check's result alone**: doctor's verdict and exit status cover
  every check, so another check's finding fails the command beside a passing skill, and
  neither line says a skill is safe.
- **A file or directory the check cannot read fails it**, by name: a permission fault inside
  `.agents/skills/` is a finding, never a pass.
- **A file git treats as binary is read by neither scan** (F12), so hidden text in one
  passes. Scanning them would refuse about one image in three: of 633 images and PDFs
  measured on a workstation, 198 held a zero-width or bidirectional-control sequence by
  chance.
- **`.gitattributes` decides text or binary, and only an approver changes one that reaches a
  skill**: the root's and `.agents/`'s are protected paths (F5), one under `.agents/skills/`
  is under that protected directory, and one inside a skill is a finding (F12). A clone's own
  `info/attributes` and git configuration, `diff.<driver>.binary` included, are local and not
  guarded.
- **A plan whose `files:` hold `.git*` now takes an approver's key**, since it could match the
  root `.gitattributes`; `*` and `.agents/*` already did.
- **`[[doctor.skip]]` naming `skills` skips the whole check**, as for any check; it is a
  setting on the main branch, behind an approver's key.
- **The keys and the inline-shell forms are Claude Code's as read on 2026-12-06**: one it adds
  later passes until a plan adds it; the baseline setting still stops inline shell (F10).
- **WORD JOINER (U+2060) and the variation selectors are not matched**: F12 names neither.
- **Skills in a real `.claude/skills` directory are not seen** while `.agents/skills/` holds
  none (F1).
- **Grok**: whether it reads the project's skills through the link is not measured (N6);
  nothing here depends on it.
- **0095 changes `doctor.go`, the configuration and troubleshooting pages and the engine spec
  too**: the two plans are built one after the other ([plans](../assets/docs/plans.md)).
- **This repository runs the pinned release**, so the check runs here only after the next
  release.
