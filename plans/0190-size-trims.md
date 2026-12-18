---
issue: none
spec: specs/language-guides.md
status: approved
size: 47
files:
  - internal/roles/versions.go
  - internal/roles/versions_test.go
  - internal/doctor/orca.go
  - internal/settings/lock.go
  - internal/settings/settings_test.go
  - internal/setup/setup.go
  - internal/cli/guides_test.go
  - internal/cli/orca_test.go
  - internal/cli/roles_test.go
  - assets/roles/implementer.md
  - assets/roles/reviewer.md
  - docs/decisions/0009-guide-versions.md
  - docs/user/install.md
  - specs/engine.md
  - specs/language-guides.md
verify:
  - make lint
  - o=$(go test -count=1 -v -run '^TestDeclaredMajors$' ./internal/roles) || { printf '%s\n' "$o"; exit 1; }; printf '%s\n' "$o" | grep '^--- PASS[:] TestDeclaredMajors '
  - go test -count=1 -v -run '^(TestGuideLoading|TestBudget|TestRoles|TestOrcaVersion|TestOrcaClone|TestOrcaConfigure|TestOrcaTypeNames)$' ./internal/cli
  - git grep -nE 'engineType|legacyRoles|engine[.](pin|orcaRuntime|launch)|koryph 0[.]1[.]0' -- internal docs/user specs/engine.md; test $? -eq 1
  - git diff --numstat "$(git merge-base main HEAD)" HEAD -- 'internal/*.go' ':!*_test.go' | awk '{n+=$2-$1} END{print n+0, "fewer product lines"; exit n<270}'
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0190: four size trims

An analysis of 1.0.0 found four pieces of product code that cost more than they give. The owner
approved removing them on 2026-12-18. They are independent, so each is a commit of its own.
Requirements met: [language guides](../specs/language-guides.md) F26 and AC49,
[engine](../specs/engine.md) F12 and AC11, all four as step 5 amends them.

**After [0188](0188-onboarder-steward-roles.md) and [0189](0189-onboard-command.md).** This plan shares
`internal/cli/roles_test.go` with the first and `docs/user/install.md` with the second, so it is built
when both have merged.

## Steps

1. **A value declares only versions of one major.** In `internal/roles/versions.go`, remove everything
   from `type version` through `admitted`, but for the pattern `versionText`. In its place:

   - `declaredMajors(value string) ([]int, bool)` splits the value at `||`, trims each alternative and
     takes its major. One alternative it cannot read makes the whole value unreadable.
   - An alternative is read by `versionText`, the pattern of npm's versions that is there now. It gains
     an optional `^`, `~` or `=` at its start and captures the major alone. Each of these forms stays
     within its major. `>=`, every other comparator, two comparators in a row and a hyphen range can
     span majors, and are unreadable. So are a malformed version and a major too large for an `int`.

   `declaration` calls it and loses its `newest` parameter; remove `Guide.newest`. `majorGaps` stays:
   `^6 || ^7` still declares a run of majors.

   | Value                                                            | Today                             | With this plan                                |
   | ---------------------------------------------------------------- | --------------------------------- | --------------------------------------------- |
   | `^5.2.0`, `~2.1`, `5.x`, `5`, `4 \|\| 5`                         | 5; 2; 5; 5; 4 and 5               | the same                                      |
   | `^5.0.0-rc.1`, `5.0.0-rc.1`                                      | 5                                 | the same: a pre-release counts as its major   |
   | `>=4`, `>=4 <6`, `4 - 5`, with pages for 4 and 5                 | 4 and 5                           | unreadable                                    |
   | `>=6`, with pages up to 5                                        | 6                                 | unreadable                                    |
   | `^5.1.0 <5.3.0`                                                  | 5                                 | unreadable                                    |
   | `<5`, `<=5`, `>5`                                                | the majors below, up to, or above | unreadable                                    |
   | `>=5 <4`, which admits nothing                                   | unreadable                        | the same                                      |
   | `5.`, `5./foo`, `5.2.0>=6`                                       | unreadable                        | the same                                      |
   | `*`, `x`, `latest`, `workspace:*`, a tag, a path, a URL, no text | unreadable                        | the same                                      |
   | `^4 \|\| ^6`, with pages up to 5                                 | 4; the 6 is dropped               | 4 and 6: pages 4 and 5, and doctor warns of 6 |

   Unreadable means what it means today: no version page of that source, and doctor names the file,
   the field and the text. The last row follows from removing the cap, which only an open range
   needed: a major the project names now gets F26's rule for a major no page lists.

   In `assets/roles/implementer.md` and `assets/roles/reviewer.md`, the sentences an agent started
   without a plan follows change the same way. From "If that file does not parse" to "and for each,"
   they become: "If that file does not parse, or a field it holds is anything but versions of one major
   each, such as `5.1.0`, `5.x`, `^5.1.0` or `~5.1`, separated by `||`, no page of that source applies.
   Otherwise each version declares its major, and for each,".

2. **Errors name the types that exist.** Remove `engineType` from `internal/doctor/orca.go`; its two
   callers use the decoder's error as it is. In `ParseLock` (`internal/settings/lock.go`) the
   decoder's error is printed unchanged. The messages then say `doctor.` and `settings.Pin`, not
   `engine.`, a package that is gone. F7 of [go structure](../specs/go-structure.md) kept texts
   unchanged through the restructure, which plan 0180 finished.

3. **The files koryph 0.1.0 wrote are left alone.** In `internal/setup/setup.go`, remove `legacyRoles`,
   `removeLegacyRoles` and its call in `Enter`. In `docs/user/install.md`, the sentence that begins
   "If project policy loads" becomes "It writes no file for a harness", with its link.

4. **Orca's status is read in one place.** In `internal/doctor/orca.go`, add
   `readOrcaStatus(d report.Diagnostics) (orcaStatus, error)`, which runs `orca status --json` and
   decodes it. `orcaChecks` and `ConfigureOrca` both call it. `checkOrca` loses its `missing`
   parameter and recognises a missing Orca by `errors.Is(statusErr, exec.ErrNotFound)`, so
   `orcaChecks` needs no `exec.LookPath`. Setup's JSON type-error
   diagnostics use the shared decoder's type names, including enclosing types. Output outside those
   diagnostics stays as it is.

5. **The specs and the decision record,** with the owner: apply the exact texts of
   `../research_notes/drafts/0190-spec-amendments.md`.

   - `specs/language-guides.md`: F26 reads versions of one major, and AC49's `<5` and `>=6` cases
     change; the list of the owner's decisions gains this one.
   - `docs/decisions/0009-guide-versions.md`: the row on npm's range grammar gives the new choice.
   - `specs/engine.md`: F12 and AC11 lose the removal of 0.1.0's files.

### Tests

6. Each behaviour keeps one test:

   - `internal/roles/versions_test.go`: `TestVersionRange` goes, with its order of pre-releases: the
     grammar it covers is gone. `TestDeclaredMajors` replaces it, one table over the values of step 1's
     table and these: `=5.1.0`, `v5.1.0`, `5.1.0+build.1`, `^0.2.3` (0), `^4 || >=5` (unreadable),
     `npm:zz@^5` (unreadable) and a major of 20 digits (unreadable). The row `^4 || ^6` expects 4 and 6.
     The malformed `5.`, `5./foo` and `5.2.0>=6` are rows too.
   - `TestGuideLoading`, AC49's table: `<5` becomes `>=4`, which expects no version page and the
     warning of a value koryph cannot read. `>=6` becomes `^6 || ^7`, which expects page 5 and one
     warning for majors 6 to 7; it keeps the only check of a warning over a run of majors. The text
     expected of the two role pages follows step 1.
   - `TestOrcaTypeNames` stays, with `doctor.orcaRuntime` and `doctor.launch` as the names it expects. It
     alone decodes a runtime file and an answer that are valid JSON of the wrong type.
   - `TestLockDiagnostic` expects `settings.Pin`, and its comment no longer speaks of a move.
   - `TestRoles`: the files of 0.1.0, the link, the loop over them and the subtests "entering writes no
     file and removes none but 0.1.0's", "entering keeps" and "entering removes" go with the removal
     they test. One subtest replaces them, "entering writes no file for a harness": with Claude Code
     configured, `c.state(".claude")` is the same before and after the entry. It sees ignored files,
     which `git status` does not.
   - `TestOrcaConfigure` gains one case for step 4's message: a status of `{"result":{"runtime":"x"}}` is
     refused, exit 3, with `json: cannot unmarshal string into Go struct field .result.runtime of type doctor.orcaStatus` as the reason Orca's runtime cannot be reached, and no request is sent. The rest
     of step 4 has its tests: `TestOrcaVersion` covers a missing Orca, a failed status, a stopped
     runtime and the single read.

## Expected size

Counted on a formatted sketch of steps 1 to 4, which was not compiled:

| Step                  | Added  | Removed | Net      |
| --------------------- | ------ | ------- | -------- |
| 1. Version ranges     | 24     | 261     | -237     |
| 2. Old type names     | 3      | 17      | -14      |
| 3. 0.1.0's role files | 0      | 46      | -46      |
| 4. Orca's status      | 20     | 28      | -8       |
| **Total**             | **47** | **352** | **-305** |

Tests shrink by about 130 lines. Docs and specs stay about the same length.

## Risks

- **A project that declares `>=4` gets no version page where it got two,** and a new warning from
  `koryph doctor`. One such field is enough: a library with `^5.0.0` in `devDependencies` and `>=4` in
  `peerDependencies` gets no page of that source, by F26's rule for a file with an unreadable field.
  Writing `^4 || ^5` brings the pages back. No wrong page loads without a warning.
- **A clone last entered with koryph 0.1.0 keeps up to six stale files** in `.claude/agents/`. Their
  owner deletes them by hand.
- **One more debug record.** With no `orca` on `PATH`, doctor's diagnostics record the attempt to run
  it, as setup's already do.
- **`specs/engine.md` may change on `main` meanwhile.** Step 5's texts are found by their words; a
  conflict is settled with the owner.
