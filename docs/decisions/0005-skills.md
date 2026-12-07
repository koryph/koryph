<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0005: A project's skills: one committed place, authorised sources, a person reads each

**Date:** 2026-12-05 · **Status:** accepted (owner, 2026-12-05). Behaviour is in the
[skills spec](../../specs/skills.md).

## Context

A harness writes a language, an SDK or a platform better with a skill for it, and koryph ships
none. Each harness reads its own directory, so a skill committed for one is invisible to another.
A skill is instructions a model follows with the user's authority: one from an unknown publisher,
or one that changed after it was read, is a prompt injection, and no harness scans a skill's
content when it is installed or loaded.

## Decided by the owner

| Choice                                                                                                                                                                                                | Instead of                                          | Why                                                                                                                                                       |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| One committed directory, `.agents/skills/`, with `.claude/skills` a tracked relative link to it                                                                                                       | a copy of each skill for each harness               | Codex reads `.agents/skills/` and Claude Code follows a link in place of `.claude/skills`, so one copy serves both.                                       |
| Skills come only from sources the project's settings list, fetched by koryph, or are written by hand                                                                                                  | any publisher; other tools' installers              | A source the owner chose is the first control; koryph ships no source, so there is no list to switch off.                                                 |
| A person reads every fetched skill before any harness can load it and every hand-written one before its merge, and every change under the skills paths takes an approver's key in every autonomy mode | a model, a scanner or a grade as the trust decision | A model that screens skills misses the ones written to pass it and can be steered by what it reads; no mechanical check sees an attack written as prose.  |
| git holds fetched content: it waits as objects in the clone's store until its plan is approved, and the pin is git's tree id                                                                          | a waiting directory; a hash of koryph's own         | Nothing waits where a harness scans, and git already names exact bytes.                                                                                   |
| `koryph doctor` gains one check, `skills`, of what a skill holds, hidden content, the format and the link; git supplies the index modes and which files it shows as text                              | no check; a harness's own validation                | No harness scans a skill's content, and Claude Code's validation reports only front matter that does not parse. The check assists the approver's reading. |

## Consequences

- A skill is a plan's change like any other, read in the merge's diff; the approver's reading is
  the control, and the checks and a screen only assist. A hand-written skill is read before its
  merge, not before every load: a harness started in the worktree where it is written can load it
  first.
- Claude Code's `disableSkillShellExecution` is part of the `claude` baseline; a skill allowed
  inline shell needs a reasoned waiver as well as its exception.
- A checkout without symbolic links is not served.

## Revisit when

A harness scans skills itself, publishers sign skills, or the measurement of Grok shows that it
does not read the project's skills through the link.
