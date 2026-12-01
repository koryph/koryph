---
issue: none
spec: none
status: approved
files:
  - scripts/plan.sh
  - scripts/lib.sh
  - scripts/fmt.sh
  - scripts/docs-index.sh
  - .githooks/*
  - .claude/settings.json
  - Makefile
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/dev/security.md
  - docs/dev/testing.md
verify:
  - make lint
  - make test-workflow
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0003: Workflow hardening

An independent read-only review (Codex, 2026-12-01) found bugs in the shared workflow scripts,
which every project copies. Two were reproduced: a renamed file shows only its new path to the
scope guard, and a tag named `main` shadows the branch. This plan fixes koryph's reference copy;
projects adopt it through their own plans.

## Steps

1. Move the guard-rail verification script into the repository as `tests/workflow/guardrails.sh`
   with `make test-workflow` (throwaway clone, throwaway key, local fake origin). Every fix
   below first adds a case that fails, then makes it pass.
2. Fixes, by review finding:

| #   | Finding                                                                                            | Fix                                                                                                                                                                        |
| --- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | a rename hides the source path; the missing-signers fallback then skips checks                     | scope checks use `--no-renames` and check both paths; remove the bootstrap fallback: a missing trust file fails closed                                                     |
| 4   | `main` resolves to a same-named tag                                                                | policy reads use `refs/heads/main`; branches use `refs/heads/plan/<slug>`                                                                                                  |
| 5   | a trusted OpenPGP signature passes `%G? == G`                                                      | approvals must be SSH signatures whose key fingerprint (`%GK`) matches one computed from the signer list (`ssh-keygen -lf`)                                                |
| 6   | merge and push resolve refs again after confirmation                                               | resolve once to commit ids; check, list, confirm and act on those ids                                                                                                      |
| 7   | merge checks only the net diff; branch merge commits reach `main`                                  | check every commit in the range (files and merge commits) before fast-forwarding                                                                                           |
| 9   | `approve` filters paths by regex and signs the whole index                                         | compare paths literally; commit only the plan file                                                                                                                         |
| 10  | a failing `git rev-list` reads as "no merge commits" / "nothing to push"                           | check exit status before trusting empty output; check `main` before skipping deletions                                                                                     |
| 12  | a failed rebase aborts an unrelated rebase in progress; `done` commit failure leaves a dirty index | refuse when a rebase is already in progress; after the fast-forward, if marking `done` fails, restore the plan file and index and say how to finish (`main` stays correct) |
| 13  | format check reads the working tree, not the index; type changes and quoted names skipped          | check staged content (`git show :path` to a temp file); include type changes; `-z` path lists                                                                              |
| 14  | `commit-msg` can die on SIGPIPE; autosquash claim is false; old trailers win                       | read the subject without a pipe; drop the autosquash claim; branch-derived trailers replace existing ones                                                                  |
| 3   | `git commit -n` (short `--no-verify`) not denied                                                   | deny it in `.claude/settings.json`                                                                                                                                         |
| 21  | pre-push rescans history already on the remote                                                     | scan only commits new to the remote                                                                                                                                        |
| 22  | the docs-index check misses top-level and nested pages, and matches text in code blocks            | index every page under `docs/`; match links outside code blocks                                                                                                            |

3. Document the limits that remain (review findings 2 and 8): hooks run from the worktree they
   check, and gitleaks skips merge diffs. The owner's review of each merge and push is the
   backstop; `docs/dev/security.md` says so plainly.

## Expected size

About 300 lines changed in the scripts and 250 added in `tests/workflow/`.

## Risks

the first project keeps the unfixed copy until its adoption plan; the risk is low while only the owner
and the owner's agents commit there.
