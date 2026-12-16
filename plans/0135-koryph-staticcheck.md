---
issue: none
spec: specs/language-guides.md
status: approved
size: 5
files:
  - flake.nix
  - koryph.toml
verify:
  - d=$(mktemp -d) && git clone -q . "$d" && cd "$d" && git checkout -q -B main && git remote set-head origin -d && p=$(nix build --no-link --print-out-paths --inputs-from . nixpkgs#go-tools) && env PATH=/usr/bin:/bin "$(command -v nix)" develop --command bash -c 'test "$(command -v staticcheck)" = "$1/bin/staticcheck" && printf "package main\n\nfunc probe() {}\n" >cmd/koryph/probe.go && { o=$(koryph lint 2>&1); s=$?; printf "%s\n" "$o"; test "$s" -ne 0; } && grep -qE "^cmd/koryph/probe\.go[:]3[:]6[:] func probe is unused \(U1000\)$" <<<"$o" && rm cmd/koryph/probe.go && koryph lint' _ "$p"
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0135: koryph's own checks: staticcheck in the dev shell and koryph.toml

Builds what [language guides](../specs/language-guides.md) AC30 checks (F22, row 5 of its
order): koryph's dev shell provides staticcheck and its `koryph.toml` holds a staticcheck entry
beside `golines` and `go vet`. This plan touches no spec; AC30 is ticked only with the evidence
of the `verify:` line recorded below, a failure on the base and a pass on the branch.

**Preconditions for approval**, from the spec's order: row 4 (loading, with the Go guide) is
done on main, and no move of [Go structure](../specs/go-structure.md) is open. At `2c74c66`
neither guide is on main, so this plan waits for row 4.

Measured on `2c74c66` (aarch64-darwin): nixpkgs at the pinned revision has `go-tools` 2026.2.2,
and `staticcheck ./...` from the dev shell reports nothing on main's code, so no Go file
changes. A staticcheck from outside the dev shell (`~/bin/staticcheck` on the owner's laptop)
is older and fails on every package.

`koryph lint` reads `koryph.toml` from main (`config.go:156`) and runs each `[[tool]]` check
from `PATH` (`format.go:112`), so `make lint` on the branch runs main's policy, not the new
entry. The `verify:` line proves AC30 instead, in a disposable clone of the branch whose local
`main` is the candidate, inside a dev shell entered with `PATH` cut to `/usr/bin:/bin` so no
tool comes from the caller's shell:

1. the dev shell's `staticcheck` is the pinned nixpkgs' `go-tools`;
2. with a planted unused function, `koryph lint` exits nonzero and its output holds the
   probe's own staticcheck finding, `cmd/koryph/probe.go:3:6: func probe is unused (U1000)`,
   so the failure is the new entry's and no other;
3. with the probe removed, `koryph lint` passes on koryph's own code.

Trial in a scratch clone: on `2c74c66` the line exits 1 at check 1 (the dev shell has no
`staticcheck`); with steps 1 and 2 below committed it exits 0, printing at check 2

```text
cmd/koryph/probe.go:3:6: func probe is unused (U1000)
koryph lint: refused the check: files fail staticcheck. Next: fix what staticcheck reports (you)
```

```mermaid
flowchart LR
  F["flake.nix: pkgs.go-tools"] --> S["dev shell: staticcheck on PATH"]
  T["koryph.toml on main: [[tool]] staticcheck"] --> L["koryph lint"]
  S --> L
  L --> R["staticcheck ./... at the top; a finding fails lint"]
```

## Steps

1. **The dev shell**, `flake.nix`: in `devShells`' `packages`, after `pkgs.golines`, add
   `pkgs.go-tools`. It joins the dev shell only, not `tools`: the dev shell supplies
   staticcheck, and the packaged `koryph lint` invokes it, like `go` and `golines`, through
   `PATH` (`format.go:117`).

2. **The entry**, `koryph.toml`: after the `go vet` entry, a blank line and

   ```toml
   [[tool]]
   name = "staticcheck"
   check = ["staticcheck", "./..."]
   ```

   No `glob`: like `go vet` it runs once at the top over every package. No `commit`, so the
   commit hook leaves it out (`precommit.go:61`); `config.go:210` would refuse `commit` without
   a `glob` anyway. No `write`: staticcheck fixes nothing. No staticcheck configuration file; its
   default checks apply.

3. **Findings**: none to fix at `2c74c66`. If main has moved by the implementation and the
   `verify:` line fails at check 3 on a file outside `files:`, the work stops; the owner
   revises the plan and approves it again before work resumes.

4. **Evidence**: run the `verify:` line on the implementation's actual base and on the
   candidate, and record each run's output and exit (nonzero on the base, 0 on the candidate)
   in the implementer's report, for AC30.

No test: the change is configuration, proven by the `verify:` line.

## Expected size

5 added product lines, measured with `git diff --numstat` in a scratch clone of `2c74c66`:
`flake.nix` +1, `koryph.toml` +4 (the blank line, the table header and two keys). Comparable:
[0073](0073-line-width.md) added `golines` to the same two files. No tests or docs.

## Risks

- **A dev shell entered before the merge** has no staticcheck of its own; once main holds the
  entry, `make lint` there runs whatever staticcheck `PATH` has, and an older one fails on every
  package. Re-entering the dev shell (`nix develop`, or direnv's reload) fixes it.
- **A later nixpkgs bump** may bring a staticcheck with new default checks; their findings then
  fail `make lint` in the plan that bumps it, which fixes them or says so.
- **Plans whose `verify:` runs `make lint`** run staticcheck once this merges; one drafted
  before and whose code staticcheck flags finds out there.
- Known limit: the `verify:` line leaves its clone in the temporary directory.
