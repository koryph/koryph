---
issue: none
spec: specs/skills.md
status: draft
size: 240
files:
  - internal/engine/*
  - assets/AGENTS.md
  - assets/roles/planner.md
  - assets/roles/implementer.md
  - assets/harness/claude/settings.json
  - docs/user/config.md
  - docs/user/skills.md
  - docs/user/README.md
  - specs/skills.md
  - specs/engine.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0091: a project's own skills, loaded by every harness, checked and behind the owner's key

A project has no place for skills that every harness reads, and nothing checks what a skill
holds or who let it in. This plan gives a project one committed directory, checks every skill
in it and puts every change to it behind an approver's key. Fetching from a source is the next
plan ([spec](../specs/skills.md), UC3, UC6, F1 to F3, F5, F10 to F13, F15, F20, F21).

```mermaid
flowchart TD
  W[a plan lists .agents/skills/name/] --> A{approved and merged<br/>with an approver's key?}
  A -- a delegate's key --> X[refused, in every autonomy mode]
  A -- yes --> S[.agents/skills/name/ on the main branch]
  S --> C[Codex reads .agents/skills/]
  S --> L[.claude/skills, a tracked link] --> H[Claude Code and Grok read it]
  S --> D{koryph doctor:<br/>contents, hidden content,<br/>format, the link}
  D -- a finding --> F[FAIL, naming the skill]
  D -- none --> O[ok, with the count of skills]
```

## Steps

1. **The approver's key** (F5). A delegate's key does not count for a plan whose `files:`
   could match `.agents/skills/`, `.agents/skills.lock` or `.claude/skills`, at the approval
   and at the merge, as for `koryph.toml` and `trust/` today. A commit on the main branch
   that touches one of them is refused whatever `workflow.direct_on_main` lists.
2. **The exceptions** (F11): `[[skill.allow]]` in `koryph.toml` on the main branch: `name`,
   `may` (any of `scripts`, `allowed-tools`, `hooks`, `shell`) and `reason`. Another value of
   `may` is refused as a malformed `[[tool]]` entry is.
3. **`koryph doctor` checks every folder of `.agents/skills/`** in one check, `skills`, with
   no network call. `FAIL`, naming the skill and the finding, for:
   - the contents rule (F10): `allowed-tools` or hooks in the front matter, the keys `shell`,
     `context`, `agent` or `model`, inline shell in `SKILL.md`, a file under `scripts/`, an
     executable file, a file whose first line starts `#!`, each unless an exception allows
     that kind for that skill;
   - hidden content (F12): a symbolic link or a submodule inside the folder, a tag,
     zero-width or bidirectional-control character in any file, a control character other
     than tab and line ends in a file git treats as text;
   - the format (F13): a `name` that is not its folder's name or not 1 to 64 characters of
     `a-z`, `0-9` and `-`; a `description` that is empty or over 1,024 characters;
   - the link (F2): while a skill exists, `.claude/skills` missing, a real directory or a
     link elsewhere, with the command that makes it; a checkout without symbolic links.
     A warning, failing nothing: a `SKILL.md` over 500 lines; descriptions over 8,000
     characters together; an exception without a reason, or naming a skill that is not there.
     With no skill the check prints one line and nothing else.
4. **The Claude Code baseline** gains the setting that turns off a skill's inline shell, and
   doctor's `harness:claude` check asks for it as it asks for a rule, waived the same way.
5. **The agents' rule** (F20, F21), once in the shared rules: the project's skills are in
   `.agents/skills/`; use one that fits the work; without one, go on and report the gap;
   never fetch, copy or write a skill from outside the project except through a plan. The
   implementer's page reports the gap under `Proposed, not built`; the planner's page gains
   the step that a skill change is its own plan, which lists the skill's folder.
6. **The pages**: `docs/user/skills.md` (where skills live, the link and how to make it,
   writing one by hand, what doctor checks, exceptions, the key rule) with its line in the
   index; `docs/user/config.md` gains `[[skill.allow]]`.
7. **The specs**: [engine](../specs/engine.md) F3 (a project also tracks its skills and the
   link), F15 and AC14 (the key rule's paths) and UC9 (the doctor check); tick
   [skills](../specs/skills.md) AC8 and AC13.
8. **Tests**:
   - with `approve` and `merge` delegated, a plan that lists a skill's folder, the lock or
     the link is refused a delegate's key at both steps and completed by an approver's; a
     commit on the main branch touching each is refused with it listed in
     `workflow.direct_on_main`;
   - a hand-written skill with no command run passes doctor; one fixture for each finding of
     step 3 fails it, named, and each contents finding passes with its exception and still
     fails with an exception of another kind; a skill with an image passes;
   - each warning is printed and fails nothing; a project with no skill prints one line;
   - in a clone and in a new worktree of a project with one skill, `.claude/skills` is a
     tracked link that resolves to `.agents/skills` and each file is tracked once; with the
     link missing, a real directory or pointing elsewhere doctor fails with the command; in
     a checkout made with symbolic links off it fails and says so;
   - the baseline setting missing fails `harness:claude`, and its waiver passes;
   - the shared rule and the two role steps are present, and every link they add resolves
     inside `.koryph/`.

## Why koryph, not Orca

Each harness reads skills from its own directory and none checks what a skill holds; Orca
installs its own skills for its own use. One committed place, a check of the contents and the
owner's key on every change are the project's rules, which koryph already holds.

## Expected size

About 240 added lines of product code: the key rule and the main-branch refusal (20), the
exceptions (15), the doctor check: contents (60), hidden content (40), format and warnings
(50), the link (30); the baseline setting and its check (15). The rule text in the pages is
not counted. Nothing is removed.

## Risks

- **A folder dropped into `.agents/skills/` is loaded at once** by a harness started in that
  checkout, before any commit: koryph guards the commit, not the working tree.
- **Grok**: whether it reads the project's skills through the link is not measured; the
  owner's one run of `grok inspect` settles it, and a second link is a later plan if it does
  not.
- **Inline shell is recognised by its documented forms** in `SKILL.md`; a form a harness adds
  later is not caught until this check learns it.
- **This repository runs the pinned release**, so the key rule and the check guard it only
  after the next release.
