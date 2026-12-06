---
status: draft
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0096: Go code review spike

koryph's Go code is one package, `internal/engine` (19 files, about 3,600 product lines), and a
`cmd/koryph` that calls it. Commands are dispatched by a hand-written `switch` with one usage
line each and no per-command help. Tests repeat the same literal values across files. The tool
writes nothing about what it is doing while it runs: a long merge or remote job shows only its
children's output, and a failure shows one line.

The owner wants the code idiomatic and organised for a human or an agent reading it, built-in
help for every command, tables of test values in place of repeated literals, and enough
runtime diagnostics and progress to debug and follow the tool. The owner judges these worth
the added lines and binary size: quality, not bloat.

This spike changes no product code. It measures the code as it is, compares the options, and
ends with a spec for the owner to confirm and a build order of plans, each of which goes
through the usual loop.

```mermaid
flowchart LR
  M[measure the code] --> A[two independent analyses<br/>different harnesses]
  A --> S[one report:<br/>findings and options]
  S --> O{owner decides<br/>each option}
  O --> P[spec with the decisions<br/>and a build order]
  P --> B[build plans, one at a time]
```

## Owner's decisions

- The size increase is accepted: a move into packages, returned errors, built-in help and
  diagnostics are worth their lines and binary size.
- A plan's size estimate includes what idiomatic code costs: packages, returned errors, help,
  diagnostics. The planner's page and the review's refinement rules say so.
- The rules against functional and test bloat stand. Readability and ease of debugging are
  not traded for size.

## Questions

1. **Packages.** What packages does the code fall into by what it does (git, settings, plans,
   hooks and guards, review and merge, release, remote and jobs, roles, doctor, formatting) and
   by what depends on what? Which state is global today (the working directory `loadConfig`
   changes to, package variables) and must become a parameter? What is each package's
   exported surface, and does any proposal make an import cycle?

2. **Command line.** Compare urfave/cli v3, cobra, kong and the standard library's `flag` with
   per-command help, on: help and usage for every command and flag, shell completion, how
   `make` targets and the hooks call commands today, exit codes (refusal 3, failure 4),
   dependency tree and licence, binary size, reproducible builds (N7), no network client (N6),
   and lines added. Recommend one.

3. **Idiom.** Where does the code depart from common Go practice in a way that costs a reader:
   exits from deep inside helpers (`refuse`, `fail`, `must`) in place of returned errors,
   unnamed `any` maps, long functions, names, comments? For each, what the change buys and
   costs.

4. **Tests.** Which literal values (paths, plan text, settings, expected messages) repeat
   across tests, and how often? Which tests would read better as tables or with shared
   fixtures, and which shared fixtures would hide what a test checks?

5. **Diagnostics and progress.** What should a person or an agent see while a command runs?

   - A diagnostic channel: `log/slog` to standard error, off by default, turned on by a flag
     or an environment variable, naming each child command, its directory and how long it
     took; a machine-readable form for agents.
   - Progress for the long steps (merge's re-verify, `koryph remote`, release, `koryph job`),
     and how a child's own output and progress pass through unchanged.
   - How this squares with N8 ("no log is kept"): output while running, never a file.

6. **The rules this changes.** The shared rule against logging without a step asking for it,
   N8, decision 0003's dependency limit, decision 0004's size expectation, and the cost
   against the 10,000-line ceiling. How a plan's estimate accounts for idiomatic structure, and how the review
   tells that apart from bloat.

7. **Idiomatic code from every project's agents.** The lessons of questions 1 to 5 should
   reach the code koryph's agents write in any project, in any language, not only koryph's
   own. The general instruction is that an implementer writes the language's idiomatic code,
   so humans and agents both read it easily; reviewers and planners hold it to that.

   - What guidance is available and authoritative per language, starting with Go: the
     language's own guides (Effective Go, Go Code Review Comments, the Go style guides in
     use), linters that enforce them, and published agent skills for writing the language.
   - Where it belongs in koryph, which stays generic and ships no skill
     ([skills](../specs/skills.md)): a rule in the shared rules or the role pages, a page of
     koryph's shared docs per language, a project's own `[instructions]` pages, or a skill a
     project takes from an authorised source; what each costs a project and how each is
     kept current.
   - How a reviewer checks it: the review expectations, and the linters a project adds as
     `[[tool]]` entries.
   - **Language and SDK instructions by configuration.** How koryph includes a language's or
     an SDK's skills and agent instructions in a role's start when a project uses that
     language or SDK (Go, a cloud SDK, a framework): what the project's settings name (a
     language list, `[instructions]` pages, skills from authorised sources), whether koryph
     may detect a language from the tree (`go.mod`, `package.json`) or only from the
     settings, how a project turns one off or adds its own, and how it stays generic.
   - **What koryph ships.** koryph ships guidance for the languages and SDKs the owner uses
     most, to start: Bash, Go, Rust, Python, JavaScript, and Svelte with SvelteKit. A language
     is added by adding its own files, with no list every language must edit. For each
     language: the best published guidance and skills, read before they are chosen, their
     licence, and what koryph ships (a page of agent instructions, a skill, or both) and how it
     is kept current. The skills spec says koryph ships no skill (AC14); the report says
     whether this guidance ships as instruction pages, which leaves that rule standing, or
     changes it, for the owner to decide.

## Method

1. Measure: the call graph and file dependencies (`go list`, `go vet`, references between
   files), function lengths, repeated test literals counted by value, exits by kind, the
   binary's size, and each child command koryph runs.
2. Two analyses of questions 1 to 6, each blind to the other: one by an implementer-tier
   session in Claude Code, one in Codex. Neither changes a file outside the spike's notes.
3. A third, separate research of question 7 from published sources: the language guides, the
   linters, and the agent skills for Go that exist, each read before it is recommended.
4. One report that sets the two side by side, marks where they disagree, and gives each option
   with its cost in lines, dependencies and binary size.
5. Each decision goes to the owner as a question; nothing is decided for the owner.

## Results

- Notes: `../research_notes/Go code review spike/`, beside the repository (the measurements, both analyses, the report,
  the owner's decisions).
- A spec, `specs/go-structure.md`, holding only the confirmed decisions, with its use cases,
  requirements, acceptance criteria and a build order. The first plan moves code into
  packages with no change in behaviour and the tests unchanged except their imports.
- A decision record for the command-line library and the diagnostics, and the rule changes of
  question 6, each through the plan that needs it.
- For question 7, the change to koryph's shared rules, role pages or shared docs that makes
  idiomatic code every implementer's instruction and every reviewer's check, as a change to
  [engine](../specs/engine.md) or [project assets](../specs/project-assets.md) for the owner
  to confirm.

## Risks

- **A move plan touches every file**: it conflicts with any plan in flight. Build it when no
  other plan is open, and keep moves apart from changes.
- **Help text can drift from the docs**: the spec says which one owns each fact.
- **Diagnostics leak secrets**: a child command's arguments or environment may hold one; the
  spec says what is printed and what is masked.
