<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0008: Language guides: instruction pages a plan's files load, within a budget, and no skill

**Date:** 2026-12-15 · **Status:** accepted (owner, 2026-12-15). Behaviour is in the
[language guides spec](../../specs/language-guides.md).

## Context

An agent writes each language in the style of its training data, older than the toolchain the
project declares, and a general instruction to write modern code does not change that. More
instructions do not help either: what an agent follows is short, chosen for the task and few. koryph
named no language's idiom, and nothing loaded a language's guidance only for the plans that touch
that language.

## Decided by the owner

| Choice                                                                                                                                         | Instead of                                                                | Why                                                                                                                                                                                                                                               |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Guides are instruction pages koryph ships, one file a language, composed into a start as a role's page is                                      | guides shipped as skills                                                  | koryph ships no skill and no source ([skills](../../specs/skills.md) N2); a page is read whole by every harness koryph starts.                                                                                                                    |
| koryph composes the guides a plan's `files:` match into the implementer's and the reviewer's start with that plan                              | a skill the model chooses to load; a harness's own rules scoped to a path | A skill the model must choose fired in 15 to 55% of runs, and with an index of paths always loaded every run passed (length report); a harness loads what a session is given or what the model chooses, and none matches a plan's files to pages. |
| The planner's start holds a generated index of the guides, one line each, and no guide's page                                                  | the planner reading every guide                                           | A planner that read seven pages would spend an estimated 10,500 to 17,500 tokens on about seven lines of front matter (length report).                                                                                                            |
| A plan names at most three of the project's installed skills, each given one line in the start                                                 | no limit; skills left to the harness's listing                            | One to three skills chosen for the task gave the whole gain and a fourth lost most of it; an explicit instruction to use one raised the pass rate from 53% to 79% (length report).                                                                |
| Every guide is on; `[guides] off` in `koryph.toml` lists the ones a project does not use                                                       | guides a project turns on one by one                                      | Whether a project uses a guide is its choice, and a guide for a language it uses loads until it says otherwise.                                                                                                                                   |
| Each start stays within a budget the test measures: 200 lines every role gets, 500 lines and 32 KiB a start without a plan; guides come on top | no bound                                                                  | An instruction file's length up to 500 lines showed no effect on adherence, and each rule of code style added lowers the chance that all hold (length report).                                                                                    |

## Consequences

- A language is added by adding its file; no code or list names a guide.
- A role started without a plan, as an Orca worker or a Claude Code supervisor's sub-agent, gets no
  guide a plan adds; its page tells it to read the plan's guides by path. A guide a project's role page
  lists under `Read first:` is composed for that role with a plan or without, where the list puts it.
- A project replaces a guide with its own page through `[instructions.replace]`, or adds a page for a
  language koryph has no guide for through `[instructions]`.

## Revisit when

A harness loads rules scoped to a path reliably, for every harness koryph starts.
