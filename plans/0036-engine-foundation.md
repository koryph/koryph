---
issue: none
spec: specs/engine.md
status: approved
size: 650
files:
  - internal/engine/*
  - cmd/koryph/main.go
  - go.mod
  - go.sum
  - flake.nix
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0036: Engine foundation and the scope guard in Go

The first piece of the engine ([spec](../specs/engine.md),
[decision 0004](../docs/decisions/0004-engine.md)): reading policy from `main` and the commit
scope guard, as `koryph hook pre-commit`. It also gives the first measurement of the size
target. The installed v0.3.0 hooks keep guarding this repository; nothing here is wired in
until the cutover. Part of AC3.

## Steps

```mermaid
flowchart LR
  H[koryph hook pre-commit] --> B{branch}
  B -->|main| D[staged paths match<br/>workflow.direct_on_main,<br/>never koryph.toml]
  B -->|plan/slug| P[plan on main is approved,<br/>approval signed by an approver,<br/>staged paths match files:]
  B -->|other| X[refused]
  D & P --> A[author is in main's<br/>trust lists]
  M[(main: koryph.toml,<br/>plans/, trust/)] --> D & P & A
```

1. **Package.** One package, `internal/engine`, holds the engine. `cmd/koryph` gains
   `hook pre-commit`, which calls it and exits with its status; the v0.3.0 commands stay as
   they are.
2. **Refusals and failures.** The messages keep v0.3.0's form:
   `koryph <command>: refused <what>: <why>. Next: <step> (owner|you)` with exit status 3, and
   `koryph <command>: <what failed>. Next: koryph doctor` with status 4. Either ends the
   command where it is found, as a typed panic recovered in the one entry function, so no
   check passes on an error it cannot handle. Any other panic is a failure too.
3. **Git.** Every read of the repository is a `git` command run in the working directory.
   Policy is read from `refs/heads/main` by its full name; a detached `HEAD` is a branch named
   `(detached)`.
4. **Configuration.** `koryph.toml` is read from `main` once per run into a typed struct that
   holds only `workflow.direct_on_main` for now (default `specs/*`, `plans/*`, `docs/*`; an
   empty list is a value).
   - No file is the defaults. No `main` in a repository that has commits is a refusal.
   - A file that does not parse is a failure. A key of the wrong type, or a list item that is
     not a non-empty one-line string, is a refusal that names the key.
5. **Plans.** A plan's front matter (`status`, `size`, `issue`, `files`) is read from `main`
   with a maintained YAML library. A slug is lowercase letters, digits, dots, dashes and
   underscores, starts with a letter or digit and holds no `..`.
6. **Trust.** Approvers are `trust/approvers` on `main`; authors are that file and
   `trust/authors`. A plan is approved when its status is `approved` and the last commit on
   `main` that changed it carries an SSH signature git verifies against main's approvers
   (`%G?` is `G` and `%GK` starts with `SHA256:`). No approvers file on `main` approves
   nothing.
7. **The guard.** `hook pre-commit` reads the staged paths with `--no-renames` and checks them
   as the diagram shows. A glob's `*` matches across directories. Every path outside is
   listed before the refusal. The author is the address in `git var GIT_AUTHOR_IDENT`.
8. **Tests.** Go tests build the binary once and run `git commit` in temporary repositories
   whose `pre-commit` hook is the one line `exec koryph hook pre-commit`, with throwaway SSH
   keys and an empty global git configuration. Each is a subtest named with the description of
   the v0.3.0 suite assertion it ports, checks the suite's reason pattern and the refusal form,
   and the suite keeps its own copy until the cutover:
   - scope guard: unsigned approval, no plan on main, signed approval accepted, file outside
     the plan, rename source, no `trust/approvers` on main, a branch that is neither `main` nor
     `plan/<slug>`;
   - `koryph.toml`: the Makefile on main without the file, a working-tree file changes nothing,
     `direct_on_main` on main is used, `koryph.toml` itself always takes a plan (edit and
     delete), no `main`, an unparseable file;
   - authors: in neither list, only in `trust/authors`, added on a plan branch but not merged.
9. **Measurement.** The review record gives the product lines added (Go outside `_test.go`)
   beside the roughly 300 shell lines they replace (`lib.sh` without the release notice and the
   secret scan; `plan.sh` up to and including `cmd_check`, without the diff, range and status
   helpers). Above 1.25 Go lines per shell line the size target of the spec cannot hold: the
   coordinator stops porting and brings the numbers to the owner.

## Expected size

About 650 lines added: product code about 375, tests about 270, `go.mod`, `go.sum` and
`flake.nix` about 5.

## Risks

- **The YAML library is a second dependency.** A hand-written front matter parser would be the
  larger risk. The implementer names the module chosen and why in the hand-back.
- **The tests go through `git commit`,** so they need `git` and `ssh-keygen` from the dev shell
  and about a second to build the binary.
