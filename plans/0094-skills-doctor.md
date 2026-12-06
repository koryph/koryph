---
issue: none
spec: specs/skills.md
status: draft
size: 250
files:
  - internal/engine/skills.go
  - internal/engine/skills_test.go
  - internal/engine/doctor.go
  - internal/engine/plan.go
  - docs/user/skills.md
  - docs/user/troubleshooting.md
  - docs/user/install.md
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
hidden content, a broken format and a wrong link ([spec](../specs/skills.md), UC3, UC6, F3, F10
to F13, F15; AC8, AC13, and AC18 but for the lock).

Left to the next plans: the lock's checks (F15, the rest of AC18), a name already installed
(F12), the reports of HTML comments and remote links, the same refusals at the fetch (AC5 to
AC7, AC19) and the watch's warning (AC10).

```mermaid
flowchart TD
  D[koryph doctor: skills] --> W[one walk of .agents/skills/ in the checkout,<br/>untracked files included]
  D --> I[one git ls-files -s:<br/>index modes 100755, 120000, 160000]
  W --> S[each skill: its files, with<br/>path, bytes and kind]
  I --> S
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

01. **The names**: `.agents/skills/` and `.claude/skills` each get one name, which `protected`
    in `plan.go` and the check both use. The cut `readPlan` makes of a plan's front matter
    becomes one function, which the check also calls. The check is `internal/engine/skills.go`
    and its tests `skills_test.go`.

02. **Reading the checkout** (F3, F15). The check reads the working tree it runs in, so it sees
    a skill no commit holds yet: one walk of `.agents/skills/` that follows no link, and one
    `git ls-files -s -z` of the two paths for the index modes. A directory directly under
    `.agents/skills/` is a skill, named by its folder; a plain file there is in no skill and is
    not read. Each file of a skill carries its path in the skill, its bytes and its kind:

    - a link, when the filesystem says so or the index holds it as `120000`;
    - a submodule entry, when the index holds it as `160000`;
    - executable, when the filesystem gives it any execute bit or the index holds it as
      `100755`.

    One function takes a skill's name, those files and the skill's exceptions and returns its
    findings and warnings, so that the next plan's fetch can hand it a git tree. No finding
    quotes a file's content: it names the skill, the path and the rule. The check runs no `git`
    against another machine and writes nothing.

03. **Contents** (F10, F11). Each finding is lifted only by a `[[skill.allow]]` entry, read
    from the main branch as `loadConfig` reads it today, whose `name` is the skill's and whose
    `may` holds the kind:

    | Finding                                                                                        | `may`           |
    | ---------------------------------------------------------------------------------------------- | --------------- |
    | A file under the skill's `scripts/`; an executable file; a file whose first two bytes are `#!` | `scripts`       |
    | The front-matter key `allowed-tools`; the file `agents/openai.yaml` (F12)                      | `allowed-tools` |
    | The front-matter key `hooks`                                                                   | `hooks`         |
    | Inline shell in `SKILL.md`                                                                     | `shell`         |
    | The front-matter key `shell`, `context`, `agent` or `model`                                    | none            |

    A key is a top-level key of `SKILL.md`'s front matter, matched exactly, as Claude Code
    matches it. Inline shell is Claude Code's two forms, looked for in `SKILL.md`, the file it
    runs them from: `` !` `` at the start of a line or directly after a space or a tab, and a
    line that opens a fence with ```` ```! ```` (both read at its skills page, 2026-12-06).
    Nothing in steps 4 to 6 has an exception.

04. **Hidden content** (F12). Findings, each naming the file and, for a character, its code
    point:

    - a link or a submodule entry anywhere under `.agents/skills/`, one in place of a skill's
      folder included;
    - in any file, read as UTF-8 with invalid bytes passed over: a tag character (U+E0000 to
      U+E007F), a zero-width character (the four that Unicode names so: U+200B, U+200C, U+200D,
      U+FEFF) or a bidirectional control (Unicode's `Bidi_Control`, which Go's `unicode` package
      holds: U+061C, U+200E, U+200F, U+202A to U+202E, U+2066 to U+2069);
    - in a file git treats as text, a control character (Unicode's category Cc,
      `unicode.IsControl`) other than a tab, a line feed and a carriage return directly before
      a line feed; a lone carriage return hides what stands before it on a terminal's line.

    git's rule for text, observed in git 2.56.1: a file is binary when a NUL byte is among its
    first 8,000 bytes, and text otherwise.

05. **Format and limits** (F13). `SKILL.md` exists and opens with front matter, cut as a plan's
    is: `---` as its first line, then a closing `---` line. The YAML between parses as a
    mapping in which `name` and `description` are strings. Findings: any of those not so; a
    `name` that is not 1 to 64 characters of `a-z`, `0-9` and `-`, or is not the folder's name; a
    `description` that is empty or over 1,024 characters. Warnings: a `SKILL.md` of more than 500
    lines; the descriptions of all skills together over 8,000 characters. A character is a
    Unicode code point and a line ends in a line feed. The four figures were read again at
    their sources, the skill format's specification and Codex's skills page, on 2026-12-06.

06. **The link** (F2, F15), checked while at least one skill exists. Findings, each naming
    `.claude/skills`:

    - it is missing: the finding gives the command `ln -s ../.agents/skills .claude/skills`;
    - it is a real directory: its skills move into `.agents/skills/` in a plan;
    - it is a link whose target is not exactly `../.agents/skills`, an absolute path to the same
      directory included;
    - it is a link the index does not hold as `120000`: it is not tracked;
    - it is a plain file the index holds as `120000`: the checkout has no symbolic links and is
      not served.

07. **The check** (F15; AC12's last clause). `doctor` gains one check, `skills`, after
    `pointer`. With a finding it is `FAIL`, every finding in its one line; with warnings alone,
    `warn`; otherwise `ok` with the skills' names, or `none`, and no word on what a skill is
    worth. Its `Next:` is to correct the skill through a plan, or to ask the owner for an
    exception in `koryph.toml`. `[[doctor.skip]]` applies to it as to any check.

08. **The pages**: [skills](../docs/user/skills.md) says what doctor checks in place of its
    `planned` mark: the table of step 3, the rules of steps 4 to 6 and the limits under
    [Risks](#risks). `docs/user/troubleshooting.md` gains the `skills` row,
    `docs/user/install.md` the skills in its list of what a project commits, and decision
    `0005-skills.md` the row for the mechanical checks, which is the record a new check needs
    ([review](../assets/docs/review.md#runaway-checks)).

09. **The specs**: [engine](../specs/engine.md) UC9 step 1 names the skills check; tick
    [skills](../specs/skills.md) AC8 and AC13, and AC20, which 0091 met and left unticked.

10. **Tests**, in `skills_test.go`, each through `koryph doctor` on a fixture whose one skill
    and tracked link pass, changed in one respect:

    - AC8: the skill, written with no command and with no lock, holding `SKILL.md`, a
      reference file and an image, passes, tracked and untracked alike, and
      `ok    skills: <name>` is the whole line. Each of these fails, naming the skill and the
      finding: the key `allowed-tools`; the key `hooks`; `` !`x` `` at a line's start and after
      a space; a ```` ```! ```` fence; a file under `scripts/`; an untracked file with an
      execute bit; a tracked file the index holds as `100755` with no execute bit on disk; a
      first line `#!/bin/sh`;
    - the exceptions (F11; AC5 and AC19 as doctor meets them): each of those passes with an
      exception that names the skill and its kind, and fails with one that names another kind
      or another skill; `agents/openai.yaml` fails, and passes with `allowed-tools`; the keys
      `shell`, `context`, `agent` and `model` each fail with all four kinds allowed;
    - AC18, hidden content: a link inside the folder; a link in place of a skill's folder; an
      index entry of mode `160000`; U+E0041, U+200B, U+200C, U+200D, U+FEFF and U+202E, each in
      a text file and in a file whose first bytes hold a NUL; an escape character, a lone
      carriage return and a NUL after 8,000 bytes of text: each fails, naming the file. A file
      of tabs and CR LF line ends passes, and so does an escape character in a file with a NUL
      among its first 8,000 bytes;
    - AC18, the format: no `SKILL.md`; no front matter; front matter that is not YAML; no
      `name`; a `name` other than the folder's; one with an upper-case letter; one of 65
      characters; no `description`; an empty one; one of 1,025 characters: each fails. A name
      of 64 characters and a description of 1,024 two-byte characters pass;
    - the warnings (AC7 as doctor meets it): a `SKILL.md` of 501 lines, and two skills whose
      descriptions hold 8,001 characters together, each give `warn  skills:` and exit 0; 500
      lines and 8,000 characters give `ok`;
    - AC18, the link: with the skill unchanged, `.claude/skills` missing (the line holds the
      `ln -s` command), a real directory, a link to another directory, a link to the absolute
      path of `.agents/skills` and the right link untracked each fail, naming `.claude/skills`;
      with no skill and no link the line is `ok    skills: none`;
    - AC13: in a clone of the fixture and in a new worktree of it, `.claude/skills` is a link
      the index holds as `120000` that resolves to `.agents/skills`, `git ls-files` lists each
      of the skill's files once and none under `.claude/skills/`, and the check passes; in a
      clone made with `core.symlinks` off the check fails and says the checkout has no
      symbolic links;
    - F15: with the fixture's skill present, `koryph doctor` leaves every file, the index, the
      refs and the git configuration as they were.

## Why koryph, not Orca

No harness scans a skill's content when it installs or loads one
([what exists already](../specs/skills.md#what-exists-already)); Claude Code's
`claude plugin validate` reports only front matter that does not parse (read). Orca installs
its own skills and reads no project's. git supplies what the check asks of it: the index modes
and its rule for text.

## Expected size

About 250 added lines of product code, the spec's target, inside the 215 to 270 an independent
review of 0091 gave for the scan and its diagnostics: reading the checkout and the index (45),
contents and exceptions (55), hidden content (45), format and limits (45), the link (30), the
check's line and messages (30). Measured beside it: doctor's `harness:claude` check, one file
and two kinds of rule, is 60 lines, and 0091 landed 72 lines where that review gave 90 to 125,
a ratio that would put this plan near 170. Tests and pages are not counted.

## Risks

- **A check of bytes sees no attack written as prose**: the approver's reading stays the
  control ([decision](../docs/decisions/0005-skills.md)).
- **Nothing runs doctor at a merge**: a hand-written skill is checked when someone runs
  `koryph doctor` (UC3).
- **`[[doctor.skip]]` naming `skills` skips the whole check**, as for any check; it is a
  setting on the main branch, behind an approver's key.
- **`.gitattributes` is not read**: a line there that makes git show a text file as binary, or
  a binary one as text, does not change the check's rule.
- **The keys and the inline-shell forms are Claude Code's as read on 2026-12-06**: one it adds
  later passes until a plan adds it; the baseline setting still stops inline shell (F10).
- **Skills in a real `.claude/skills` directory are not seen** while `.agents/skills/` holds
  none (F1).
- **Grok**: whether it reads the project's skills through the link is not measured (N6);
  nothing here depends on it.
- **This repository runs the pinned release**, so the check runs here only after the next
  release.

## Open for the owner

1. **Hidden Unicode in a file that is not text.** F12 refuses it in any file and F10 allows
   images. Read as bytes, 198 of 633 images and PDFs on a workstation (median under 5 KB) hold
   a zero-width or bidirectional-control sequence by chance, so step 4 as written refuses
   about one image in three. Either F12 stands as written, or the rule leaves out a file that
   git treats as binary and that is not valid UTF-8, which passes an image and also a text
   file given a NUL and one invalid byte. The tests of step 10 hold under both.
2. **`may = ["shell"]` and the key `shell`.** F11's four kinds are what F10's first sentence
   refuses, so step 3 lets no exception lift the key `shell`, which only names the shell that
   inline commands run in (read). Should the kind `shell` lift it?
3. **Zero-width.** Step 4 takes the four characters Unicode names so. WORD JOINER (U+2060) and
   the variation selectors, which the research listed beside them, are not in F12 and pass.
4. **The format's hyphen rules.** The skill format also forbids a `name` that starts or ends
   with a hyphen or holds two in a row (read, 2026-12-06). F13 does not, and step 5 follows
   F13.
5. **HTML comments and remote links.** F12 reports them and F15 gives doctor no line for
   them, so this plan leaves both to the fetch.
