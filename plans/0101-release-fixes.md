---
issue: none
spec: specs/engine.md
status: draft
size: 30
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

The audit cites AC12 for finding 3 without its spec: it is the releases spec's. No spec and no
page changes. Each page lists `.agents/skills/` as protected and a submodule entry as a finding,
the install page says entry removes the files koryph 0.1.0 wrote, and AC12 says the lock is
updated: the code now does what they say.

```mermaid
flowchart LR
  W[koryph upgrade:<br/>flake.nix rewritten] --> L[nix flake lock]
  L --> Q{a node of flake.lock names koryph's<br/>repository at the release's tag?}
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
   - `TestProtected` (`approve_test.go`): `all` gains `.agents/skills`. `.agents/*` and `*` reach
     it, and so do the two new globs `.agents/skills` and `.agents/skill?`, which reach nothing
     else; `.agents/skills?`, `.agents/skills.md` and `.agents/skills/x/*` do not reach it.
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

3. **Finding 2, the test** (`TestRoles` in `roles_test.go`). What koryph 0.1.0 generated is read
   from `definitions` in `git show v0.1.0:internal/engine/roles.go`: for each role, the untracked
   file `.claude/agents/koryph-<role>.md`, which opens with `---` and `name: koryph-<role>`,
   carries the role's description, the user's model and, for a read-only role, three
   permission keys, and ends with `---`, an empty line and
   `` Read and follow `.koryph/roles/<role>.md`. ``

   The fixture's two files, which hold that last line alone, are replaced: koryph 0.1.0 never
   wrote a file without front matter, and `notes` was never a role. Before `koryph enter` the
   fixture holds:

   | File                 | Content                                                                  | Tracked | After entry |
   | -------------------- | ------------------------------------------------------------------------ | ------- | ----------- |
   | `koryph-planner.md`  | as 0.1.0 wrote it, with a `model:` line                                  | no      | removed     |
   | `koryph-reviewer.md` | as 0.1.0 wrote it, with the three permission keys                        | no      | removed     |
   | `koryph-auditor.md`  | as 0.1.0 wrote it                                                        | yes     | kept        |
   | `koryph-designer.md` | 0.1.0's front matter, then a body of the contributor's own               | no      | kept        |
   | `koryph-notes.md`    | a contributor's own agent, front matter `name: notes` and a line of text | no      | kept        |
   | `mine.md`            | as today                                                                 | no      | kept        |

   Once the tracked file is committed, the clone's `info/exclude` gains
   `/.claude/agents/koryph-*.md`, the line 0.1.0 left there, so the files to remove are ignored
   ones. The subtest asserts each row by name, and that nothing outside the clone changed, as it
   does today. The kept untracked files are removed before the subtest `git status stays clean`,
   as `mine.md` is.

4. **Finding 2, the fix** (`enter` in `setup.go`). The `filepath.Glob` and its loop are replaced.
   Entry removes a file only when all of these hold:

   - git lists it as untracked in `.claude/agents/`, ignored files included: one
     `git ls-files -o -z` of `.claude/agents/koryph-*.md`;
   - its name is `koryph-<role>.md`;
   - its text opens with `---`, then the line `name: koryph-<role>`;
   - its text ends with `---`, an empty line, then the line
     `` Read and follow `.koryph/roles/<role>.md`. ``

   `<role>` is read from the file's name. The description and the model between those lines are
   not compared: they varied with 0.1.0's pages and each user's settings. The loop's comment says
   what the two lines are evidence of.

5. **Finding 3, the test** (`TestUpgrade` in `upgrade_test.go`), beside the cases of the strings
   that do not match. The fixture's `flake.nix` names koryph's input without a tag
   (`git+file://<the tags repository>`) and ends with a comment line that holds the tagged
   string, `# url = "<input>1.2.3";`. It is locked with `nix flake lock`, as the test's first
   lock is, and both files are committed. `koryph upgrade 1.3.0` is refused through the test's
   `unchanged`, whose reason matches `flake\.lock does not hold owner/koryph at v1\.3\.0`:
   `flake.nix`, `flake.lock`, the index and `HEAD` are as they were. The fixture's commit is
   then reset, as the other cases' are.

6. **Finding 3, the fix** (`upgrade` in `upgrade.go`). After `nix flake lock` and before the
   commit, `flake.lock` is decoded with `encoding/json` and the upgrade goes on only when some
   entry of its `nodes` has an `original` that names koryph's repository at the release:

   - its `ref` is `v<version>` or `refs/tags/v<version>`;
   - its `owner` and `repo` joined by `/` are the repository's owner and name, as nix records
     `github:` and its like; or its `url` ends in that owner and name after `:` or `/`, `.git`
     allowed, as nix records `git+` and as the string in `flake.nix` is matched.

   Otherwise it is refused with `refuse`, which the deferred restore already answers by putting
   both files back from `HEAD`:

   > refused the upgrade: flake.lock does not hold `<owner/name>` at `v<version>` after nix flake
   > lock, so the string rewritten in flake.nix is not the input nix locks, and flake.nix and
   > flake.lock are as they were. Next: write koryph's input as one string such as
   > `"github:<owner/name>/v<version>"` and remove any other, a commented-out one included (you)

   `encoding/json` is the standard library's, so `go list -deps` still shows no `net/http`
   ([releases](../specs/releases.md) AC11).

## Expected size

About 27 added lines of product code, inside the 19 to 30 the audit gave:

| File         | Added | What                                                               |
| ------------ | ----- | ------------------------------------------------------------------ |
| `skills.go`  | 1     | the condition, rewritten                                           |
| `plan.go`    | 2     | the list's new entry and its comment                               |
| `setup.go`   | 10    | the listing, the two lines compared and the comment, for 4 removed |
| `upgrade.go` | 14    | the decoding, the match and the refusal                            |

Measured beside it: the whole of `koryph upgrade` landed in 107 lines (0085), the protected
paths in 72 (0091). Tests are not counted: about 70 lines.

## Risks

- **The match of finding 2 is two lines, not the whole file**: an untracked file a contributor
  wrote with exactly 0.1.0's first and last lines is removed. A file of 0.1.0's that a
  contributor edited at either end stays, and Claude Code keeps loading it until they remove it.
- **Only a `git+` input is locked in a test**, since `nix flake lock` of a `github:` input needs
  the network. The `github:` shape (`owner`, `repo`, `ref`) is read from this repository's own
  `flake.lock`.
- **A lock that already held koryph's repository at the requested tag through a second input**
  passes finding 3's check while the rewritten string is a comment.
- **`trust/` gains no entry of its own.** A directory's own entry matters only while the
  directory does not exist: replacing an existing one removes the files under it, which the
  directory's rule already reaches, and `trust/` exists in every project koryph guards.
- **A plan whose `files:` hold `.agents/skill?` or `.agents/skills` now takes an approver's
  key.**
- **This repository runs the pinned release**, so the three fixes guard it only after the next
  release and `koryph upgrade`.
- **No other open plan lists these files.** 0102 and 0103 share none with this plan and may be
  built before or after it.
