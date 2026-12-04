<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Engine: one Go tool that projects consume

**Status:** planned. Why each choice was made: [decision 0004](../docs/decisions/0004-engine.md).
[Project assets](project-assets.md) describes v0.3.x until this spec's cutover plan merges.

## Problem

v0.3.0 copies its hooks, scripts and rules into every project and then needs a lock, checksums
and five commands to keep the copies honest. Its guards are shell, its CLI is Go, and some logic
exists in both. A project can edit what governs it, and a review found the copy machinery held
most of the defects.

## Behaviour

```mermaid
flowchart LR
  K[koryph repository<br/>Go engine, signed release tag] -->|flake input,<br/>pinned by flake.lock| D[project dev shell<br/>koryph on PATH]
  D -->|koryph setup| G[.koryph/ generated, git-ignored<br/>rules, roles, docs, hook calls]
  D -->|git hooks call koryph hook| C[commit guards]
  D -->|koryph approve, merge,<br/>push, review, doctor| W[the workflow]
  P[project, tracked:<br/>koryph.toml, trust/, plans/,<br/>specs/, AGENTS.md pointer] --> C & W
  E[enhancement request<br/>in koryph's tracker] --> K
```

- **One binary.** Every guard, check and workflow step is a `koryph` command written in Go. Git
  hooks are one-line calls to `koryph hook <name>`. No shell or make logic ships, but for the
  job script `koryph remote` runs on a compute host, which has no `koryph`.
- **Make include.** A project that uses make may include the generated `.koryph/koryph.mk`
  in its own `Makefile`: one target per engine action, each a one-line call to `koryph`, so
  its SDLC actions sit beside its build targets. It is optional and holds no build target
  of any project.
- **Consumed, never changed.** A project tracks only what it owns: `koryph.toml`, `trust/`, its
  plans and specs, its `AGENTS.md` (which points at the shared rules) and its harness settings.
  Nothing of koryph's is committed in a project.
- **Distribution.** koryph is public. A project's flake takes it at a release tag
  (`github:koryph/koryph/<tag>`) and puts the package in its
  dev shell; `flake.lock` pins it. Updating koryph is updating that input, through a plan like
  any other change. Homebrew, apt and other package managers: **Status:** planned, for
  bootstrapping a project that has no flake yet.
- **Provenance.** `koryph version` says where the binary came from: the version, the commit
  and its date, the hash of the source it was built from, the Go version, the system and the
  pinned nixpkgs revision. A build of uncommitted or unreleased source says so. It names no
  branch and no wall-clock time: a flake build sees neither, and the same commit always
  builds the same binary.
- **The main branch** is the name the owner gave `koryph setup`, else the one `origin/HEAD`
  names in the clone, else `main`. Settings are read from it, and
  every guard, message and remote ref uses its name.
- **Setup.** The owner runs `koryph setup` once per clone; it writes the one-line hook calls
  into the clone's git directory, where every worktree runs them, and refuses when
  `core.hooksPath` points elsewhere. Each dev-shell entry writes `.koryph/` from the binary's
  embedded files (the shared agent rules, roles and docs) when it is missing, another
  version wrote it or a file in it differs, and says when the hooks are not enabled. The
  directory is ignored through the clone's `.git/info/exclude`.
- **Guards.** The guard rails keep the behaviour [workflow](../assets/docs/workflow.md) lists.
  One is added. `koryph merge` ends with a signed commit that marks the plan done and carries
  its review record, and `koryph push` refuses a range in which a commit touching a file outside
  `workflow.direct_on_main` is not followed by the signed done commit of the plan its `Plan:`
  trailer names. That closes `git cherry-pick` and `git revert`.
- **Review in the terminal.** `koryph review <slug>` prints the review card and
  `koryph diff [<slug>]` shows the plan's change against `main` side by side; without a slug it
  takes the plan of the branch checked out.
- **Doctor.** `koryph doctor` changes nothing. It reports the version in use, the hooks,
  the trust lists, `koryph.toml`, the project's pointer to the shared rules and the harness
  baseline rules, and its verdict and exit status agree.
- **Network.** The binary holds no network client. Only `koryph push`, `koryph release` and
  `koryph remote` run `git` or `ssh` against another machine.
- **Release.** `koryph release <version>` works in any project koryph manages: it signs the
  tag `v<version>` on `main` and pushes it. Only the project's owner releases: the tag's
  signature must count for `trust/approvers` on `main`, `[autonomy]` has no key for it, and
  the harness baseline denies the command to agents.
- **Platform permissions.** Where an action ends on the project's remote (`push`, `release`),
  the remote's own permissions decide with koryph's: a branch or tag the platform protects is
  written only by a user it allows, and its refusal is koryph's refusal, leaving nothing
  half-done here. koryph asks the platform nothing itself. **Status:** planned: reading a
  user's platform role to decide an action that does not end on the remote.
- **Agents.** Each SDLC role is defined once in koryph: designer, planner, implementer,
  reviewer, auditor and supervisor, with more added by plan. A definition gives the role's
  purpose, capability tier, permissions, inputs, steps and output format, and links only to the
  shared rules and docs.
- **Harnesses are the user's.** Which harnesses a user has (`claude`, `codex`, `grok`), the
  model each tier means in each, and which harness runs each role are that user's settings
  in `~/.config/koryph/`; a project lists none, so two contributors with different harnesses
  work on the same project. `koryph role <role>` prints the command that starts the role in
  the harness the user's settings give it, with the model and that harness's own permission
  mechanism. A role whose harness the user lacks runs in the first harness they list, with
  a warning: koryph refuses a role only for a user who lists none. What a harness must load
  from a file is written at dev-shell entry inside the clone and ignored through its
  `.git/info/exclude`: a sub-agent file for Claude Code. koryph writes nothing in a
  harness's home.
- **Review independence.** A review has one of three levels, strongest first: `harness` (the
  reviewer runs in another harness than the implementer), `model` (the same harness, another
  model) and `session` (the same model, in a session that did not see the implementation).
  koryph derives the level from the user's settings. `review.independence` in `koryph.toml` on
  `main` is the least a project accepts (default `session`): `koryph doctor` and the review
  card state the level a user reaches, the done commit records it, and `koryph merge` refuses
  a level below the project's.
- **Autonomy.** `[autonomy]` in `koryph.toml` on `main` sets `approve`, `merge` and `push` to
  `owner` (the default) or `delegate`. An approval and a merge are signed commits: a key in
  `trust/approvers` always signs them; a key in `trust/delegates` only when the step is set to
  `delegate`, and the commit then says it was delegated. A plan that changes `koryph.toml` or
  `trust/` takes an approver's key in either mode. The harness
  baseline denies an agent `koryph approve`, `merge` and `push` and the make include's
  targets for them; `koryph doctor` requires each rule while its step is `owner`.
- **Size.** A plan's `size:` is its target in added lines of product code. `koryph.toml` names
  the globs of the project's tests, of its docs and of files that are not counted (lock and
  generated files); every other path a change touches is product. The card and the done
  commit give the three numbers. Tests and docs have no target: the reviewer judges each on
  what it covers. A change over its target merges only when the review note says what the
  extra product lines are for, which the reviewer has judged. Over `refinement.size_cap`
  times the target (default 2) the work stops for a scope review, a planning-tier read of
  every product line against the plan and the spec at the project's review independence;
  what is still over after it merges only with the owner's reason and an approver's key,
  never a delegate's. No count alone refuses a test, a doc line or a needed fix.
- **Refinement.** A fix cycle changes only what the accepted findings name, and the open
  findings fall with each cycle. A plan has `refinement.fix_cycles` cycles (default 3). The
  note states the cycles used; past the allowance, or for work after the findings reached
  none, it states the reason, the card warns, and the merge is accepted as the autonomy mode
  says. The audit of a release follows the same rules.
- **Scope.** A change holds what its plan's steps and the spec require and nothing else. An
  idea beyond them is written in the note's `Proposed, not built` part, which the card shows
  and the done commit keeps for the owner; no agent builds or accepts it. A plan that
  removes a test names it with the reason.
- **Width.** `koryph lint` refuses a line of product or test code wider than `lint.width`
  characters (default 120), so a count of lines cannot be met by packing them.
- **No rule in memory.** A session is started with a role and a plan and needs nothing else:
  no rule or constraint of the workflow lives in a harness's memory or in a hand-written brief.
- **Self-hosting.** koryph's own repository takes its last release as a flake input, so a
  change to the engine guards nothing until it is released. Its own `Makefile` has only the
  build targets the engine does not provide, beside the make include.

### Constraints

- A project's product code is expected within `refinement.ceiling` lines (10,000 here),
  measured by git: the tracked files that no `refinement` glob names as tests, docs or
  uncounted, `plans/` left out. Each merge record and `koryph doctor` report the total, as
  a warning past the ceiling; it refuses nothing.
- A guarded commit stays under the two-second budget of
  [decision 0001](../docs/decisions/0001-reboot.md).

## Acceptance criteria

- [ ] AC1: a project whose flake takes koryph as an input has `koryph` in its dev shell; in a
  fresh clone the first shell entry writes `.koryph/`, `koryph setup` enables the hooks, and a
  second run of either changes nothing.

- [ ] AC2: after setup `git status` is clean, and no path under `.koryph/` can be committed.

- [ ] AC3: every assertion of v0.3.0's workflow suite has a Go test of the same behaviour,
  but for the [assertions the engine drops](#assertions-the-engine-drops), and the tests pass
  on `aarch64-darwin` and `x86_64-linux`. **Status:** planned: `aarch64-linux`.

- [ ] AC4: `koryph push` refuses a cherry-picked or reverted commit on `main` that touches a
  file outside `workflow.direct_on_main`, and a done commit no approver or allowed delegate
  signed.

- [ ] AC5: with the flake input moved to a newer tag, the next dev-shell entry rewrites
  `.koryph/` and `koryph doctor` reports the new version; nothing else is needed to update.

- [ ] AC6: `koryph doctor` changes nothing, reports a crashing check as `FAIL`, and its verdict
  and exit status agree.

- [ ] AC7: the binary links no network client (`go list -deps` shows no `net/http`), and no
  command other than `push`, `release` and `remote` runs `git` or `ssh` against another
  machine.

- [ ] AC8: the tests need no terminal, no network and no host configuration, and every clock
  they read is injected.

- [ ] AC9: at the cutover no shell script or hook script ships but the job script
  `koryph remote` runs on a compute host, the only make file shipped is the optional include
  of one-line `koryph` calls, and the record states the product code's total.

- [ ] AC10: koryph's repository runs on its own last release through its flake input.

- [ ] AC11: for each role and each harness in the user's settings, `koryph role <role>` prints
  a command that starts it; the reviewer's and auditor's cannot write to the project, by that
  harness's own permission mechanism; the dev-shell entry writes the files a harness loads inside the clone
  and nothing in a harness's home; `koryph doctor` fails when one is missing; a role whose
  harness the user does not list runs in the first they list, with a warning.

- [ ] AC12: every link in a role definition resolves inside `.koryph/`, and no role or shared
  rule tells an agent to use its memory for a rule.

- [ ] AC13: neither the tree nor any commit reachable from the public `main` names a consuming
  project.

- [ ] AC14: with `approve` or `merge` set to `delegate`, a key in `trust/delegates` completes
  the step and the commit records it; set to `owner`, that key is refused; a plan that changes
  `koryph.toml` or `trust/` takes an approver's key in either mode; a setting that is not on
  `main` changes nothing; with `push` set to `owner`, doctor fails a harness that lacks the deny
  rule.

- [ ] AC15: in a project that is not koryph, `koryph release <version>` pushes a tag signed by
  a key in `trust/approvers`; a delegate's key, a version that disagrees with the project's
  `VERSION` file, or a remote that refuses the tag ends in a refusal with no tag left here.

- [ ] AC16: on `plan/<slug>`, `koryph diff` with no argument shows that plan's change against
  `main` and nothing else; on `main` it is refused, naming the argument.

- [ ] AC17: a user with one harness who names different models there for the reviewer and
  the implementer reaches `model`, with the same model or one unnamed `session`, and with
  the reviewer in another harness `harness`; the card and the done commit state it; a project whose `review.independence` is
  above the user's level refuses the merge and `koryph doctor` fails, naming what is missing.

- [ ] AC18: `koryph version` of the released package prints the version, commit, commit date,
  source hash, Go version, system and nixpkgs revision; the dev shell's build prints the source
  hash and that it is a development build; two builds of one commit are identical.

- [ ] AC19: in a clone whose `origin/HEAD` names `trunk`, every command guards `trunk` and
  reads its settings there; a name given to `koryph setup` wins; with neither, `main` is used;
  `koryph doctor` shows the name and where it came from.

- [ ] AC20: a project whose `Makefile` includes `.koryph/koryph.mk` runs each engine action
  as a make target and extends `fmt` and `lint` with its own steps; a project that does not
  include it has none of the targets and every `koryph` command still works; the harness
  baseline denies an agent the include's `approve`, `merge`, `push`, `release` and `setup`
  targets as it denies the commands.

- [ ] AC21: a file under `.koryph/` that was edited, deleted or added by hand makes
  `koryph doctor` fail naming it, and the next dev-shell entry restores the directory.

- [ ] AC22: lines a change adds to paths under the tests, docs and uncounted globs never
  count against `size:`. A change whose product lines exceed `size:` is refused without the
  note's reason and merges with it; over `size_cap` times `size:` a delegate's merge is
  refused, and an approver's merges with a reason. The card and the done commit give
  product, test and doc lines.

- [ ] AC23: a note stating more fix cycles than `fix_cycles` without a reason is refused; with
  one the card carries a warning and the merge follows the autonomy mode.

- [ ] AC24: the card shows the note's `Proposed, not built` part, and a plan that removes a
  test without naming it fails review.

- [ ] AC25: `koryph lint` refuses a code line wider than `lint.width`, and no line of the
  engine is wider.

- [ ] AC26: `koryph doctor` reports the product total against `refinement.ceiling` as a
  warning that fails nothing.

### Assertions the engine drops

Each tested behaviour of v0.3.0's shell that the engine does not have, so no Go test repeats
it.

| What v0.3.0 tested                                                                      | Assertions | Why the engine has none                                                    |
| --------------------------------------------------------------------------------------- | ---------- | -------------------------------------------------------------------------- |
| The review note stored as a git note that follows the rebase                            | 2          | The note is the done commit's body                                         |
| The card's row of lines a change adds under a Known limits heading                      | 1          | Limits are stated in the review note                                       |
| `make review OPEN=worktree`: a checkout with the merge's change staged, and its removal | 4          | `koryph diff` shows the change; no checkout is made                        |
| `make setup` pointing `core.hooksPath` at `.koryph/hooks`                               | 1          | The hooks are installed in the git directory                               |
| The shell helper that read path lists                                                   | 2          | The helper is gone                                                         |
| `make merge` refusing outside the dev shell                                             | 2          | The binary needs no tool whose options differ by platform                  |
| The installed scripts working without the CLI                                           | 5          | Every action is the binary                                                 |
| `make repair` restoring the committed copy of `.koryph/`                                | 5          | `.koryph/` is generated and never committed                                |
| The notice of a newer release, in doctor and at dev-shell entry                         | 4          | The engine makes no network call; the version is the flake pin             |
| Doctor failing when `Makefile` or `flake.nix` no longer pulls in `.koryph/`             | 2          | The make include is optional and the flake imports nothing from `.koryph/` |

## Out of scope

- Package-manager builds, until the flake path is released.
- The Orca plugin and launching harness sessions ([decision 0001](../docs/decisions/0001-reboot.md)).
- Containers and test tiers ([containers](containers.md), [test tiers](test-tiers.md)).
- Windows.
