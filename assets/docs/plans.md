<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Plans

A plan says **how** a spec is implemented: exactly which files change, in what order, and which
commands prove the acceptance criteria it meets, and a non-functional requirement only as the
[verdict](review.md#verdict) says. It cites the spec's requirement and criterion ids and restates
none. A target not marked a gate is measured and reported; its miss fails no `verify:` command.
How a plan is approved and enforced: [workflow](workflow.md).

File: `plans/<slug>.md`, branch `plan/<slug>`.

```markdown
---
issue: none               # tracker id, used for coordination only
spec: specs/<slug>.md
status: draft             # draft -> approved (koryph approve, signed) -> done (koryph merge)
size: 300                 # required target in added lines of product code; see Refinement below
files:                    # globs; * matches across directories
  - plugin/src/*
  - docs/dev/session.md
skills: []                # at most three of the project's installed skills the work needs
verify:                   # run by the implementer, then by the supervisor
  - make test-unit
  - make test-integration
---

# <Feature name>: plan

## Steps
1. ...

## Why koryph, not Orca
What Orca, a harness or git lacks that this plan adds (a feature plan only).

## Expected size
Where the lines are added and removed.

## Risks
- ...
```

`koryph status` lists every plan on `main` and its status, and says why an approval does not count. To change scope, the owner edits
the plan on `main`, setting `status: draft` in the same edit, and approves it again with
`koryph approve`; the branch picks it up at its next commit. `size:` follows
[refinement](review.md#refinement). Each `verify:` entry is one string: quote one that holds `: `, which YAML reads as a mapping; `verify: []` lists none. `koryph approve` refuses any other shape. A plan that removes a test names it in a step, with the
reason. A plan's `files:` load its guides: each guide under `.koryph/docs/guides/` that `[guides] off` in `koryph.toml` does not name and one of whose `covers:` patterns matches an entry read as a path, such as `web/*.svelte` for `*.svelte`, or a file tracked on `main` that an entry matches; `koryph brief implementer <slug>` shows them. Each brings after it the version pages that apply to the majors declared nearest the plan's files: the nearest file up the tree, as `main` holds it, that holds a field the guide's `versions:` names. `skills:` names at most three skills of `.agents/skills/`; `koryph role` and `koryph brief` refuse to start the implementer or the reviewer of a plan that names more, or one not installed. A fetched skill's plan carries `pins:`, the block `koryph skill fetch` printed, copied unchanged: per skill its `name`, `source`, `path`, `ref`, `commit` and `tree`. It is valid only in a plan whose `files:` list the skill's folder, as `.agents/skills/<name>/*`, and `.agents/skills.lock`. `koryph approve` refuses a malformed pin, or `files:` that miss a skill's `SKILL.md` or the lock; `koryph skill apply` also refuses `files:` that miss any path it writes or removes.

## Sizing plans for parallel work

A plan should stay inside one component. Split a cross-component change into a contract plan
and one plan per component, ordered in the tracker; the component plans then run in parallel.
Plans whose `files:` overlap never run at the same time.

## The owner's answers

An answer only the owner may give counts in this form, written by the session it was typed into, which
is the steward's or the supervisor's:

`The owner typed in the <role>'s session at <time>: <their exact words>`

The time is what `date` printed as soon as the answer came. Ask for no other proof. When the user says,
then or later, that they are not the owner, the answer does not count. The form then begins
`A user who is not the owner typed`, and what they said about it follows.

When an answer does not count, or stops counting, its question is open and work that rests on it stops.
Once a valid answer has come, a review that rested on the old one is run again.

The supervisor gives the reviewer each such answer in this form: in a sub-agent's task, else on standard
input. A recorded job passes none on, so the redirection stands inside the job's own line:
`koryph job <name> 'koryph role reviewer <slug> < <file>'`.
