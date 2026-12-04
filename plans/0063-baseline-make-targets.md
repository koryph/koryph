---
issue: none
spec: specs/engine.md
status: approved
size: 40
files:
  - assets/harness/*
  - internal/engine/*
  - docs/dev/security.md
  - assets/docs/workflow.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0063: The baseline denies the include's owner steps

Follows the [docs](0053-engine-docs.md) and precedes
[self-hosting](0054-engine-self-hosting.md): the harness baseline denies an agent
`koryph approve`, `merge`, `push`, `release` and `setup`, and the
[make include](0062-make-include.md) gave each a make target the baseline does not name, so
an agent in a project that includes it runs `make approve` past the rule
([spec](../specs/engine.md), Autonomy, AC20).

## Steps

```mermaid
flowchart LR
  A[agent runs<br/>make approve P=slug] --> R{baseline rule<br/>Bash make approve ...}
  R -- step is owner --> D[denied by the harness]
  R -- step is delegate --> K[koryph approve slug]
  O[koryph doctor] -->|requires the rule<br/>while the step is owner| R
```

1. **The Claude baseline** denies `make approve`, `make merge`, `make push`, `make release`
   and `make setup`, each alone and with arguments, beside the `koryph` rules for the same
   steps.
2. **`koryph doctor`** requires a `make` rule exactly as it requires the `koryph` rule of the
   same step: not while `[autonomy]` delegates `approve`, `merge` or `push`, always for
   `release` and `setup`, and a `[[harness.waive]]` entry with a reason waives one.
3. **Two messages name what exists**: the pre-push refusal of a merge commit says
   `koryph merge` rebases, not `make merge`; the card's `approve` row prints the merge
   command with the note argument it requires.
4. **The pages** that list the denied commands list the make targets with them.
5. **Tests**: with a step set to `owner`, doctor fails a settings file that lacks the
   step's `make` rule and names it; with the step delegated it does not; `release` and
   `setup` rules are required in either mode; the two messages read as above.
6. **Measurement.** The record gives the product lines added and the running total.

## Expected size

About 40 lines added: the baseline 10, product code about 5, tests about 20, pages about 5.

## Risks

- **A rule matches the command's text.** `make -s approve` or a variable before the target
  is not matched; the signature and the confirmation still guard the step. One line under
  the security page's known limits.
