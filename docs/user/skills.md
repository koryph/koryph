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

A plan whose `files:` could match `.agents/skills/`, `.agents/skills.lock` or `.claude/skills`
takes an approver's key at the approval and at the merge, in every autonomy mode, as a plan that
changes `koryph.toml` or `trust/` does ([autonomy](../../assets/docs/workflow.md#autonomy)). None
of these paths may change directly on the main branch, whatever `workflow.direct_on_main` lists:
the commit guard refuses such a commit there, and the push guard refuses one that reached the
main branch outside a merged plan.

## Exceptions and the shell waiver

A `[[skill.allow]]` entry in `koryph.toml` names a skill and what it may hold beyond
instructions and references ([configuration](config.md#koryphtoml)). Checking what a skill holds:
**Status:** planned.

The `claude` baseline sets `disableSkillShellExecution` to `true`, so Claude Code runs no skill's
inline shell, and `koryph doctor`'s `harness:claude` check fails without it. A project that allows
a skill `shell` also turns the setting off in `.claude/settings.json` and records a
`[[harness.waive]]` entry whose `rule` is `disableSkillShellExecution` and which gives a reason.
While the setting is on, Claude Code runs no skill's inline shell, the exception's included.
