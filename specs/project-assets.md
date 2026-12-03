<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Project assets: install, upgrade and troubleshoot the shared workflow

Why each choice was made: [decision 0003](../docs/decisions/0003-project-assets.md).

## Problem

- The shared workflow (hooks, scripts, agent rules, permissions, docs) is copied between
  projects by hand, and each project runs its tests.
- A blocked agent cannot tell "the rule refused me" from "the installation is broken".
- Setting up a project takes about ten manual steps.

## First release (owner, 2026-12-02)

The first release is plan 0010; `update`, the pin, the notice and `make repair` follow in plan
0025, before the second. Each deferred piece returns when its trigger happens.

| Kept                                                                                                                                                            | Deferred until                                                                                                                                  | Cut                                                                                                     |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `init`, `check`, `update`, `version`, `--dry-run`, pin, new-release notice, merge's installed-file check, `make repair` from git, governance assets (plan 0012) | self-hosting: a second release. GitHub re-check: the first contributor with push access. Asset groups: a second project with a different bundle | seed files, generated upgrade plans, `koryph repair` and `koryph doctor` in the CLI, `-dev` lock checks |

## Behaviour

koryph is a scaffolding tool. A versioned `koryph` CLI carries the workflow files of its own
version. It installs them into a project, upgrades them later, and checks them. A project never
needs koryph or its repository to check out, build, test or commit.

### Platforms

koryph, its CLI and everything it installs work the same on macOS and Linux:
`aarch64-darwin`, `x86_64-linux` and `aarch64-linux`. Windows is a later goal, so nothing may
make it needlessly harder.

- **Scripts use only the dev shell's tools.** The installed tool list provides bash, the GNU
  core utilities, sed, grep, awk, find, diff, git and OpenSSH, so a script never meets the
  host's own (older or BSD) versions. A script started outside the dev shell stops with one
  line saying so.
- **Checksums are over exact bytes.** Installed files are stored without line-ending
  conversion, contain no symbolic links, and no two installed paths differ only by letter
  case.
- **The CLI is one static binary per platform** and handles paths through the standard
  library, never by joining strings with `/`.

### Three kinds of file

| Kind      | Where                                                                        | Who changes it                                                                 |
| --------- | ---------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| installed | `.koryph/` (and `.github/workflows/koryph.yml`, which GitHub requires there) | only the CLI; read-only for people and agents; each file's SHA-256 is recorded |
| seed      | project paths (`Makefile`, `flake.nix`, `AGENTS.md`, `trust/`, …)            | created once by `koryph init` when absent; the project's from then on          |
| config    | `koryph.toml`                                                                | the project, through its normal plans                                          |

Nothing is merged into a file the project owns: no managed blocks and no three-way merge.
Project files pull in the installed ones:

- `Makefile`: `include .koryph/workflow.mk`;
- `flake.nix`: `import ./.koryph/nix/tools.nix pkgs`;
- `AGENTS.md`: a first line telling agents to read `.koryph/AGENTS.md`, and `CLAUDE.md` imports
  both.

### Installed layout

```text
.koryph/
  lock.toml      koryph version and commit, minimum Orca, groups, harnesses
  SHA256SUMS     one line per installed file (checkable with sha256sum -c)
  workflow.mk    make targets: setup, fmt, lint, doctor, plan-*, approve, merge, push
  hooks/         pre-commit, commit-msg, pre-push (core.hooksPath points here)
  scripts/       plan.sh, lib.sh, fmt.sh, docs-index.sh, doctor.sh
  nix/tools.nix  the tools the scripts need
  AGENTS.md      shared agent rules
  roles/         implementer.md, reviewer.md, auditor.md
  docs/          workflow guide, review checklist, plan and spec formats, testing rules
  harness/       baseline permissions per harness
```

Assets come in groups. `core` (hooks, scripts, `workflow.mk`, doctor) is always installed. The
project lists the others in `koryph.toml`: `agents`, `harness`, `docs`, `devshell`, `compute`,
`ci`.

### Project overrides

All overrides are declared in `koryph.toml`. The guards read it from `main`, like plans and
trust lists, so a branch or an uncommitted edit cannot loosen a rule. A missing key means the
default, and an unknown key is a doctor finding.

```toml
[koryph]
groups = ["agents", "harness", "docs", "devshell"]
harnesses = ["claude", "codex", "grok"]
pin = "0.1"        # optional: an exact version, or a release line that accepts its patches

[workflow]
direct_on_main = ["specs/*", "plans/*", "docs/*"]

[commit]
types = ["feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore", "revert"]
scopes = []        # empty: any scope
subject_max = 72

[[format]]         # sh, nix and md are built in; a project adds its languages
glob = "*.rs"
check = ["rustfmt", "--check"]   # a program and its arguments, run without a shell
write = ["rustfmt"]

[lint]
max_file_lines = 500
max_file_lines_exclude = ["*.lock"]

[[harness.waive]]  # a baseline permission rule this project does not apply
harness = "claude"
rule = "Bash(npx *)"
reason = "why"

[[doctor.skip]]
check = "tool:flock"
reason = "why"
```

Prose and build overrides go in the project's own files: its `AGENTS.md` adds or narrows rules,
its `Makefile` adds targets, and its `flake.nix` adds tools.

### Commands

| Command                | Does                                                                                                                                                                                                                                                          |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `koryph init`          | installs the groups, creates missing seeds, writes the lock, prints the remaining steps; never overwrites an existing file. On a project that is already installed it writes nothing, reports the state, and offers `update --plan` when the project is older |
| `koryph update`        | replaces, adds and removes installed files to match the CLI's version; `--dry-run` lists the changes                                                                                                                                                          |
| `koryph update --plan` | writes `plans/koryph-<version>.md`: files, checks, and the upgrade notes of every version between the lock and the CLI                                                                                                                                        |
| `koryph check`         | installed files match `SHA256SUMS`; when the CLI and lock versions match, also byte-for-byte with the CLI's own copy                                                                                                                                          |
| `koryph doctor`        | runs the installed `make doctor`, then adds what only the CLI knows (lock older or newer than the CLI, content differs from the release)                                                                                                                      |
| `koryph repair`        | restores installed files from the CLI's own copy, after showing what it discards and asking; only at the lock's version                                                                                                                                       |
| `koryph version`       | CLI version, commit, minimum Orca                                                                                                                                                                                                                             |

`init` and `update` write files only. They never commit, push or change git config.
`update` refuses when:

- the working tree has uncommitted changes;
- an installed file differs from `SHA256SUMS` (it names the file);
- the CLI is older than the lock, because downgrades are not supported.

It is a no-op at the same version.

A project stays at its lock's version until an upgrade plan merges. With `pin` set, `update` and
`update --plan` also refuse to go past the pin, and say that changing it takes a plan.

### Noticing a new release

- At most once a day, any `koryph` command asks the koryph repository for its latest release
  tag (`git ls-remote`, with the user's own git access) and saves the answer under
  `~/.cache/koryph/`. Offline or without access it stays silent and the command is unaffected.
- When a newer release exists, the CLI ends its output with one line naming it and how to
  install it.
- `make doctor` and the dev shell only read the saved answer; they never use the network. Each
  shows one `info` line when the project is behind, or says the project is pinned.
- `KORYPH_NO_UPDATE_CHECK=1` turns the lookup off.
- Only the version is looked up. Assets always come from the installed CLI.

### Upgrades

- Installed files are replaced by the CLI.
- When a release needs a change in a file the project owns, it ships upgrade notes: numbered
  steps, each with the doctor check that proves it. The agent implementing the generated plan
  applies them.
- An upgrade is one generated plan through the project's normal loop. Its `verify:` is
  `koryph check`, `make doctor` and `make lint`.

### Troubleshooting

`make doctor` is an installed shell script, so it works without the CLI, in a sandbox and for a
new contributor. It only reads. Each check prints one line (`ok`, `FAIL`, `owner`, `skip` or `info`),
and a check that crashes is a `FAIL`, not an abort. The last line is the verdict:

- `installation OK: a refusal is policy, not breakage`, or
- `installation BROKEN: <n> findings`, with a non-zero exit.

| Check                                                                                        | Result when wrong                    |
| -------------------------------------------------------------------------------------------- | ------------------------------------ |
| installed files match `SHA256SUMS`; hooks present and executable; lock is a released version | FAIL                                 |
| `core.hooksPath` is `.koryph/hooks`                                                          | FAIL (owner: `make setup`)           |
| required tools on `PATH`                                                                     | FAIL                                 |
| `koryph.toml` on `main` parses and has no unknown keys                                       | FAIL                                 |
| `refs/heads/main` exists; trust lists on `main` parse; the author is listed                  | FAIL                                 |
| on `plan/<slug>`: the plan exists on `main`, is approved, and its approval is signed         | FAIL                                 |
| primary checkout on `main`, clean, no rebase in progress                                     | FAIL                                 |
| project seeds still pull in the installed files (`Makefile`, `flake.nix`, `AGENTS.md`)       | FAIL                                 |
| each enabled harness has every baseline permission rule, unless waived with a reason         | FAIL                                 |
| a signing key is configured                                                                  | owner (never a failure for an agent) |

Doctor never fixes, fetches, changes git config, reads key contents, runs lint or tests,
judges scope (`make plan-check` does) or touches Orca.

Repair is a separate, confirmed step that doctor names when an installed file does not match
its checksum:

- `make repair` (installed, no CLI needed) restores uncommitted damage from git. It shows the
  diff it will discard and asks for confirmation; without a terminal it needs the
  `CONFIRM=<token>` a dry run prints. It restores a file only when the result matches
  `SHA256SUMS`, removes stray files under `.koryph/` on the same confirmation, and touches
  nothing else.
- `koryph repair` restores from the CLI's own copy when a damaged file was committed and git
  has no good one. It works only at the lock's version, and its result is committed through a
  plan.

Every refusal by a hook or script follows one form:

```text
koryph <where>: refused <what>: <why>. Next: <one action> (owner|you)
```

An unexpected failure (a missing script, an unparseable file) ends with `Next: make doctor`.
Entering the dev shell prints one line when the hooks are not enabled.

### Trust

Two lists on `main`, in git's allowed-signers format:

- `trust/approvers` may approve plans;
- `trust/authors` may commit.

An approver is also an author. The lists are per project: each repository holds its own, koryph
ships and shares none, and `koryph update` never touches them. A contributor is added through
a plan that the project's owner approves.

### Releases and self-hosting

- koryph's source for the installed files is `assets/`. `VERSION` holds the released version: no
  `-dev` suffix, no upgrade notes.
- `make release V=x.y.z` (owner only) runs no tests: `make merge` ran every `verify:` on the
  commit `main` points at. It refuses unless `main` is clean and equal to `origin/main`, `V` is
  `VERSION` and no tag `vV` exists, locally or on `origin`. It then creates an SSH-signed tag,
  verifies it against `trust/approvers` on `main`, asks for confirmation as `make push` does and
  pushes only that tag.

```mermaid
flowchart LR
  O[make release V=x.y.z] --> C{main clean, equal to origin,<br/>VERSION = V, no tag vV}
  C -->|no| R[refused, names the check]
  C -->|yes| T[signed tag] --> V[verified against trust/approvers] --> P[confirmed, tag pushed]
```

- koryph develops under its own last release, installed in its `.koryph/` like any project.
  Editing `assets/` never changes the hooks that guard koryph's own commits.
- A `-dev` build can install, for koryph's tests. Doctor fails on a `-dev` lock and
  `make merge` refuses it.

### Flows

| Flow                | Steps                                                                                                                 |
| ------------------- | --------------------------------------------------------------------------------------------------------------------- |
| New project         | `git init` → `koryph init` → add your key to `trust/` as printed → first commit → `make setup` → `make doctor`        |
| Contributor day one | clone → enter the dev shell → `make setup` → `make doctor` (no CLI needed)                                            |
| koryph upgrade      | install the new CLI → `koryph update --plan` → approve → an agent runs `koryph update` and the notes → verify → merge |
| Blocked agent       | read the `Next:` line; if it is not policy, run `make doctor`                                                         |

## Acceptance criteria

- [ ] AC1: (cut: seed files) from `git init`, the new-project flow reaches a commit that the scope guard refuses
  for being out of scope, using only the commands in the flow.

- [ ] AC2: `koryph init` over existing files changes none of them and lists each one kept. On an
  installed project it writes nothing and names the next step; without a terminal it never
  waits for an answer.

- [ ] AC3: with `koryph` absent from `PATH`, a project with installed assets passes `make lint`,
  `make doctor` and a guarded commit.

- [ ] AC4: `koryph update` adds, replaces and removes installed files to match its version, and
  `--dry-run` writes nothing.

- [ ] AC5: `koryph update` writes nothing and names the cause for each refusal: a dirty tree, a
  drifted installed file, a CLI older than the lock.

- [ ] AC6: (cut: generated upgrade plans) `koryph update --plan` across two versions writes one plan containing both versions'
  upgrade notes in order.

- [ ] AC7: `koryph check` fails on an edited, missing or extra installed file, and on a file
  edited together with `SHA256SUMS` when the versions match.

- [ ] AC8: `make release` refuses when `assets/` differs from the previous tag and `VERSION` does
  not.

- [ ] AC9: `make doctor` changes nothing, reports a crashing check as `FAIL`, and its verdict and
  exit status agree.

- [ ] AC10: every refusal exercised in the workflow suite matches the refusal form.

- [ ] AC11: an edit to `koryph.toml` that is not on `main` changes no guard's behaviour; a
  missing file gives the defaults; an unknown key is a doctor `FAIL`.

- [ ] AC12: doctor reports a missing baseline permission rule, and stops reporting it once it is
  waived with a reason.

- [ ] AC13: an approval signed by a key outside `trust/approvers` is refused, and an author
  outside both lists cannot commit. A key trusted in one project is refused in another whose
  lists do not name it.

- [ ] AC14: an edit to an installed file is refused at commit on a branch whose plan does not
  list it, and `make merge` refuses a branch whose installed files do not match `SHA256SUMS`.

- [ ] AC15: (cut: -dev checks) doctor fails on a `-dev` lock and `make merge` refuses it.

- [ ] AC16: a `[[format]]` entry makes the pre-commit hook and `make fmt` cover that glob.

- [ ] AC17: `make repair` restores an edited and a deleted installed file and removes a stray
  one after confirmation, changes nothing without it, and leaves every other file untouched.
  `koryph repair` (cut).

- [ ] AC18: the whole test suite passes on `aarch64-darwin` and on `x86_64-linux`, with `PATH`
  reduced to the dev shell's own tools, and no test's outcome depends on the host.

- [ ] AC19: with `pin` set, `update` and `update --plan` refuse a version past the pin and name
  the pin; a patch release inside a pinned release line is accepted; a pin edited off `main`
  has no effect.

- [ ] AC20: with a newer tag at the release source, a CLI command prints the one-line notice,
  and a second command within a day makes no lookup. With the source unreachable the command's
  output and exit status are unchanged. Doctor and the dev-shell notice show the saved answer
  and make no network call. A pinned project is told it is pinned.

## Out of scope

- Windows support, beyond not blocking it.
- Wrapping Orca commands; anything Orca's plugin, settings or CLI already does.
- Machine-level assets (Orca settings, account pinning): decided after the Orca spike.
- Downgrades, three-way merges, managed blocks inside project files, coded migrations of
  project-owned files, fetching assets over the network (only the latest version number is looked up), a plugin system, commands that act
  on several projects at once.
