---
issue: none
spec: specs/project-assets.md
status: approved
files:
  - assets/scripts/*
  - assets/hooks/*
  - .githooks/*
  - assets/workflow.mk
  - assets/nix/*
  - flake.nix
  - tests/workflow/*
  - docs/dev/workflow.md
  - docs/user/*
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0009: Doctor and one form for refusals

A blocked agent must be able to tell policy from breakage. This plan adds `make doctor` and
makes every refusal say what to do next. Covers AC9 and AC10 of the
[spec](../specs/project-assets.md). Follows [0008](0008-trust-lists.md).

## Why koryph, not Orca

`orca status` reports Orca's health. Nothing in Orca knows a repository's hooks, plans or
trust lists.

## Steps

1. **Refusal form.** `lib.sh` gains `refuse WHAT WHY NEXT WHO`, which prints
   `koryph <where>: refused <what>: <why>. Next: <one action> (owner|you)` and exits.
   - Every `die` that is a policy refusal in `plan.sh`, `remote.sh` and the hooks becomes a
     `refuse`.
   - `die` remains for unexpected failures and ends with `Next: make doctor`, as does an `ERR`
     trap in each hook.
2. **Messages fixed along the way.**
   - An unlisted author is told to ask the owner, not to run `git config`.
   - A wrong branch name is told to use `plan/<slug>`.
   - A dirty tree names the files.
   - A plan that is not approved names `make approve P=<slug>` (owner).
   - A secret finding says what was found and that the owner decides.
   - The commit-message hook reads the subject only above the `git commit -v` cut line, so a
     line below it can never stand in for a missing subject. A test covers a comment-only
     message with a subject-like line below the cut line.
3. **`assets/scripts/doctor.sh`** and a `doctor` target in `workflow.mk`.
   - It only reads: no fixes, fetches, git config changes, key contents, lint or tests.
   - It reuses the guards' own functions (`require`, `config-check`, the signature and author
     checks), so it cannot disagree with them.
   - Each check runs in a subshell and prints one line: `ok`, `FAIL`, `owner` or `skip`. A
     check that crashes is a `FAIL`.
   - Checks in this plan:
     - hooks present and executable;
     - `core.hooksPath`;
     - tools on `PATH`;
     - `koryph.toml` on `main` parses, with no unknown keys;
     - `refs/heads/main` exists;
     - trust lists parse and the author is listed;
     - on `plan/<slug>`: the plan exists, is approved and is signed;
     - the primary checkout is on `main`, clean, with no rebase in progress;
     - a signing key is configured (`owner`, never a failure).
   - `[[doctor.skip]]` entries with a reason turn a check into `skip`.
   - The last line is the verdict, and the exit status agrees with it.
4. **koryph's own forwarders.** `.githooks/` gains `pre-applypatch` and `applypatch-msg`
   forwarders, like its other three, so `git am` in koryph itself runs the guards and doctor
   reports koryph's own checkout as healthy. Plan 0014 removes `.githooks/` altogether.
5. **Hooks-off notice.** `assets/nix/shell-hook.sh` prints one line when `core.hooksPath` is
   not the installed hooks directory. A project's `shellHook` sources it; koryph's does.
6. **Small cleanups in the same files.**
   - `read_paths` takes the name of the array to fill (a nameref) and reads with
     `mapfile -d ''`, instead of filling the global `PATHS`. Callers name their own array; the
     NUL-safe read and the fatal failure stay.
   - `make help` groups targets under the makefiles' existing `# --- <group> ---` markers,
     merging groups of the same name across the project's `Makefile`, `workflow.mk` and
     `compute.mk`. Targets before any marker are listed first, ungrouped.
7. **Tests.**
   - `read_paths` fills the named array, keeps a path with a tab intact, and stops on a failed
     command; no `PATHS` global remains.
   - `make help` shows each group once, with targets from every makefile under it.
   - The suite's `expect_fail` also requires the refusal form, so every refusal case checks it.
   - Doctor: a healthy clone gives the OK verdict and exit 0; each broken state above gives its
     `FAIL` line and a BROKEN verdict; a check made to crash is a `FAIL`; a skipped check with
     a reason is `skip`; the working tree and git config are unchanged afterwards.
8. **Docs.** `docs/user/troubleshooting.md` (indexed): the refusal form, what each doctor line
   means, and what doctor never does. `docs/dev/workflow.md` links to it.

## Expected size

About 350 lines added and 80 removed: doctor about 150, tests about 130, the two cleanups
about 30.

## Risks

- Checks that need installed files (`SHA256SUMS`, the lock, harness baselines) arrive with
  [0010](0010-cli-install.md) and [0012](0012-governance-assets.md), as does `make repair`.
  Doctor itself never writes.
- Doctor's check names become an interface, because `[[doctor.skip]]` refers to them.
