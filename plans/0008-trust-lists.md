---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - assets/scripts/plan.sh
  - assets/scripts/lib.sh
  - assets/hooks/*
  - assets/workflow.mk
  - trust/*
  - allowed_signers
  - tests/workflow/*
  - docs/dev/security.md
  - docs/dev/workflow.md
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0008: Separate approvers from authors

A few contributors will join. Committing and approving are different rights, so the single
`allowed_signers` becomes `trust/approvers` and `trust/authors`. Covers AC13 of the
[spec](../specs/project-assets.md). Follows [0007](0007-project-config.md).

## Why koryph, not Orca

Orca has accounts, not a repository's list of who may approve or commit.

## Per project

Each project has its own two lists, committed in its own repository and read from its own
`main`. They are project configuration:

- koryph ships no list and shares none between projects. Being trusted in one project grants
  nothing in another.
- `koryph init` creates the two files empty when they are absent. `koryph update` never reads,
  writes or replaces them.
- A project changes its lists only through its own approved plan.

## Steps

1. **Two lists**, both in git's allowed-signers format, both read from `refs/heads/main`.
   - `trust/approvers`: keys whose signature approves a plan.
   - `trust/authors`: identities that may author commits. An approver is also an author.
2. **Scripts.**
   - Signature checks (`require_signed_approval`, the push listing) use `trust/approvers`.
   - `check-author` accepts a principal from either list.
   - `make setup` points `gpg.ssh.allowedSignersFile` at `trust/approvers`.
3. **One-release fallback.** While `trust/` is absent on `main`, the scripts read
   `allowed_signers` for both roles. A plan branch that performs the split is checked against
   `main`, which still has the old file, so without the fallback every commit on that branch
   would be refused. [0016](0016-ci-recheck.md) removes the fallback.
4. **koryph's own lists.** Add `trust/approvers` and `trust/authors` from `allowed_signers`,
   then delete it.
5. **Tests.**
   - An approval signed by a key that is only in `trust/authors` is refused.
   - An author in neither list cannot commit; an author only in `trust/authors` can.
   - A plan that adds a contributor to `trust/authors` lets that contributor commit after it
     merges, not before.
   - With no `trust/` on `main`, `allowed_signers` still works.
   - Two throwaway projects with different lists: a key that approves in the first is refused
     in the second.
6. **Docs.** `docs/dev/security.md`: the two lists, how a contributor is added (a plan the
   owner approves), and how one is removed (a `valid-before` date, so older signatures still
   verify).

## Expected size

About 120 lines added and 40 removed.

## Risks

- The fallback is a compatibility path. It exists for one release and has a named removal.
- Agent commits stay unsigned; only approvals are signed. Author identity is an email check,
  as today.
