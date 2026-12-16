<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Skills

A skill is a folder of instructions and references that a harness loads when the work calls for
it. A project keeps its skills in one committed directory, which Codex and Claude Code are observed
to read ([spec](../../specs/skills.md), [decision](../decisions/0005-skills.md)).

```mermaid
flowchart LR
  F[koryph skill fetch<br/>from a listed source] --> P[the pin in a plan,<br/>read and approved]
  P --> A[koryph skill apply<br/>on plan/slug] --> S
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

A change or a removal of a skill is a plan under the same rule.

## Fetching a skill

**A source.** `skill.sources` in `koryph.toml` on the main branch lists the git repositories
skills may come from ([configuration](config.md#koryphtoml)). It is empty by default and koryph
ships none; a plan adds one.

**The fetch.** `koryph skill fetch <source> <path> [<ref>]` fetches a new skill. `<path>` is the
skill's folder in the source, its last element the skill's name; `<ref>` is a branch, a tag or a
full commit id, and the source's default branch (`HEAD`) when none is given. git runs against the
source with only its own scheme allowed and no redirect followed, and fetches the commit into the
clone's object store alone: no working-tree file, branch, tag or setting is written, and the
clone is not made shallow.
koryph then runs doctor's checks of the contents, hidden content and format on the folder's tree,
with the main branch's attributes and exceptions; a finding names a file by its blob id, never by
its path, and refuses the fetch, as does a name already installed. HTML comments and remote links
are reported; a `SKILL.md` over 500 lines, and the descriptions of the installed skills and this
one over 8,000 characters together, are warnings. It prints the pin as a `pins:` block to copy
into the plan, then the two commands that read the tree, and no text of the content.

**Reading it.** The approver, and the reviewer that screens the plan before the approval
(`koryph role reviewer <plan>`), build the two commands from the pin's `name` and `tree` alone,
never copying one from the plan:

```sh
git ls-tree -r -l --full-tree <tree>
git --attr-source=refs/heads/<main> diff --no-ext-diff --no-textconv <base> <tree>
```

`<base>` is `refs/heads/<main>:.agents/skills/<name>` when the main branch holds that folder, and
otherwise the empty tree, whose id `git hash-object -t tree /dev/null` prints. The first lists
every file with its mode, id and size; the second shows every file added, removed or changed
against the installed copy. A file git shows as binary is read by its size and id alone.

**Placing it.** The plan lists `.agents/skills/<name>/*`, `.agents/skills.lock` and, while the
link is missing, `.claude/skills`; an approver's key approves it. On its branch
`koryph skill apply` places each pin's tree, writes its lock entry and makes the link when it is
missing, then commits those paths alone as `chore(skills): place fetched skills` through the
hooks and prints `placed: <name> at tree <tree>`. It fetches nothing. Placing nothing, it
refuses: off a plan's branch; a plan not approved or with no pin; `.claude/skills` as a real
directory; uncommitted changes in those paths; a malformed pin, or `files:` that miss a path it
would write; a tree the object store lacks, naming the `koryph skill fetch` by the pin's commit
that brings it back; a folder with no lock entry; and any finding of the checks. Whatever stops it
after it began puts the paths back as committed.

**The lock.** `.agents/skills.lock` holds one `[[skill]]` table per fetched skill, with exactly
`name`, `source`, `path`, `ref`, `commit` and `tree`. `koryph doctor` fails a lock that does not
read, an entry with no folder and a folder whose committed tree is not its entry's. A fetched
skill's files go to no formatter or `[[tool]]`, the width check skips them, and they count as no
product, test or doc lines.

**An update.** `koryph skill fetch <name>` takes the source, path and ref from the lock on the
main branch, so an entry of ref `HEAD` follows the source's default branch. It refuses a skill
with no lock entry, a source no longer listed and an installed tree that is not its entry's. A
folder whose tree is unchanged is reported so, whatever else changed in the source; otherwise the
checks run as for a new skill, and the diff command shows the change against the installed copy.

Known limits:

- A file is checked as text when its installed path or its path in the folder, which the diff
  shows, says text: a root `.gitattributes` pattern written for `.agents/skills/` does not reach
  the second.
- A user's git configuration can still rewrite an address within its scheme; the pin's commit and
  tree still bind what is placed.
- Fetched objects stay until git prunes them, and a fetch downloads every object of the ref's
  history the clone lacks.
- The ref is looked up and fetched in two calls: when the commit looked up is not in the store
  after the fetch, the fetch is refused, and fetching again takes the new one.
- Fetching by a commit id needs a source that serves it; one that does not is refused as no longer
  holding the commit.
- A refusal of an unreachable or redirecting source quotes git, which may not say which.
- A fetched skill changed by hand and not committed passes doctor, which compares the committed
  tree. The lock's own lines count as product code.
- In Codex's default sandbox, with no network and `.git` and `.agents` read-only, the fetch and
  `apply` fail.

## The approver's key

A plan whose `files:` could match a
[protected path](../../assets/docs/workflow.md#autonomy) takes an approver's key at the
approval and at the merge, in every autonomy mode: a plan that changes a skill, and one
that changes the lock or the link alone. Two of those paths are `.gitattributes` files,
which can change how git shows a skill's files. None of these paths may change directly on the main branch,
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
holds as `120000` included; its target is never read), a submodule entry at `.agents/skills` itself or anywhere under it, and a `.gitattributes`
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
