---
issue: none
spec: specs/engine.md
status: done
size: 25
files:
  - internal/engine/*
  - flake.nix
  - assets/docs/workflow.md
  - assets/docs/compute.md
  - assets/roles/reviewer.md
  - docs/decisions/0001-reboot.md
  - docs/user/config.md
  - docs/user/troubleshooting.md
  - docs/dev/security.md
  - docs/dev/testing.md
  - README.md
verify:
  - make lint
  - make test
  - env GOMODCACHE="$(mktemp -d)" GOCACHE="$(mktemp -d)" GOFLAGS=-modcacherw go build -o /dev/null ./cmd/koryph
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0076: the first release audit's fixes

The independent audit of the first release candidate left gating findings that are the
engine's to fix ([releases](../assets/docs/review.md#releases)). The owner took three others
as known limits: a first push to an empty remote, read-only roles in Grok, and the spellings
the harness rules do not match.

## Steps

```mermaid
flowchart LR
  A[audit of the release candidate] --> G[gating findings]
  G -->|the engine's| P[this plan]
  G -->|the owner accepted| K[known limits, stated in the security page]
  G -->|needs the release package| R[the release plan's verify]
  P --> N[next audit round: verification only]
```

1. **Trust changes need a plan** (UC11, F15). A path under `trust/` is never committed
   directly on the main branch, whatever `workflow.direct_on_main` says, at commit and at
   push, as `koryph.toml` already is.
2. **An unreachable host is a refusal** (UC13, 1a). When `ssh` itself fails (its exit status
   255), `koryph remote` refuses, naming the host, with the next step and who takes it. A
   job's own exit status is returned as before.
3. **Stamp drift names its file** (AC21). When `.koryph/VERSION` differs from this build's
   stamp, the doctor finding names `.koryph/VERSION` and keeps saying which build wrote it.
4. **Tests need no network on a cold module cache** (N2, AC8). `flake.nix`: the package is
   built with `proxyVendor`, and the dev shell points `GOPROXY` at the package's module
   copy, so `go` fetches nothing. The third `verify:` command builds with an empty module
   cache.
5. **Pages.**
   - `assets/docs/workflow.md` and `docs/decisions/0001-reboot.md`: the two-second budget
     for hooks, which the owner dropped, goes.
   - `assets/roles/reviewer.md`: the scope command names the project's main branch, not
     `main`.
   - `README.md`: what is built is the engine; the Orca layer is planned.
   - `assets/docs/compute.md`: an unreachable host is refused, and a job over `ssh` that itself
     exits 255 is refused the same way (Known limits). `docs/user/troubleshooting.md` links there
     for `koryph remote`'s exit status.
   - `docs/user/config.md`: the `workflow.direct_on_main` row names `trust/` with
     `koryph.toml`.
   - `docs/dev/security.md`, Known limits: in Grok a read-only role asks for the read-only
     sandbox, and Grok goes on with a warning when it cannot apply it.
   - `docs/dev/testing.md`: where the tests' modules come from.
6. **Tests**: a staged `trust/delegates` change on the main branch is refused with
   `direct_on_main = ["*"]`, and a pushed one is refused; a host whose `ssh` exits 255 is
   refused naming it, and a job that exits 7 still returns 7; the doctor finding for a
   changed `.koryph/VERSION` names the file.

## Expected size

About 25 lines of product code added. A scratch prototype of step 4 measured 4 lines in
`flake.nix`; steps 1 to 3 are about 8 lines by hand count, raised because the last estimates
of this kind ran low.

## Risks

- **`ssh` exit status 255 is also what a job could return.** A job over `ssh` that exits
  255 is refused as an `ssh` failure; no check koryph runs exits with it.
- **The merge runs `verify:` in the shell it was started from**, which is the main branch's
  until this merges, so there the third command still reaches the network; the
  implementer's run in the branch's shell is the proof.
- **The module copy is as large as the modules** (two today) and is rebuilt when `go.mod`
  changes, with a new `vendorHash`.
