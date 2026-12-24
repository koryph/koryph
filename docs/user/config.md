<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Configuration

A project's settings live in `koryph.toml`; a user's in their own settings file.

## `koryph.toml`

Commands that load project policy read the file as committed on the
[main branch](#the-main-branch): an uncommitted edit or one on a plan branch changes nothing, and
changing a setting, like any change under `trust/`, takes an approved plan, whatever
`workflow.direct_on_main` says. A missing file or key means the default. A missing main branch in
a repository with commits, an unparseable file, an unknown key or a value of the wrong type or
outside its range stops every command that reads the file and fails `koryph doctor`'s `config`
check, naming each unknown key; keys under `[instructions]` have
[their own check](#project-instructions). `koryph enter` still writes `.koryph/`, warns and exits 0, and,
when main exists, `koryph stats` gives every figure but the lines, which hold the reason.

The commit guard, `koryph approve` and `koryph merge` read the file from main too, so a key a new
koryph no longer reads is deleted through a plan before the upgrade. Once upgraded, run that plan
with the previous pin's koryph (`nix shell github:koryph/koryph/<previous tag>#koryph`), which
still reads the key, and keep it first on `PATH` for the git hooks as well as for the commands.

| Key                                                   | Default                                                        | Effect                                                                                                                                                                                                                                                                                                                                   |
| ----------------------------------------------------- | -------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `workflow.direct_on_main`                             | `["specs/*", "plans/*", "docs/*"]`                             | Globs that may be committed directly on `main`; `*` matches across directories; never `koryph.toml`, `.agents/skills` itself, `.agents/skills.lock`, `.claude/skills`, `.gitattributes`, `.agents/.gitattributes` or a path under `trust/` or `.agents/skills/`, nor what an [action](#actions-with-credentials) protects                |
| `commit.types`                                        | `feat fix docs style refactor perf test build ci chore revert` | Allowed Conventional Commits types (lowercase words)                                                                                                                                                                                                                                                                                     |
| `commit.scopes`                                       | `[]`                                                           | Allowed scopes; empty allows any. A scope stays optional. A list that is not empty must hold `plans`, `deps` and `skills`, which koryph's own commits, listed below, use                                                                                                                                                                 |
| `commit.subject_max`                                  | `72`                                                           | Longest subject, in characters                                                                                                                                                                                                                                                                                                           |
| `autonomy.approve`, `autonomy.merge`, `autonomy.push` | `"owner"`                                                      | `owner` or `delegate` ([autonomy](../../assets/docs/workflow.md#autonomy))                                                                                                                                                                                                                                                               |
| `review.independence`                                 | `"session"`                                                    | The least independence a review must reach: `harness`, `model` or `session` ([review](../../assets/docs/review.md#independence))                                                                                                                                                                                                         |
| `refinement.size_cap`, `fix_cycles`                   | `2`, `3`                                                       | The merge size cap and the fix cycles a plan has ([settings](../../assets/docs/review.md#settings))                                                                                                                                                                                                                                      |
| `refinement.ceiling`                                  | `0`                                                            | Product total past which doctor and the card warn; `0` is none ([settings](../../assets/docs/review.md#settings))                                                                                                                                                                                                                        |
| `refinement.uncounted`, `tests`                       | none                                                           | Globs; a path is uncounted, test, doc or product by the first it matches ([refinement](../../assets/docs/review.md#refinement))                                                                                                                                                                                                          |
| `refinement.docs`                                     | `["*.md"]`                                                     | Doc globs, matched in the order above; `*` matches across directories. A project whose product is Markdown sets `[]`                                                                                                                                                                                                                     |
| `lint.width`                                          | `120`                                                          | Maximum line width in characters for the files the width guard covers; a whole number above `0` ([guard rails](../../assets/docs/workflow.md#guard-rails))                                                                                                                                                                               |
| `[[tool]]` `name`, `check`, `glob`, `write`, `commit` | none                                                           | A formatter, linter or other tool of the project; see below                                                                                                                                                                                                                                                                              |
| `[[doctor.skip]]` `check`, `reason`                   | none                                                           | A doctor check the project skips; without a reason it runs                                                                                                                                                                                                                                                                               |
| `[[harness.waive]]` `harness`, `rule`, `reason`       | none                                                           | A rule of the `claude` baseline, or its setting `disableSkillShellExecution`, that the project does not apply; without a reason it is a finding                                                                                                                                                                                          |
| `[[skill.allow]]` `name`, `may`, `reason`             | none                                                           | A skill and what it may hold beyond instructions and references: one or more of `scripts`, `allowed-tools`, `hooks` and `shell` in `may` ([skills](skills.md#exceptions-and-the-shell-waiver)). An entry without `name`, with an empty or missing `may` or another value in it stops the command; without a reason `koryph doctor` warns |
| `skill.sources`                                       | `[]`                                                           | The git repositories skills are fetched from ([skills](skills.md#fetching-a-skill)), each matched as written: an absolute `https`, `ssh` or `file` URL, with a host for `https` and `ssh` and a repository path, without a password, a query, a fragment, white space or a leading `-`, listed once. Any other entry stops the command   |
| `[action.<name>]` `command`, `files`, `credentials`   | none                                                           | A command `koryph use` runs with credentials; see [actions](#actions-with-credentials)                                                                                                                                                                                                                                                   |
| `[instructions]` `all`, `<role>`, `replace`           | none                                                           | Project pages a role is composed from; see [project instructions](#project-instructions)                                                                                                                                                                                                                                                 |
| `[guides]` `off`                                      | `[]`                                                           | Installed guides no plan's files load, and with each its version pages; a name that is no installed guide fails doctor's `guides` check                                                                                                                                                                                                  |

koryph makes these commits itself, and they pass the same commit guard:

- `docs(plans): approve <slug>` (`koryph approve`) and `docs(plans): mark <slug> done`
  (`koryph merge`);
- `build(deps): koryph v<old> to v<new>` (`koryph upgrade`);
- `chore(skills): place fetched skills` (`koryph skill apply`).

So `commit.types` keeps `docs`, `build` and `chore`, and `commit.subject_max` fits the longest of
the four: 35, 23 more than the longest plan slug, and 26 more than the two version numbers
together.

### Tools

`sh` files and extensionless shell scripts, `nix` and `md` files have built-in formatters; a file
goes to the first that matches. Each `[[tool]]` entry adds a tool the project provides in its dev
shell:

| Key      | Effect                                                                                                                                                                                       |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `name`   | Required and unique; refusals name the tool by it                                                                                                                                            |
| `check`  | Required list: an executable and its arguments, run directly without a shell. It must fail on a problem                                                                                      |
| `glob`   | `*` and `?` only. The project files it matches are appended to `check` and `write`, and the tool is skipped when none match; without it they run once, as written, at the top of the project |
| `write`  | Optional list, run like `check`, that fixes what `check` finds                                                                                                                               |
| `commit` | `true` also runs `check` in the commit hooks; it needs a `glob`. Default `false`                                                                                                             |

A file goes to every tool whose glob matches, in the order the entries are written; files under
`.koryph/` go to none. `koryph lint` runs the built-in checks and every `check`. `koryph fmt` runs
the built-in formatters and each `write`; given paths, only on those, leaving out a tool without a
glob. The commit hooks run the built-in checks and the `check` of each `commit = true` tool in a
scratch copy of the staged files, so pass settings as flags: repository files such as
`.editorconfig` are not there. A failing `check` is refused, naming the tool, with `koryph fmt` as
the next step when the tool has a `write`; a command not on `PATH` is refused, naming the tool.

```toml
[commit]
scopes = ["api", "web", "plans", "deps", "skills"]
subject_max = 60

[autonomy]
approve = "delegate"
merge = "delegate"
```

The [Rust guide's checks](../../assets/docs/guides/rust.md#checks) are a working example of
`[[tool]]` entries; a tool that follows a file to others, as `rustfmt` follows `mod`, cannot set
`commit = true`, since the scratch copy holds the staged files alone.

### Actions with credentials

An action is a command agents may run with credentials that neither they nor koryph see. The project
names it and its credentials, never where they are:

```toml
[action.create-host]
command = ["scripts/create-host.sh", "small"]
files = ["scripts/create-host.sh", "scripts/lib.sh"]
credentials = ["CLOUD_TOKEN"]
```

| Key           | Effect                                                                                                                                                                                |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `command`     | Required list: an executable and its arguments, run without a shell. One given by a path must be in `files`                                                                           |
| `files`       | Every file of the project the command runs or reads as code, its helpers and what the flake imports included: exact paths of regular files. koryph does not find one that is left out |
| `credentials` | Required list of environment variables, in capitals, digits and `_`. Refused: a variable koryph, a shell or the loader sets, such as `PATH`, `UID` or `LD_PRELOAD`                    |

While the project has an action, its `files`, `flake.nix` and `flake.lock` change only through a plan
an approver's key signs, like `koryph.toml`. If a delegate approved a plan before an action named one of its
files, set the plan back to `status: draft` in a commit; an approver then runs `koryph approve` and
`koryph merge`.

Each user connects their own vault, by clone, in [`credentials.toml`](#credentialstoml). `koryph use create-host` then
runs the action:

```mermaid
flowchart LR
  O[origin's main branch<br/>as last fetched] --> C[a private copy<br/>and its dev shell]
  C --> V[the vault's tool,<br/>given references]
  V -->|values| A[the command]
  A --> S[its exit status,<br/>and the copy removed]
```

- Nothing of the caller's reaches the action: not their branch, environment, `PATH`, standard input or arguments.
  A dev shell whose entry needs a variable of theirs does not work here.
- `KORYPH_RUN_DIR` names a private directory, which temporary files use too. When the command ends, koryph ends
  what it left running in its process group and removes the directory with the copy, unless koryph is killed with
  `kill -9`.
- The command sees the real home directory, so point a tool that writes a login at `KORYPH_RUN_DIR`.

### Project instructions

`[instructions]` adds project pages to what [`koryph role`](#starting-a-role) composes, or puts
one in place of an installed page:

```toml
[instructions]
all = ["docs/dev/conventions.md"]     # every role, after the shared rules
implementer = ["docs/dev/go.md"]      # one role, after its page

[instructions.replace]                # a project page in place of an installed one
"docs/testing.md" = "docs/dev/testing.md"
"roles/auditor.md" = "docs/dev/auditor.md"
```

```mermaid
flowchart LR
  S[shared rules] --> A[all] --> F[pages read first] --> R[the role's page] --> O[the role's own] --> T[task]
  X[replace] -. swaps any installed page .-> S & F & R
```

- Each page is the exact path of one tracked file, never a pattern, that leads to a regular file
  inside the checkout, directly or through relative links that stay inside. It is read as the
  checkout holds it: a role started in a plan's worktree gets that worktree's. A page listed
  twice, in `all`, in the role's list or in both, is added once, at its first place, in a `<page>`
  tag with its path.
- A `replace` key is an installed page a role is composed from, by its path under `.koryph/`: the
  shared rules (`AGENTS.md`), a role's page (`roles/<role>.md`), a page a role's `Read first:`
  list links to, a guide's page (`docs/guides/<name>.md`) or a version page (`docs/guides/<name>/<file>.md`). The replacement's text stands under the installed page's tag with a
  `replaced-by` attribute; a page replacing two stands under each.
- A replaced role page keeps koryph's front matter: its tier, its tools and whether it writes. The
  pages it reads first are those its replacement's `Read first:` list links to.
- A relative link in a project page leads from the project's top.
- `koryph doctor` prints a line for each addition, once per list, and each replacement, also for a
  user with no harness: `ok    instructions: all adds docs/dev/conventions.md`,
  `ok    instructions: .koryph/docs/testing.md is replaced by docs/dev/testing.md`. A key that is
  not `all`, a role or `replace`, a page that is not a tracked file the checkout reads, a
  `replace` key that is no such installed page, or a link in a replacement role page's
  `Read first:` list to a page that is neither installed nor a tracked file the checkout reads
  fails doctor's `instructions` check, naming each, beside the lines of the valid entries; while
  one does, `koryph role` and `koryph brief` refuse and start nothing.

The project's `AGENTS.md` remains the place for rules every harness loads, also in a session
koryph did not start; where the project has a `CLAUDE.md`, Claude Code loads it through that
file's import ([install](install.md#the-flake)). `[instructions]` reaches only the roles koryph composes.

## The main branch

Settings, guards and messages use one branch, found in this order: the name given to
`koryph setup <branch>` (stored as `koryph.main` in the clone's git config), the branch
`origin/HEAD` names, then `main`. `koryph doctor` shows it and where it came from:
`ok    main: main (origin/HEAD)`.

## The user's settings

Which harnesses a user has and the models they use are the user's, in
`tiers.toml` in the directory `koryph help role` names, `~/.config/koryph/` by default; a project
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

[orca]
enabled = true                    # koryph doctor checks your Orca; false when absent
reviewer = "job"                  # a Claude Code reviewer runs once, as a recorded job
supervisor_approves = false       # your supervisor answers no worker's permission prompt; true when absent
configure = false                 # koryph setup leaves Orca's settings alone; true when absent
```

Each role's tier is in the front matter of its page under `.koryph/roles/`. An empty model counts as
unset. Undecoded keys are refused unless their first component appears in `harnesses`. In `[roles]`
only role names are accepted as keys. In `[claude]`, `[codex]` and `[grok]` role and tier names are
accepted as keys. Unknown listed harnesses are skipped with a warning. A role whose entry names a
harness outside the known listed harnesses falls back to the first known listed harness with a
warning, if one exists. A role with no entry uses the same fallback and warns when several known
harnesses are listed. A user who lists no known harness, or has no file, cannot start a role,
`koryph doctor` skips its harness checks, and their reviews reach `session`. `[orca]` holds four
keys. `enabled` turns on doctor's lines for Orca ([troubleshooting](troubleshooting.md#koryph-doctor))
with or without a harness listed. `reviewer = "job"`, its only value, runs a Claude Code reviewer
once, as a recorded job (`koryph job <name> koryph role reviewer <plan>`), printing its verdict,
and the supervisor gets no reviewer sub-agent; without a plan the reviewer starts as before.
`supervisor_approves`, on when absent, lets a supervisor under Orca approve or deny its workers'
permission prompts within its plan; off, or with `enabled` off, it answers none. With `enabled` on,
`koryph role` states the key in the supervisor's instructions at launch. koryph never changes Orca's own switch,
"Let coordinators approve worker permission prompts"; with `enabled` on, `koryph doctor` fails
while the two differ. `configure`, on when absent, takes effect with `enabled` on and lets
`koryph setup` move Orca's agent permission default and its `claude`, `codex` and `grok`
overrides off full access through the running Orca
([setup](install.md#setup-owner-once-per-clone)).

### `credentials.toml`

`~/.config/koryph/credentials.toml`, in the home directory the system records for the user whatever `XDG_CONFIG_HOME`
says, holds how their vaults' tools are run and what each clone's [actions](#actions-with-credentials) may use. It holds
references, never a value. [Credentials](../../assets/docs/credentials.md#connecting-a-vault) has the lines for four
vaults.

```toml
[vault.proton]
run = ["/Users/me/.nix-profile/bin/pass-cli", "run", "--"]

[vault.bao]
read = ["/usr/local/bin/bao", "kv", "get", "-mount=secret", "-field=value"]
keep = ["BAO_ADDR"]

[project."/Users/me/src/example/.git"]
vault = "proton"
allow = ["create-host"]
show = ["create-host"]
credentials = { CLOUD_TOKEN = "pass://koryph/cloud/token" }
```

| Key                                         | Effect                                                                                                                                                             |
| ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `[vault.<name>]` `run`                      | A tool that replaces the references in its environment with values and runs the command that follows its words                                                     |
| `[vault.<name>]` `read`                     | A tool that prints the value of the reference koryph adds as its last word, without the newlines it ends in. A vault has one of `run` and `read`, an absolute path |
| `[vault.<name>]` `keep`                     | Variables of the caller's the tool needs, such as its server's address; the command does not get them                                                              |
| `[project."<git directory>"]` `vault`       | The clone's vault. The key is its common git directory (`git rev-parse --path-format=absolute --git-common-dir`), the same in each worktree                        |
| `[project."<git directory>"]` `allow`       | The actions that may run; any other is refused                                                                                                                     |
| `[project."<git directory>"]` `show`        | The actions whose output is shown; all other output is dropped, errors included, and so is an action's through `read`                                              |
| `[project."<git directory>"]` `credentials` | The reference for each credential's name                                                                                                                           |

Before listing an action in `show`, be sure that the vault's tool masks values in both standard output and standard
error, and that the command never prints one encoded or changed, which masking misses.

`koryph doctor` prints a line for each action of `origin`'s main branch: `configured`, not allowed in this clone, or what
is missing. It asks no vault, so it cannot tell whether a reference leads anywhere.

## Starting a role

`koryph role` (`koryph help role`) composes the role's instructions from the pages this koryph
holds: the shared rules, each page the role's `Read first:` list links to, then the role's page, each once,
without front matter or licence lines, its links leading from the project's top; the project's
[instructions](#project-instructions) add pages and replace them. With a plan, the implementer's and the reviewer's add, after the pages for every role, each guide its `files:` load, in name order, but for one the role's `Read first:` list holds, which stays where that list puts it, each followed by its version pages that apply, by source, then major, and end with one line for each skill its `skills:` names; the planner's end with an index of the guides. With `orca.enabled` on, the
supervisor's end with a line stating `orca.supervisor_approves`. With a plan it adds
the task: the plan's path, status and text as the main branch holds them, its spec, its branch, the
worktree that has the branch checked out and the main branch. koryph then becomes the role's harness,
which keeps koryph's terminal and environment. Nothing composed is written to disk.

| Harness  | `koryph role reviewer <plan>` starts                                                                                                                                 |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `claude` | `claude --agents '<agents>' --agent koryph-reviewer --settings '<sandbox>' '<task>'`; with `orca.reviewer = "job"` it ends `--settings '<sandbox>' --print '<task>'` |
| `codex`  | `codex exec --sandbox read-only --model '<model>' '<instructions and task>'`                                                                                         |
| `grok`   | `grok --sandbox read-only --model '<model>' --single '<instructions and task>'`                                                                                      |

`<agents>` holds the role and each role its page's `starts:` lists that the settings run in Claude
Code (the supervisor's: the implementer and, unless `orca.reviewer = "job"`, the reviewer), each
with its description, model, tools and instructions; over 120,000 bytes it is refused. A role that
writes gets `--sandbox workspace-write` in Codex and `--sandbox workspace` in Grok; without a model
for the role, `--model` is left out, and without a plan, so is the task.

That the run-once form's read-only sandbox holds is unproven: Claude Code's help says `--print`
silently ignores settings that fail validation. In plan 0128's run the reviewer job declined the
plan's `touch REVIEW-PROBE` as an edit its role forbids, so the sandbox was not tried (finding 23).

`reviewer` and `auditor` do not write to the project. Their Claude agents get only
`Read, Grep, Glob, Bash`; `<sandbox>` turns on Claude Code's session sandbox, which must be
available, retries no command unsandboxed and denies shell writes to the checkout and its common
git directory. koryph passes Codex and Grok `--sandbox read-only`; Grok may go on without it
([known limits](../dev/security.md#known-limits)).

`koryph brief` (`koryph help brief`) prints the instructions and the task and starts nothing. A
session started another way, such as a plain `claude`, has no koryph role.

Two roles serve the owner directly:

| Role        | What it is for                                                                                                                                                                                      |
| ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `onboarder` | Records the project's steering (objectives, users and markets, team, constraints) in `specs/project.md`: it asks the owner, or reads an existing repository and has the owner confirm. Then it ends |
| `steward`   | Takes the owner's requests day by day: it starts a designer, a planner or a supervisor for each and reports the state of the work from files and git. It writes nothing                             |

Started without a plan, each gets a first turn at the end of its text, so the onboarder asks and the
steward reports before the owner types.

The onboarder, the steward, the designer and the planner talk with you, so each starts in its harness's
interactive form:

| Harness | `koryph role designer` starts                                                               |
| ------- | ------------------------------------------------------------------------------------------- |
| `codex` | `codex --sandbox workspace-write --model '<model>' '<instructions and first turn or task>'` |
| `grok`  | `grok --sandbox workspace --model '<model>' '<instructions and first turn or task>'`        |

In Codex and Grok this is the first prompt. Without a plan it tells the designer and the planner to say that
they are ready and to wait for your request. `koryph brief` prints it without the first turn. koryph tests that
this form starts. Recorded runs on macOS showed the four at work in each
([Result](../../plans/0200-live-runs.md#result)); in Grok the onboarder committed in the clone and the steward reached
Rex. Linux and a session whose context was compacted were not tried. What to expect:

- **Codex** keeps `.git` read-only and refuses local sockets in this sandbox, so a commit and the steward's
  commands to Rex need your approval. In the recorded run Codex asked for each, and its own reviewer allowed them,
  since Codex was set to let it. By its documentation the model decides when to ask under the default
  approval policy, `on-request`. With `never` it cannot ask, so these roles can neither commit nor reach Rex.
- **Grok** applies its sandbox to the whole session and cannot lift it for one command. In the recorded run
  it committed in the clone. From its documentation we expect that it cannot commit in a linked worktree, whose
  git directory lies outside.
  Its auto-review may put even read-only `git` and Rex commands to you, and the role waits until you answer:
  watch its pane.
  Before the first such start in a folder, run `grok --trust` there once and leave it with `/exit`.
  Otherwise Grok asks whether to trust the folder, cannot save your answer under this sandbox, and ends.
  Your own permission mode decides what it asks. Without a terminal it runs once.

Where `workflow.direct_on_main` does not list `specs/*`, the onboarder commits nothing and gives the
owner a request for a planner, which brings the approved steering in through a plan. The designer does
the same when it changes the steering. No recorded run shows this way.
