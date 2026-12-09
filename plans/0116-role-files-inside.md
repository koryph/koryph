---
issue: none
spec: specs/engine.md
status: approved
size: 14
files:
  - internal/engine/roles.go
  - internal/engine/roles_test.go
  - specs/engine.md
  - docs/user/config.md
verify:
  - make lint
  - go test -count=1 -run '^TestRoleProject$' -v ./internal/engine
  - go test -count=1 -run '^(TestRole.*|TestDoctor.*)$' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0116: a project page is read from inside the checkout

Gating finding 2 of the 0.3.0 readiness audit ([engine](../specs/engine.md) UC16): a page
`[instructions]` names passes the check when it is a tracked symbolic link, and the bytes of its
target, outside the checkout, reach the harness prompt. `projectPages`' reader `project` reads the
path with `os.ReadFile`, which follows every link, before it asks git whether the path is
tracked. F25 says each page is "a tracked file of the project, read as the checkout holds it";
this plan adds that what is read is a regular file inside the checkout, reached directly or
through relative links that stay inside. Go's `os.Root` refuses a link with an absolute target
even when it points inside, so no more is promised. This is the finding's fix cycle (F18): it changes the shared reader and nothing
else, so additions, replacements and a replacement role page's `Read first:` links are all
checked by it (F25, AC28).

```mermaid
flowchart LR
  E["an entry of [instructions]:<br/>all, a role, replace, a Read first: link"] --> G{git ls-files:<br/>the exact tracked path}
  G -->|no| W[wrong: not a tracked file the checkout reads]
  G -->|yes| S{Stat through the checkout's root:<br/>a regular file inside it}
  S -->|a link or a folder leading outside,<br/>anything but a regular file| W
  S -->|yes| R[ReadFile through the root]
  R -->|fails| W
  R -->|its text| T[kept, and joins the role]
```

## Steps

Write the tests first, run `TestRoleProject` before the fix and keep the failing output for the
report.

1. **The tests** (`TestRoleProject` in `roles_test.go`). After `untracked := ...` and before
   the table of bad entries, with the helpers of `skills_test.go`: make
   `c.link("../../../outside.md", "docs/dev/away.md")`, a link to the test's `../outside.md`
   outside the checkout, then `git add` it and commit with `--no-verify`, as `onMain` does.
   Commit `docs/ext/page.md` (`# Ext`) with `onMain`, write `../ext/page.md` (`# Outside`), and
   replace the folder in the checkout alone: `c.remove("docs/ext")`,
   `c.link("../../ext", "docs/ext")`. A comment says what the two fixtures are. Add three rows to
   the table, after the `lost` row, each with no listed row and nothing deleted, each refused
   with the existing reason `<entry> <page> is not a tracked file the checkout reads`:

   | Table                                              | Case                                      |
   | -------------------------------------------------- | ----------------------------------------- |
   | `all = ["docs/dev/away.md"]`                       | an addition linked outside                |
   | `replace = {"docs/plans.md" = "docs/dev/away.md"}` | a replacement linked outside              |
   | `all = ["docs/ext/page.md"]`                       | a tracked file in a folder linked outside |

   The table briefs `planner`, which reads `docs/plans.md` first, so each row's page would be in
   its text. Run `go test -count=1 -run '^TestRoleProject$' -v ./internal/engine` now: it exits
   1, and each of the three subtests fails: `koryph role` starts the stand-in, `koryph brief`
   prints `# Outside`, and doctor lists the entry as `ok`.

2. **The fix** (`projectPages` in `roles.go`). Before `project`, open the checkout's top, where
   `loadConfig` moved, with `os.OpenRoot(".")`; an error stops with
   `fail("cannot open the checkout: %v", err)`, and the root is closed when `projectPages`
   returns. A comment says pages are read through it so no link leads outside. `project` checks
   before it reads: the `git ls-files` match as today, then `top.Stat(p)` must succeed and report
   a regular file; only then `top.ReadFile(p)`, and the text is kept in `s.text` only when that
   read succeeds, its result the read's. Its comment names a tracked file read as a regular file
   inside the checkout. `Root.Stat` follows a relative link that stays in the root and refuses
   one, at the page or at a folder on its path, that leads outside or has an absolute target.

3. **The spec and the user guide.** F25's `Each page is a tracked file of the project, read as the checkout holds it.` gains `; what is read is a regular file inside the checkout, reached directly or through relative links that stay inside.` In `docs/user/config.md`, the project instructions list's first item opens
   `Each page is the exact path of one tracked file, never a pattern, that leads to a regular file inside the checkout, directly or through relative links that stay inside. It is read as the checkout holds it:`. AC28 stays
   ticked.

4. **Break the fix** and report the failing assertion, then restore it: `top.Stat` and
   `top.ReadFile` replaced by `os.Stat` and `os.ReadFile` fails all three rows, `# Outside` in
   each brief. That the checks come before the read is not visible to a refusal assertion; the
   reviewer checks it in the diff: no read of `p` before the `ls-files` match and the `Stat`.

No test is removed.

## Expected size

14 added product lines, measured from a sketch built and tested in a throwaway clone:
`roles.go` +14 −5 (the root, its error and its close 5, its comment 1, the checks before the
read 4, the read and keeping only a successful one 4; net +9). The audit gave about 12. Measured
beside it: the 0090 fix that checked a `Read first:` link names an installed Markdown page
landed +1 −1 in `roles.go`, and `0080`, a one-file fix with `size: 8`, landed +13 −7. Tests are
+13 and not counted.

## Evidence from the sketch

| Run of `go test -count=1 -run '^TestRoleProject$' -v ./internal/engine` | Exit | Result                                         |
| ----------------------------------------------------------------------- | ---- | ---------------------------------------------- |
| the new rows, the old reader                                            | 1    | the three rows fail, `# Outside` in each brief |
| the new rows, the fix                                                   | 0    | every subtest passes                           |
| the new rows, the fix read through `os.Stat` and `os.ReadFile`          | 1    | the three rows fail                            |

## Risks

- **A project that lists a tracked link leading outside the checkout, or one with an absolute
  target, today** fails doctor's `instructions` check after upgrading, and `koryph role` and `koryph brief` refuse until the
  page is a file in the project. The reason stays `is not a tracked file the checkout reads`.
- **Linux** may resolve rooted paths differently from macOS; the remote test run checks the
  three rows there.
