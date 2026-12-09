---
issue: none
spec: specs/engine.md
status: approved
size: 2
files:
  - internal/engine/remote.go
  - internal/engine/remote_test.go
  - internal/engine/format_test.go
  - specs/go-structure.md
  - docs/user/troubleshooting.md
  - docs/user/install.md
verify:
  - make lint
  - o=$(mktemp) && go test -count=1 -run '^TestRemote$' -v ./internal/engine >"$o"; s=$?; grep -q -- '--- PASS. TestRemote/koryph_host_with_an_empty_or_blank_name_is_refused' "$o" && test "$s" = 0
  - d="${TMPDIR:-/tmp}/koryph-$(printf '%0100d' 0)" && mkdir -p "$d" && TMPDIR="$d" go test -count=1 -run '^TestTools$' ./internal/engine
  - tr '\n' ' ' <docs/user/troubleshooting.md | grep -qF 'When koryph itself fails' && tr '\n' ' ' <docs/user/troubleshooting.md | grep -qF 'exit status ([recorded jobs](jobs.md#running-one))' && tr '\n' ' ' <docs/user/troubleshooting.md | grep -qF '`koryph stats` is the only command that reads flags' && ! tr '\n' ' ' <docs/user/troubleshooting.md | grep -qE "names the command's|koryph diff. with|koryph role. with"
  - grep -qxF '@AGENTS.md' docs/user/install.md && tr '\n' ' ' <docs/user/install.md | grep -qF 'By default, Claude Code 2.1.277' && tr '\n' ' ' <docs/user/install.md | grep -qF 'cannot load `AGENTS.md` directly' && tr '\n' ' ' <docs/user/install.md | grep -qF 'memory#agents-md' && ! tr '\n' ' ' <docs/user/install.md | grep -qF 'otherwise it reads only those files'
  - go test -count=1 -run '^(TestRemote|TestTools)$' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0119: four findings from the second readiness audit

The second readiness audit ([engine](../specs/engine.md) UC16) holds four gating findings. This
plan is their fix cycle (F18): each fix changes what its finding names and nothing else, and each
code fix starts from a test that fails without it. The audit's adoption run and signed release
are not part of it.

| Finding | What is wrong today                                                                                                                                      | What it breaks                                                   |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| 1       | `koryph host " " on` passes the empty-name check; the pool matcher reads the blank name as indentation and rewrites an indented entry's platform to `on` | [go-structure](../specs/go-structure.md) F16, the `host` row     |
| 2       | `TestTools` writes an absolute `t.TempDir()` log path into its fixture `koryph.toml`; with a long `TMPDIR` five lines pass `lint.width` 120 and it fails | `make test` on any host whose temporary directory is long        |
| 3       | Troubleshooting gives exit 4 to every failing command, the `-h` hint to every unknown flag, and the child's status to `koryph remote` alone              | [decision 0004](../docs/decisions/0004-engine.md): exit statuses |
| 4       | The install guide states Claude Code's `AGENTS.md` fallback as fixed and gives the `@AGENTS.md` import only to projects that already have a `CLAUDE.md`  | Engine UC1 for a Claude user: the shared rules may not load      |

Checked on `9acda3e`: finding 1, `koryph host " " on` exits 0 and the pool reads `  box-i on on 1`;
finding 2, `TestTools` fails whenever `TMPDIR` is long enough, with
`koryph.toml:4 is wider than lint.width 120` and four more lines; whether a host's own `TMPDIR` is
long enough varies, so the proof forces the path. For finding 3, `stats` alone reads
flags (`statsCommand`, exit 2 with `Next: koryph stats -h`); `status --x`, `lint --x` and
`hosts --x` exit 0, ignoring it; an unknown command prints the usage and exits 2; `job` and
`remote` return `cmp.Or(status, code)` with the child's code, while `lint` turns a tool's failed
check into a refusal, 3, so no general rule about child statuses holds.
For finding 4, Claude Code's memory page: by default (**Project instructions** setting,
`claude-md-or-agents-md`) it reads `AGENTS.md` only with no `CLAUDE.md`, `.claude/CLAUDE.md` or
`CLAUDE.local.md` in the working directory or above; reading it directly needs 2.1.277 or later and
some sessions cannot, where it says to import it from a `CLAUDE.md`.

```mermaid
flowchart LR
  N["koryph host NAME on"] -->|"blank after TrimSpace"| R["refused, 3; pool unchanged"]
  N -->|"a name"| M["pool matcher"]
  F["TestTools fixture"] -->|"log at .git/log, relative"| L["koryph.toml lines independent of TMPDIR"]
```

## Steps

Write each code finding's test first, run both before any fix and keep the failing output for the
report.

1. **The tests.**

   - **Finding 1** (`TestRemote` in `remote_test.go`). The subtest
     `koryph host with an empty name is refused, and the pool is unchanged` becomes
     `koryph host with an empty or blank name is refused, and the pool is unchanged` and runs its two
     checks for each name in `[]string{"", " "}`: `koryph host NAME on` (`r.try`) exits `refused`
     with `the host name is empty` in its output, and the pool's bytes are still `indented`. The
     messages name the name with `%q`. Before the fix, `" "` exits 0 (`remote:   is on`) and the pool
     ends `  box-i on on 1`.
   - **Finding 2** (`TestTools` in `format_test.go`). `say` appends to `.git/log`, a path relative
     to the checkout the tools run from (`runFormatter` runs them in `.`, `r.try` in `r.dir`), and
     the test reads `log := filepath.Join(r.dir, ".git", "log")`, set after `say`. `.git/` keeps the
     log out of `projectFiles` and so out of every tool's file list and the width check. The comment
     above `say` says it appends to `.git/log`, relative so the fixture's lines stay within
     `lint.width` wherever the temporary directory is. No other line changes. Before and after,
     run verify command 3 as it stands, the uncached `TestTools` run under a forced long `TMPDIR`:
     exit 1 on main with the five `wider than lint.width 120` lines, exit 0 with the change.

2. **Finding 1, the fix** (`setHost` in `remote.go`). The check becomes
   `if strings.TrimSpace(name) == ""`, its reason and next step unchanged; the comment reads
   `An empty or blank name matches any indented entry by its indent and would rewrite that entry's platform.`
   `strings` is already imported. In `specs/go-structure.md` F16 the `host` row's
   `An empty name,` becomes `An empty or blank name,`.

3. **Finding 3** (`docs/user/troubleshooting.md`, the paragraph under `## Refusals`). From
   `The command then exits with status 3.` to the end of the paragraph becomes:

   ```markdown
   The command then exits with status 3. When koryph itself fails, the command ends with
   `Next: koryph doctor` and exits with status 4. `koryph enter` prints either and exits 0
   ([entering the dev shell](install.md#entering-the-dev-shell)). An unknown command prints the
   usage and exits with status 2. `koryph stats` is the only command that reads flags: an unknown
   one exits with status 2 and names `koryph stats -h`; the others read none. `koryph doctor` exits
   1 when it finds a problem ([koryph doctor](#koryph-doctor)). `koryph job` exits with its line's
   exit status ([recorded jobs](jobs.md#running-one)). When `koryph remote` runs its job, it ends
   with the job's exit status, except as [compute hosts](../../assets/docs/compute.md#commands)
   states.
   ```

   The last sentence is today's, unchanged.

4. **Finding 4** (`docs/user/install.md`, from `Codex and Grok load` to `## Entering the dev shell`).
   The import becomes the instruction for every Claude user, and the fallback a default:

   ````markdown
   Codex and Grok load `AGENTS.md` themselves. For users with Claude the project also commits a
   `CLAUDE.md` that imports it:

   ```markdown
   @AGENTS.md
   ```

   By default, Claude Code 2.1.277 or later reads `AGENTS.md` by itself only when no `CLAUDE.md`,
   `.claude/CLAUDE.md` or `CLAUDE.local.md` exists in the working directory or above; its
   **Project instructions** setting changes that, and some sessions cannot load `AGENTS.md` directly
   ([Claude Code memory](https://code.claude.com/docs/en/memory#agents-md)). The import loads it in
   every setting that reads the project's `CLAUDE.md`.
   ````

5. **Format** every changed file with `koryph fmt`.

6. **Break each fix in turn** and report the failing assertion, then restore it: `name == ""` back in
   `setHost` (`TestRemote`, the blank name: exit 0, the pool ending `  box-i on on 1`); the absolute
   `t.TempDir()` log path back in `TestTools` (verify command 3, run directly: exit 1,
   `koryph.toml:4 is wider than lint.width 120`). Each doc grep exits 1 on main (planner's trial below).

No test is removed.

## How it is verified

| Command        | Asserts                                                                                | `main`                              | With the steps |
| -------------- | -------------------------------------------------------------------------------------- | ----------------------------------- | -------------- |
| `make lint`    | regression: formatted, widths, docs index                                              | exit 0                              | exit 0         |
| finding 1      | `TestRemote` exits 0 and its renamed blank-name subtest ran and passed                 | exit 1                              | exit 0         |
| finding 2      | regression proof: uncached `TestTools` under a forced long `TMPDIR`                    | exit 1                              | exit 0         |
| finding 3      | exit 4 scoped, `job` stated and linked, `stats` named, no `-h`, `diff` or `role` claim | exit 1                              | exit 0         |
| finding 4      | import kept, default qualified and sourced, direct loading named, old claim gone       | exit 1                              | exit 0         |
| targeted tests | `TestRemote`, `TestTools`, on the host's own `TMPDIR`                                  | exit 1 or 0, by the host's `TMPDIR` | exit 0         |
| `make test`    | the suite, on the host's own `TMPDIR`                                                  | exit 2 or 0, by the host's `TMPDIR` | exit 0         |
| `make remote`  | the suite on `x86_64-linux`                                                            |                                     | exit 0         |

The planner's trial, in a throwaway clone of `9acda3e`: with the steps, `koryph fmt` and `make lint`
passed, the four finding commands exited 0 and `make test` passed; on main each finding command
exited 1. Before step 2, `TestRemote` failed with `koryph host " " (<nil>): remote:   is on`.
`TestTools` on main failed under the forced long `TMPDIR` and, in one run, under the dev shell's own
(66 characters); the archived 0116 run failed under 65. Other runs on this laptop pass, so the
ambient rows on main depend on the host. `koryph stats`, `status`, `lint` and `hosts` were probed
with a locally built binary for step 3's statuses.

## Expected size

2 added product lines, measured as `git diff --numstat` of the trial: `remote.go` +2 −2 (the
condition and its comment). The audit gave 1. Tests +14 −11 (`remote_test.go` +10 −8 by the loop,
`format_test.go` +4 −3), docs and spec about +17 −11; not counted. Beside it: `0115-engine-guards`
landed its empty-name refusal as `remote.go` +4.

## Risks

- **The reason stays `the host name is empty`** for a blank name, as the user sees no name either
  way; a distinct wording would add a branch for no new action.
- **The log in `.git/`** relies on `git ls-files --others --exclude-standard` never listing `.git/`;
  that is git's behaviour, not a setting.
- **The install guide cites Claude Code's own page** for a setting koryph does not control; if
  that page moves, `make lint` does not catch it. The import itself does not depend on the page.
- **Verify command 3 creates a directory** of about 110 characters under `TMPDIR` and leaves it;
  it holds only the test's own temporary directories, which Go removes.
- **Left for later plans:** doctor does not check `CLAUDE.md`; the audit's adoption run in a fresh
  consuming project, the Darwin and Linux release verification and the signed tag; the audit's
  trim of duplicated shell-era procedures in `specs/project-assets.md` and `specs/review-flow.md`.
