<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Configuration

A project's settings live in `koryph.toml`; a user's in their own settings file.

## `koryph.toml`

Commands that load project policy read the file as committed on the
[main branch](#the-main-branch): an uncommitted edit or one on a plan branch changes nothing, and
changing a setting takes an approved plan, whatever `workflow.direct_on_main` says. A missing file
or key means the default. A missing main branch in a repository with commits, an unparseable file
or a value of the wrong type or outside its range stops the command. Commands ignore an unknown
key; `koryph doctor`'s `config` check fails, naming each.

| Key                                                   | Default                                                        | Effect                                                                                                                                                                                |
| ----------------------------------------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `workflow.direct_on_main`                             | `["specs/*", "plans/*", "docs/*"]`                             | Globs that may be committed directly on `main`; `*` matches across directories; never `koryph.toml`                                                                                   |
| `commit.types`                                        | `feat fix docs style refactor perf test build ci chore revert` | Allowed Conventional Commits types (lowercase words)                                                                                                                                  |
| `commit.scopes`                                       | `[]`                                                           | Allowed scopes; empty allows any. A scope stays optional                                                                                                                              |
| `commit.subject_max`                                  | `72`                                                           | Longest subject, in characters                                                                                                                                                        |
| `autonomy.approve`, `autonomy.merge`, `autonomy.push` | `"owner"`                                                      | `owner` or `delegate` ([autonomy](../../assets/docs/workflow.md#autonomy))                                                                                                            |
| `review.independence`                                 | `"session"`                                                    | The least independence a review must reach: `harness`, `model` or `session` ([review](../../assets/docs/review.md#independence))                                                      |
| `refinement.size_cap`, `fix_cycles`                   | `2`, `3`                                                       | The merge size cap and the fix cycles a plan has ([settings](../../assets/docs/review.md#settings))                                                                                   |
| `refinement.ceiling`                                  | `0`                                                            | Product total past which doctor and the card warn; `0` is none ([settings](../../assets/docs/review.md#settings))                                                                     |
| `refinement.uncounted`, `tests`, `docs`               | none                                                           | Globs; a path is uncounted, test, doc or product by the first it matches ([refinement](../../assets/docs/review.md#refinement))                                                       |
| `lint.width`                                          | `120`                                                          | The most characters `koryph lint` allows on a line of a product or test file other than Markdown; a whole number above `0` ([guard rails](../../assets/docs/workflow.md#guard-rails)) |
| `[[format]]` `glob`, `check`, `write`                 | none                                                           | A formatter for the project's own files; see below                                                                                                                                    |
| `[[doctor.skip]]` `check`, `reason`                   | none                                                           | A doctor check the project skips; without a reason it runs                                                                                                                            |
| `[[harness.waive]]` `harness`, `rule`, `reason`       | none                                                           | A rule of the `claude` baseline the project does not apply; without a reason it is a finding                                                                                          |

### Formatters

`sh` files and extensionless shell scripts, `nix` and `md` files are built in. Each `[[format]]`
entry covers project files matching `glob` (`*` and `?` only) that no built-in covers; the first
matching entry wins. `check` and `write` are lists: an executable and its arguments, run
directly without a shell, with the files appended. `koryph fmt` runs `write`; `koryph lint` and
the pre-commit hook run `check`, which must fail on an unformatted file. The hook runs it in a
scratch copy of the staged files, so pass settings as flags: repository files such as
`.editorconfig` are not there. Files under `.koryph/` are never formatted.

```toml
[commit]
scopes = ["api", "web"]
subject_max = 60

[autonomy]
approve = "delegate"
merge = "delegate"

[[format]]
glob = "*.rs"
check = ["rustfmt", "--edition", "2021", "--check"]
write = ["rustfmt", "--edition", "2021"]
```

## The main branch

Settings, guards and messages use one branch, found in this order: the name given to
`koryph setup <branch>` (stored as `koryph.main` in the clone's git config), the branch
`origin/HEAD` names, then `main`. `koryph doctor` shows it and where it came from:
`ok    main: main (origin/HEAD)`.

## The user's settings

Which harnesses a user has and the models they use are the user's, in
`~/.config/koryph/tiers.toml` (`$XDG_CONFIG_HOME/koryph/tiers.toml` when that is set); a project
lists none.

```toml
harnesses = ["claude", "codex"]   # claude, codex or grok; the first is the fallback

[claude]
planning = "<model>"              # a tier: planning, standard or fast
standard = "<model>"

[codex]
standard = "<model>"
reviewer = "<model>"              # a role's own model wins over its tier's

[roles]
reviewer = "codex"                # the harness that runs the role
```

Each role's tier is in the front matter of its page under `.koryph/roles/`. An empty model counts as
unset. Undecoded keys are refused unless their first component appears in `harnesses`. In `[roles]`
only role names are accepted as keys. In `[claude]`, `[codex]` and `[grok]` role and tier names are
accepted as keys. Unknown listed harnesses are skipped with a warning. A role whose entry names a
harness outside the known listed harnesses falls back to the first known listed harness with a
warning, if one exists. A role with no entry uses the same fallback and warns when several known
harnesses are listed. A user who lists no known harness, or has no file, gets no `.claude/agents/`
files and no `koryph role`, `koryph doctor` skips its harness checks, and their reviews reach
`session`.

`koryph role <role>` prints the command that starts the role in its harness, with its model and
that harness's own permissions. `reviewer` and `auditor` do not write to the project. Their Claude
sub-agents get only `Read, Grep, Glob, Bash`; `<sandbox>` turns on Claude Code's session sandbox,
which must be available, retries no command unsandboxed and denies shell writes to the checkout
and its common git directory. Codex and Grok get a `read-only` sandbox.

| Harness  | `koryph role reviewer` prints                                                                      |
| -------- | -------------------------------------------------------------------------------------------------- |
| `claude` | `claude --agent koryph-reviewer --settings '<sandbox>'`, the sub-agent in `.claude/agents/`        |
| `codex`  | `codex exec --sandbox read-only --model '<model>' 'Read and follow .koryph/roles/reviewer.md.'`    |
| `grok`   | `grok --sandbox read-only --model '<model>' --single 'Read and follow .koryph/roles/reviewer.md.'` |

A role that writes gets `--sandbox workspace-write` in Codex and `--sandbox workspace` in Grok;
without a model for the role, `--model` is left out.
