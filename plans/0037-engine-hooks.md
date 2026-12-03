---
issue: none
spec: specs/engine.md
status: approved
size: 400
files:
  - internal/engine/*
  - cmd/koryph/main.go
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0037: The remaining git hooks in Go

Follows [0036](0036-engine-foundation.md): the commit message rules, the trailers, the push
checks, the secret scan and the `git am` hooks become `koryph hook <name>`
([spec](../specs/engine.md)). Nothing is wired in until the cutover. Part of AC3.

## Steps

```mermaid
flowchart LR
  G[git] -->|pre-commit| PC[scope, author,<br/>secret scan of the index]
  G -->|commit-msg FILE| CM[subject rules,<br/>Plan and Issue trailers]
  G -->|pre-push, refs on stdin| PP[main: fast-forward, no merge commits,<br/>never deleted; every range scanned]
  G -->|pre-applypatch| PA[pre-commit with the<br/>patch's author]
  G -->|applypatch-msg FILE| CM
```

1. **Dispatch.** `koryph hook <name> [args]` calls the engine for `pre-commit`, `commit-msg`,
   `pre-push`, `pre-applypatch` and `applypatch-msg`; an unknown name is a failure.
2. **Secret scan.** `pre-commit` scans the index and `pre-push` each pushed range with
   `gitleaks git --no-banner --redact --log-level warn --exit-code 99`. Status 99 is a refusal;
   any other non-zero status is a failure.
3. **`commit-msg`.** The subject is the first non-comment line above the `git commit -v` cut
   line. It must be Conventional Commits with a type from `commit.types`, a scope from
   `commit.scopes` when that list is set, and at most `commit.subject_max` characters. The
   three keys join the configuration struct with v0.3.0's defaults and value checks.
4. **Trailers.** On `plan/<slug>` the message gets `Plan: plans/<slug>.md`, and
   `Issue: <issue>` when the plan names one, through `git interpret-trailers`. A trailer already
   present, in any spelling, must agree.
5. **`pre-push`.** For each ref on standard input: deleting `main` on the remote is refused; a
   push to `main` must be a fast-forward of the remote tip with no merge commits; the range the
   remote lacks is scanned, the whole history for a new ref or an old tip this clone lacks. A
   range git cannot walk is a failure.
6. **`git am`.** `pre-applypatch` runs the `pre-commit` checks with the author address from
   git's `rebase-apply/author-script`; `applypatch-msg` is `commit-msg`.
7. **Tests.** As in 0036, each a subtest named with the suite assertion it ports:
   - the three Conventional Commits assertions and the four trailer assertions;
   - the staged secret;
   - `pre-push`: a new ref's whole history, merge commits, a non-fast-forward, deleting `main`;
   - `koryph.toml`: the subject limit with and without the file, `commit.types`,
     `commit.scopes`, a type that is not one word;
   - `git am` refuses a patch by an author in neither list.
8. **Measurement.** The record gives the product lines added beside the roughly 140 shell lines
   they replace (the four hooks, `cmd_trailers`, the range checks and the secret scan), and the
   running total against 0036's.

## Expected size

About 400 lines added: product code about 170, tests about 230.

## Risks

- **The author script is shell.** git writes `GIT_AUTHOR_EMAIL='...'` with its own quoting; the
  hook reads that one line and refuses a form it does not recognise.
