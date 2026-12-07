<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Skills

A skill is a folder of instructions and references that a harness loads when the work calls for
it. A project keeps its skills in one committed directory, which Codex and Claude Code are observed
to read ([spec](../../specs/skills.md), [decision](../decisions/0005-skills.md)).

```mermaid
flowchart LR
  S[.agents/skills/name/<br/>on the main branch] --> C[Codex reads .agents/skills/]
  S --> L[.claude/skills,<br/>a tracked relative link] --> H[Claude Code reads it]
  L -.-> G[Grok: not yet measured]
```

## Where skills live

Each skill is a folder `.agents/skills/<name>/` that holds `SKILL.md` and its references. Codex
reads `.agents/skills/`. Claude Code reads `.claude/skills`, a tracked relative link to the same
directory, made once from the project's top:

```sh
ln -s ../.agents/skills .claude/skills
```

A checkout without symbolic links gets the link as a plain file, and Claude Code finds no skill.
Whether Grok reads the project's skills through the link is not yet measured.

## Writing one by hand

1. A plan lists the skill's folder as `.agents/skills/<name>/*` in its `files:`, and
   `.claude/skills` too while the link is missing. An approver's key approves it.
2. On the plan's branch, write `SKILL.md` and its references, and make the link if it is
   missing.
3. An approver reads the change and merges the plan with their own key.

A change or a removal of a skill is a plan under the same rule. Fetching a skill from a source
the project lists: **Status:** planned.

## The approver's key

A plan whose `files:` could match `.agents/skills` itself, `.agents/skills/`, `.agents/skills.lock`, `.claude/skills`,
`.gitattributes` or `.agents/.gitattributes` takes an approver's key at the approval and at the
merge, in every autonomy mode, as a plan that changes `koryph.toml` or `trust/` does
([autonomy](../../assets/docs/workflow.md#autonomy)). The two `.gitattributes` files can change
how git shows a skill's files. None of these paths may change directly on the main branch,
whatever `workflow.direct_on_main` lists: the commit guard refuses such a commit there, and the
push guard refuses one that reached the main branch outside a merged plan.

## Exceptions and the shell waiver

A `[[skill.allow]]` entry in `koryph.toml` names a skill and what it may hold beyond
instructions and references ([configuration](config.md#koryphtoml)); `koryph doctor` reads the
entries on the main branch.

The `claude` baseline sets `disableSkillShellExecution` to `true`, so Claude Code runs no skill's
inline shell, and `koryph doctor`'s `harness:claude` check fails without it. A project that allows
a skill `shell` also turns the setting off in `.claude/settings.json` and records a
`[[harness.waive]]` entry whose `rule` is `disableSkillShellExecution` and which gives a reason.
While the setting is on, Claude Code runs no skill's inline shell, the exception's included.

## What doctor checks

`koryph doctor`'s `skills` check reads every skill in the working tree it runs in, untracked
files included, with the index's modes and git's `diff` attribute, runs no `git` against another
machine and writes nothing. A folder directly under `.agents/skills/` is a skill; a file there is
in no skill and is not read. A file or directory it cannot read, and an entry that is neither a
file, a directory nor a link, is a finding. The line is `FAIL` with every finding, naming the
skill or the path; `warn` with warnings alone; otherwise `ok` with the skills' names, or `none`.

```mermaid
flowchart LR
  T[working tree, index modes,<br/>git's diff attribute] --> C{contents, hidden content,<br/>format, link}
  C -- a finding --> F[FAIL]
  C -- past a limit --> W[warn]
  C -- neither --> O[ok: the skills' names]
```

**Contents.** A `[[skill.allow]]` entry that names the skill and lists the kind in `may` lifts
the finding; nothing else has an exception.

| Finding                                                                                        | `may`           |
| ---------------------------------------------------------------------------------------------- | --------------- |
| A file under the skill's `scripts/`; an executable file; a file whose first two bytes are `#!` | `scripts`       |
| The front-matter key `allowed-tools`; the file `agents/openai.yaml`                            | `allowed-tools` |
| The front-matter key `hooks`                                                                   | `hooks`         |
| Inline shell in `SKILL.md`                                                                     | `shell`         |
| The front-matter key `shell`, `context`, `agent` or `model`                                    | none            |

A file is executable when it has an execute bit or the index holds it as `100755`. Inline shell
is `` !` `` at a line's start or after white space, a no-break space included, and a line whose
first characters, after any indentation, are three or more backticks followed by `!`.
`` KEY=!`x` `` is text.

**Hidden content.** A finding: a symbolic link anywhere under `.agents/skills/` (one the index
holds as `120000` included; its target is never read), a submodule entry inside a skill or in place of `.agents/skills` itself, and a `.gitattributes`
inside a skill. In a file git shows as text, also a tag character (U+E0000 to U+E007F), a
zero-width character (U+200B, U+200C, U+200D, U+FEFF), a bidirectional control and any control
character but a tab, a line feed and a carriage return before a line feed; the finding names a
file's first such character. A file is text when its `diff` attribute is set, binary when it is
unset (`-diff`, `binary`), and otherwise binary when a NUL is among its first 8,000 bytes, as
`git diff` decides.

**Format.** `SKILL.md` opens with front matter between two `---` lines that parses as YAML,
with no duplicated key and every key a string. `name` is a string of 1 to 64 characters of
`a-z`, `0-9` and `-`, the folder's name; `description` is a string of 1 to 1,024 characters. A
warning: a `SKILL.md` over 500 lines, and the descriptions of all skills together over 8,000
characters.

**The link**, while a skill exists: `.claude/skills` passes only as a symbolic link to exactly
`../.agents/skills` that the index holds as `120000`. Missing, the finding gives the `ln -s`
command; a real directory's skills move into `.agents/skills/` in a plan; a plain file the index
holds as `120000` means the checkout has no symbolic links, which is not served.

Known limits:

- A check of bytes sees no attack written as prose; the approver's reading is the control.
- A harness started where a skill is written loads it at once, and nothing runs doctor at a
  merge: the check reports and prevents nothing. `ok` says that check passed, never that a
  skill is safe.
- A file git shows as binary is not scanned. A clone's own `info/attributes` and git
  configuration, `diff.<driver>.binary` included, are local and not guarded.
- A plan whose `files:` hold `.git*` takes an approver's key, since it could match the root
  `.gitattributes`.
- `[[doctor.skip]]` naming `skills` skips the whole check.
- The keys and inline-shell forms are Claude Code's as read on 2026-12-06; one it adds later
  passes. WORD JOINER (U+2060) and the variation selectors are not matched.
- Skills in a real `.claude/skills` directory are not seen while `.agents/skills/` holds none.
