---
issue: none
spec: specs/engine.md
status: approved
size: 280
files:
  - internal/engine/*
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0045: Doctor in Go

Follows [0044](0044-engine-setup.md): `koryph doctor` says whether this clone can run the
workflow ([spec](../specs/engine.md), Doctor). Nothing is wired in until the cutover. AC5, AC6.

## Steps

```mermaid
flowchart TD
  D[koryph doctor] --> C[each check, in order,<br/>on its own]
  C --> S{doctor.skip names it<br/>with a reason?}
  S -- yes --> K[skip  name: reason]
  S -- no --> R{the check}
  R -- passes --> O[ok    name: detail]
  R -- refuses, fails or crashes --> F[FAIL  name: why. Next: step who]
  R -- only the owner needs it --> W[owner name: why]
  K & O & F & W --> N{any FAIL?}
  N -- no --> V[installation OK, exit 0]
  N -- yes --> B[installation BROKEN: n findings, exit 1]
```

1. **One line per check, then the verdict.** A check that refuses, fails or panics is a `FAIL`
   carrying the reason and next step; the checks after it still run. `koryph doctor` writes
   nothing to the working tree, the index, a ref or git configuration.
2. **The checks**, in this order:
   - `version`: the version and commit of the binary; fails when `.koryph/VERSION` is missing
     or names another (next step: enter the dev shell).
   - `hooks`: the hooks are installed, by the test 0044's notice uses (next step:
     `koryph setup`, owner).
   - `tool:git`, `tool:gitleaks`, `tool:ssh-keygen`: the programs the engine runs are on `PATH`.
   - `config`: `koryph.toml` on `main` loads, and holds no key koryph does not read (an
     unknown key under `[autonomy]` included); the line gives the three autonomy settings.
   - `trust`: `trust/approvers` and `trust/authors` are on `main`, every entry of them and of
     `trust/delegates` is a line `ssh-keygen` reads, and this checkout's author is in a list.
   - `plan`: on a `plan/<slug>` branch, the plan is approved on `main`; elsewhere it says so.
   - `primary`: the primary checkout is on `main` with no uncommitted change.
   - `pointer`: the project's `AGENTS.md` names `.koryph/AGENTS.md`.
   - `signing-key`: the key an approval or merge would sign with is readable; when it is not,
     the line is `owner`, not a failure.
3. **`[[doctor.skip]]`** in `koryph.toml` on `main` (`check`, `reason`) turns the named check
   into a `skip` line giving the reason; an entry without a reason skips nothing.
4. **Later plans add their own**: the harness baseline and role definitions, and the keys
   `koryph.toml` gains with them, arrive with the plans that build them.
5. **Tests**, the suite's descriptions where one exists: a healthy clone gives the OK verdict
   and exit 0, reporting the version; a missing signing key is the owner's line; doctor
   changed no file, index, ref or git config; a hook with other content; a tool missing from
   `PATH`; uncommitted changes in the primary checkout; an author in neither trust list; a
   check that crashes is a `FAIL` and the checks after it still run; an unknown key; a skip
   with a reason; an `AGENTS.md` that no longer points at the shared rules; an unreadable
   trust entry, naming its line; a plan that is not approved; a `.koryph/` another version
   wrote.
6. **Dropped, with the reason, for the cutover's list**: the `Makefile` and `flake.nix` seed
   checks (nothing is included from `.koryph/`; the running binary is the flake input), the
   tool checks for programs only the shell needed, and the release notice (the binary holds no
   network client; a new release is a new flake input).
7. **Measurement.** The record gives the product lines added beside the shell they replace
   (`doctor.sh` without its harness check, `config-check.sh`), and the running total.

## Expected size

About 280 lines added: product code about 130, tests about 150.

## Risks

- **A check reuses a guard's refusal**, so its line reads as that guard wrote it. The check's
  name says which part of the installation it is about.
