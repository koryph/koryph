---
issue: none
spec: specs/engine.md
status: approved
size: 42
files:
  - internal/engine/skills.go
  - internal/engine/skills_test.go
  - internal/engine/plan.go
  - internal/engine/approve_test.go
  - internal/engine/merge_test.go
  - internal/engine/precommit_test.go
  - internal/engine/push_test.go
  - internal/engine/setup.go
  - internal/engine/roles_test.go
  - internal/engine/upgrade.go
  - internal/engine/upgrade_test.go
  - specs/skills.md
  - specs/engine.md
  - assets/docs/workflow.md
  - docs/user/config.md
  - docs/user/skills.md
verify:
  - make lint
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0101: the release audit's three code findings

The audit of 0.2.0 ([engine](../specs/engine.md) UC16) returned three gating findings in the
engine's code. This plan is their fix cycle (F18): each fix changes what its finding names and
nothing else, and each starts from a test that fails without it.

| Finding | What is wrong today                                                                                                                                        | What it breaks                                                    |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- |
| 1       | With a submodule entry at `.agents/skills` itself, `koryph doctor` prints `ok    skills: none`, and a plan naming exactly that path takes a delegate's key | [skills](../specs/skills.md) F5, F12, F15; AC4, AC18              |
| 2       | `koryph enter` removes every `.claude/agents/koryph-*.md`, a tracked file and a contributor's own included                                                 | [engine](../specs/engine.md) F12; AC11                            |
| 3       | `koryph upgrade` commits and reports an upgrade after rewriting a string nix does not lock, such as a commented-out input                                  | [releases](../specs/releases.md) UC5 steps 3, 3a and 3d; F8; AC12 |

The audit cites AC12 for finding 3 without its spec: it is the releases spec's.

```mermaid
flowchart LR
  W[koryph upgrade:<br/>flake.nix rewritten] --> L[nix flake lock]
  L --> Q{a direct input of flake.lock names koryph's<br/>repository at the release's tag?}
  Q -- yes --> C[commit flake.nix and flake.lock]
  Q -- no --> X[refused: both files<br/>put back from HEAD]
```

## Steps

Write each finding's tests first, run them before the fix and keep the failing output for the
report: `go test ./internal/engine -run 'TestProtected|TestMergeSkills|TestConfig|TestPush|TestSkillsHidden|TestRoles|TestUpgrade'`.

1. **Finding 1, the tests.**

   - `TestSkillsHidden` (`skills_test.go`), after the case of a submodule entry inside a skill:
     the worktree's index drops `.agents/skills` (`git rm -r -q --cached`) and takes it as one
     entry of mode `160000` (`git update-index --add --cacheinfo`), the skill's files staying on
     disk beside a new `.agents/skills/good/run` that opens with `#!/bin/sh`. The line is
     `FAIL  skills:` with `".agents/skills" is a submodule entry`, and holds neither `script` nor
     `.claude/skills`: the entry alone is named.
   - `TestProtected` (`approve_test.go`), before it replaces the list: the globs
     `.agents/skills` and `.agents/skill?` each reach the list `plan.go` holds. Its table, which
     runs against a list of its own, does not change.
   - `TestMergeSkills` (`merge_test.go`), at its end and in a repository of its own, set up as
     the test's first is: by then the first holds a skill, which a plan naming only
     `.agents/skills` could not remove. The plan lists exactly `.agents/skills`, and its change
     stages a plain file there: the guard reads the path, whatever the entry's mode. The three
     subtests of the loop apply: a delegate's key cannot approve it, a delegate's key cannot
     merge it, an approver's key merges it.
   - The commit guard's table in `TestConfig` (`precommit_test.go`) and the push guard's in
     `TestPush` (`push_test.go`) each gain the path `.agents/skills`, first in the list, staged
     as a plain file as the others are.

2. **Finding 1, the fix.** In `checkSkills` (`skills.go`) the report of index entries of mode
   `160000` covers `.agents/skills` itself beside each path under it; a path under
   `.claude/skills` stays out. `protected` (`plan.go`) gains the exact path `.agents/skills`, and
   its comment says the directory's own entry is among them. `reachesProtected`, the commit guard
   and the push guard read that list, so no other code changes.

3. **Finding 1, the specs and the pages.** Each names the directory's own entry beside the paths
   under it, in the words "`.agents/skills` itself":

   | File                      | Where                                                                                                   |
   | ------------------------- | ------------------------------------------------------------------------------------------------------- |
   | `specs/engine.md`         | F15's list of protected paths, which is the one the skills spec's F5 points to                          |
   | `specs/skills.md`         | F5's first sentence; F12, "or in place of `.agents/skills` itself" after the submodule entry; AC4; AC18 |
   | `assets/docs/workflow.md` | Autonomy, the list under Signatures: the page every other page links for it                             |
   | `docs/user/config.md`     | the row of `workflow.direct_on_main`                                                                    |
   | `docs/user/skills.md`     | the list under The approver's key; under What doctor checks, the submodule entry of Hidden content      |

   No criterion is ticked or unticked.

4. **Finding 2, the test** (`TestRoles` in `roles_test.go`). What koryph 0.1.0 generated is read
   from `definitions` in `git show v0.1.0:internal/engine/roles.go` and from the front matter of
   `git show v0.1.0:assets/roles/<role>.md`. For each of its six roles it wrote the untracked
   file `.claude/agents/koryph-<role>.md`, whose whole text is:

   ```text
   ---
   name: koryph-<role>
   description: <the role's description in 0.1.0>
   model: <the user's model for the role>
   tools: Read, Grep, Glob, Bash
   disallowedTools: Edit, Write, NotebookEdit
   permissionMode: dontAsk
   ---

   Read and follow `.koryph/roles/<role>.md`.
   ```

   The `model:` line is there only when the user's settings named a model. The three lines after
   it are there for the two read-only roles, `auditor` and `reviewer`, and for no other.

   The fixture's two files, which hold the last line alone, are replaced: koryph 0.1.0 never
   wrote a file without front matter, and `notes` was never a role. Before `koryph enter` the
   fixture holds, in `.claude/agents/`:

   | File                              | Content                                                          | Tracked | After entry |
   | --------------------------------- | ---------------------------------------------------------------- | ------- | ----------- |
   | `koryph-planner.md`               | as 0.1.0 wrote it, with a `model:` line                          | no      | removed     |
   | `koryph-reviewer.md`              | as 0.1.0 wrote it, with the three permission lines and no model  | no      | removed     |
   | `koryph-auditor.md`               | as 0.1.0 wrote it                                                | yes     | kept        |
   | `koryph-designer.md`              | as 0.1.0 wrote it but for a description of the contributor's own | no      | kept        |
   | `koryph-implementer.md`           | as 0.1.0 wrote it, with a `tools:` line the contributor added    | no      | kept        |
   | `koryph-notes.md`                 | 0.1.0's shape for a role it never had                            | no      | kept        |
   | `koryph-old/koryph-supervisor.md` | as 0.1.0 wrote `koryph-supervisor.md`, one folder down           | no      | kept        |
   | `mine.md`                         | as today                                                         | no      | kept        |

   Once the tracked file is committed, the clone's `info/exclude` gains
   `/.claude/agents/koryph-*.md`, the line 0.1.0 left there, so the files to remove are ignored
   ones. The subtest asserts each row by name, and that nothing outside the clone changed, as it
   does today. The kept untracked files are removed before the subtest `git status stays clean`,
   as `mine.md` is.

5. **Finding 2, the fix** (`enter` in `setup.go`). The `filepath.Glob` and its loop are replaced.
   `setup.go` gains what 0.1.0 wrote, which no page of this build holds: its six roles, each
   with its description, word for word from step 4's source. Entry removes a file only when all
   of these hold:

   - git lists it as untracked, ignored files included, directly in `.claude/agents/`: one
     `git ls-files -o -z` of the pathspec `:(glob).claude/agents/koryph-*.md`, in which `*`
     does not cross a `/`;
   - its name is `koryph-<role>.md` for one of the six roles;
   - its whole text is step 4's for that role, with the `model:` line or without it. That line
     is `model:`, a space and any text to the line's end; nothing else in the file may differ.

   The comment on the six descriptions says they are 0.1.0's and why they are compared: a file
   that differs anywhere but in its model is a contributor's.

6. **Finding 3, the test** (`TestUpgrade` in `upgrade_test.go`), beside the cases of the strings
   that do not match. A third local repository is a flake whose one input, not a flake, is the
   tags repository at `refs/tags/v1.3.0`. The fixture's `flake.nix`:

   - names koryph's input without a tag (`git+file://<the tags repository>`);
   - takes the third repository as an input, so the lock holds a node, not a direct input, that
     already names koryph's repository at `v1.3.0`;
   - ends with a comment line that holds the tagged string, `# url = "<input>1.2.3";`.

   It is locked with `nix flake lock`, as the test's first lock is, and both files are
   committed. `koryph upgrade 1.3.0` is refused through the test's `unchanged`, whose reason
   matches `flake\.lock holds no direct input naming owner/koryph at v1\.3\.0`:
   `flake.nix`, `flake.lock`, the index and `HEAD` are as they were. The fixture's commit is
   then reset, as the other cases' are.

7. **Finding 3, the fix** (`upgrade` in `upgrade.go`). After `nix flake lock` and before the
   commit, `flake.lock` as nix left it is decoded with `encoding/json`. A direct input is a name
   under `inputs` of the node that `root` names whose value is a node's name; a value that is a
   list follows another input and is passed over. The upgrade goes on only when one direct
   input's node has an `original` with:

   - a `ref` that is `v<version>` or `refs/tags/v<version>`;
   - an `owner` and a `repo` that, joined by `/`, are the repository's owner and name, as nix
     records `github:` and its like; or a `url` that ends in that owner and name after `:` or
     `/`, `.git` allowed, as nix records `git+` and as the string in `flake.nix` is matched.

   What the committed lock held is not read: one that is stale, or does not hold the input yet,
   is a start `nix flake lock` brings up to date
   ([releases](../specs/releases.md) UC5). Otherwise the upgrade is refused with `refuse`,
   which the deferred restore already answers by putting both files back from `HEAD`:

   > refused the upgrade: flake.lock holds no direct input naming `<owner/name>` at `v<version>`
   > after nix flake lock, so the string rewritten in flake.nix is not the input nix locks, and
   > flake.nix and flake.lock are as they were. Next: write koryph's input as one string such as
   > `"github:<owner/name>/v<version>"` and remove any other, a commented-out one included (you)

   `encoding/json` is the standard library's, so `go list -deps` still shows no `net/http`
   ([releases](../specs/releases.md) AC11).

## Expected size

About 41 added lines of product code, where the audit gave 19 to 30. Its review asked for the
whole of 0.1.0's text in finding 2 and for the direct input in finding 3:

| File         | Added | What                                                                                    |
| ------------ | ----- | --------------------------------------------------------------------------------------- |
| `skills.go`  | 1     | the condition, rewritten                                                                |
| `plan.go`    | 2     | the list's new entry and its comment                                                    |
| `setup.go`   | 22    | the six descriptions (8), the listing and the whole-text comparison (14), for 4 removed |
| `upgrade.go` | 16    | the lock decoded (5), its direct inputs matched (7) and the refusal (4)                 |

Measured beside it: the whole of `koryph upgrade` landed in 107 lines (0085), the protected
paths in 72 (0091). Tests and pages are not counted: about 90 lines of tests and 8 of pages.

## Risks

- **A file that differs from 0.1.0's only in the value of its `model:` line is removed**: that
  value was the user's setting, and 0.1.0 wrote whatever it named. One changed anywhere else
  stays, and Claude Code keeps loading it as a sub-agent until its contributor removes it; so
  does one a development build between releases wrote with another description.
- **Only a `git+` input is locked in a test**, since `nix flake lock` of a `github:` input needs
  the network. The `github:` shape (`owner`, `repo`, `ref`) is read from this repository's own
  `flake.lock`.
- **A second direct input that already names koryph's repository at the requested tag** passes
  finding 3's check while the rewritten string is a comment.
- **`trust/` gains no entry of its own.** A directory's own entry matters only while the
  directory does not exist: replacing an existing one removes the files under it, which the
  directory's rule already reaches, and `trust/` exists in every project koryph guards.
- **A plan whose `files:` hold `.agents/skill?` or `.agents/skills` now takes an approver's
  key.**
- **This repository runs the pinned release**, so the three fixes guard it only after the next
  release and `koryph upgrade`.
- **0103 also lists `assets/docs/workflow.md` and `docs/user/skills.md`**, and trims the list
  step 3 completes on the skills page: this plan is built first, and 0103 after it is merged.
  0102 and 0100 list none of this plan's files. The old drafts 0016 (`internal/*`,
  `docs/user/*`) and 0018 (`docs/user/*`) reach some by their globs and are not being built.
