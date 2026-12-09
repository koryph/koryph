---
issue: none
spec: specs/engine.md
status: approved
size: 28
files:
  - internal/engine/plan.go
  - internal/engine/doctor.go
  - internal/engine/doctor_test.go
  - internal/engine/precommit_test.go
  - internal/engine/roles_test.go
  - assets/AGENTS.md
  - assets/roles/planner.md
  - specs/engine.md
  - docs/user/install.md
  - docs/user/troubleshooting.md
verify:
  - make lint
  - o=$(mktemp) && go test -count=1 -run '^(TestDoctor|TestHarness|TestRoleLinks|TestScopeGuard)$' -v ./internal/engine >"$o"; s=$?; cat "$o"; grep -q -- '--- PASS. TestDoctor/an_author_in_neither_trust_list_is_told_to_set_user.email_or_be_added_through_a_plan' "$o" && grep -q -- '--- PASS. TestHarness/a_baseline_deny_rule_moved_to_ask_is_listed_above_the_counts' "$o" && grep -q -- '--- PASS. TestRoleLinks/the_planner_sizes_from_directories_it_may_read,_including_what_the_idiom_needs' "$o" && grep -q -- '--- PASS. TestScopeGuard/no_trust/approvers_on_main._work_is_refused,_naming_the_bootstrap' "$o" && test "$s" = 0
  - tr '\n' ' ' <docs/user/install.md | grep -qF 'To bootstrap a project, the owner commits its own files on `main` before the first `koryph setup`' && tr '\n' ' ' <docs/user/install.md | grep -qF 'never `koryph.toml` or `trust/`' && tr '\n' ' ' <docs/user/install.md | grep -qF 'an approval needs `trust/approvers` there'
  - tr '\n' ' ' <docs/user/troubleshooting.md | grep -qF 'prints one status line per check' && tr '\n' ' ' <docs/user/troubleshooting.md | grep -qF 'Above the `harness:claude` line it lists the missing rules the check still requires, one per line'
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0120: four findings from the adoption pilot

A fresh consuming project took koryph at `e0458b1` ([engine](../specs/engine.md) UC1, AC1). The run
held four findings; this plan fixes each and nothing else. Code fixes start from a test that fails
without them.

| Finding | What is wrong today                                                                                                                                                                                                                                                     | What it breaks                                                   |
| ------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| 1       | The install guide never says the project's files go on `main` before `koryph setup`; after it, `trust/` and `koryph.toml` take a plan, a plan takes an approval verified by `trust/approvers`, and the refusals for a missing trust list name a commit the hooks refuse | UC1 step 2, F3, F15: a new project cannot commit its trust lists |
| 2       | An author missing from the trust lists is told only to ask the owner to add them; the pilot's fix was the clone's `user.email`, set to a listed address                                                                                                                 | [project](../specs/project.md) N5: the next step                 |
| 3       | `harness:claude` joins every missing rule, each with its own prefix, on one line; a project without `.claude/settings.json` gets 60+ entries there                                                                                                                      | UC9 extension 1d, F15: the line cannot be read                   |
| 4       | Planner step 3 sends the planner to "comparable work" with no bound; the pilot's planner read other local projects                                                                                                                                                      | F10: a role's steps; the shared rules                            |

Checked on `e0458b1`. Finding 1: `koryph setup` installs the hooks without checking trust
(`setup.go`). Then `checkMain` (`precommit.go`) refuses any staged path outside
`workflow.direct_on_main` (by default `specs/*`, `plans/*` and `docs/*`) and
every protected path (`koryph.toml`, `trust/`, the skills paths; `plan.go`) whatever it lists;
`requireAuthor` refuses every commit while `main` holds neither trust list; `requireSigned` verifies
an approval against `trust/approvers` on `main`. So `AGENTS.md`, `CLAUDE.md`,
`.claude/settings.json`, `koryph.toml` and `trust/` go on `main` before the clone's hooks run; three
refusals today tell the owner to commit a trust list on `main` with no word of that order
(`requireSigned` and `requireAuthor` in `plan.go`, doctor's `trust` check). Finding 2: the hint
comes from `requireAuthor`, shared by the pre-commit hook and doctor's `trust` check, so both
change. Finding 3: `say` (`doctor.go`) folds a line break into `; ` so each check keeps one status
line; `checkPlan` already prints offending paths before its refusal (`listed above`), the pattern
step 3 follows. Finding 4 rests on the owner's decision of 2026-12-09, both texts as given; no spec
requirement covers it and none is added.

```mermaid
flowchart LR
  O["owned files committed on main"] --> S["koryph setup"]
  S --> H["hooks: direct_on_main only,<br/>author in trust lists"]
  H --> P["trust/, koryph.toml, the rest:<br/>approved plan"]
  P -->|"approval verified by"| T["trust/approvers on main"]
```

## Steps

Write the tests of step 1 first, run them before any fix and keep the failing output for the
report.

1. **The tests.**

   - **Finding 1** (`TestScopeGuard` in `precommit_test.go`). The subtest
     `no trust/approvers on main: work is refused` becomes
     `no trust/approvers on main: work is refused, naming the bootstrap` and matches
     `no trust/approvers on main, so no approval can be verified\. Next: the owner commits trust/approvers on main in a clone where koryph setup has not yet run \(owner\)`.

   - **Finding 2** (`TestDoctor` in `doctor_test.go`). The subtest `an author in neither trust list`
     becomes `an author in neither trust list is told to set user.email or be added through a plan`
     and matches the whole line:
     `trust: refused the commit: author nobody@example\.com is not in trust/approvers or trust/authors\. Next: set this clone's user\.email to an address trust/approvers or trust/authors lists, or add nobody@example\.com to trust/authors through a plan \(owner\)$`.

   - **Finding 3** (`TestHarness` in `doctor_test.go`). Drop `m`. Before the subtest
     `a baseline deny rule moved to ask`, add a helper with the comment
     `lacks runs doctor, which must list each rule above harness:claude's FAIL line, which gives the counts.`:

     ```go
     lacks := func(t *testing.T, counts string, rules ...string) {
     	out := c.broken(
     		t,
     		`harness:claude: \.claude/settings\.json lacks baseline rules listed above: `+counts+`\. Next: add the rules`,
     		env...,
     	)
     	if want := "\n      " + strings.Join(rules, "\n      ") + "\nFAIL  harness:claude: "; !strings.Contains(out, want) {
     		t.Errorf("doctor does not list %q above the FAIL line:\n%s", rules, out)
     	}
     }
     ```

     That subtest becomes `a baseline deny rule moved to ask is listed above the counts` and calls
     `lacks(t, "ask 0, deny 1", "deny Bash(git push)")`. The three subtests that matched `m` call
     `lacks` with the same rules in the same order, each as `deny Bash(...)`: `ask 0, deny 6` (push
     owner), `ask 0, deny 2` (push delegated), `ask 0, deny 6` (every step delegated).

   - **Finding 4** (`TestRoleLinks` in `roles_test.go`). The subtest
     `the planner and the refinement rules say a plan's size includes what the idiom needs` becomes
     `the planner sizes from directories it may read, including what the idiom needs`; its
     `roles/planner.md` entry becomes step 3's new text (step 5 below) and it gains an `AGENTS.md`
     entry, the new rule's text. The `docs/review.md` entry is unchanged.

2. **Finding 1, the refusals** (message text only). Each next step gains
   ` in a clone where koryph setup has not yet run`, its who still `owner`:
   `requireSigned` (`the owner commits trust/approvers on <main>`) and `requireAuthor`
   (`the owner commits the trust lists on <main>`) in `plan.go`, and doctor's `trust` check
   (`the owner commits <file> on <main>`) in `doctor.go`. Nothing else in those checks changes.

3. **Finding 2, the fix** (`requireAuthor` in `plan.go`). The next step becomes
   `"set this clone's user.email to an address trust/approvers or trust/authors lists, or add "+email+" to trust/authors through a plan"`,
   still `owner`: changing git config is the owner's under the shared rules.

4. **Finding 3, the fix** (the `harness:claude` check in `doctor.go`).

   - `waive` takes only `rule`, records a reasoned waiver as today and returns whether it found
     one; comment: `waive reports whether a waiver with a reason names rule, and records it.`
   - In the rule loop, an unwaived rule prints `"      " + kind + " " + rule` and counts in
     `missing := map[string]int{}`; comment above the print:
     `Above the check's line, one per line: a missing baseline can be dozens of rules.`
   - After the loop, when `missing` is not empty, `unwaived` gains
     `.claude/settings.json lacks baseline rules listed above: ask %d, deny %d`.
   - `disableSkillShellExecution` appends its message when `!waive(...)`, as before.

   The output for the second `lacks` case:

   ```text
   ok    harnesses: claude
         deny Bash(make setup *)
         deny Bash(make release)
   FAIL  harness:claude: .claude/settings.json lacks baseline rules listed above: ask 0, deny 2. Next: add the rules to .claude/settings.json, or ask the owner to waive them in koryph.toml with a reason (you)
   ```

   The `doctor` function's comment in `doctor.go` and UC9 main flow step 1 in `specs/engine.md` say
   `one status line` where they say `one line` today. `specs/engine.md` UC9 extension 1d ends
   `` `FAIL`, with the count of each kind; the missing rules the check still requires are listed above that line, one per line. ``
   `docs/user/troubleshooting.md`, under `## koryph doctor`: `prints one line per check` becomes
   `prints one status line per check`, and after `installation BROKEN: <n> findings`. comes
   `` Above the `harness:claude` line it lists the missing rules the check still requires, one per line, as `ask <rule>` or `deny <rule>`. ``

5. **Finding 4** (assets), the owner's texts.

   - `assets/roles/planner.md` step 3 becomes:

     ```markdown
     3. Argue `size:` from the measured lines of comparable work in this project; when it has none,
        measure comparable code in widely used public open-source projects in the project's language
        (many stars, an active community) and name them. Never measure another local directory unless
        the owner authorizes it or the plans reference it. Include the structure the language's idiom
        needs: packages, returned errors, help, diagnostics.
     ```

   - `assets/AGENTS.md`, under `## Hard rules`, after the `Stay inside the plan's component` rule;
     it states its own boundary:

     ```markdown
     - Read or write no local directory outside the project and its plan's worktrees unless the owner
       authorizes it or a plan references it; temporary directories and the files koryph and the dev
       shell's tools use themselves are not covered.
     ```

6. **Finding 1, the guide** (`docs/user/install.md`, first under `## Setup (owner, once per clone)`):

   ````markdown
   To bootstrap a project, the owner commits its own files on `main` before the first
   `koryph setup`, which installs the hooks without checking trust. Once the hooks run, `main` takes
   directly only what `workflow.direct_on_main` lists (`specs/*`, `plans/*` and `docs/*` by
   default), never `koryph.toml` or `trust/`; every commit needs its author in `trust/approvers` or
   `trust/authors` on `main`, and an approval needs `trust/approvers` there.

   ```mermaid
   flowchart LR
     O["owned files<br/>committed on main"] --> S[koryph setup]
     S --> L["later changes:<br/>direct_on_main or an approved plan"]
   ```
   ````

7. **Format** every changed file with `koryph fmt`.

8. **Break each code fix in turn**, keep the failing assertion's output for the report, then restore
   the file from the branch (`git checkout -- <file>`):

   - `internal/engine/doctor.go` as on main, whole (`git show main:internal/engine/doctor.go`),
     which restores the old reporting as a unit: the four `lacks` subtests of `TestHarness` fail.
   - In `plan.go`, `requireAuthor`'s old next step (`"ask the owner to add "+email+" to trust/authors through a plan"`):
     the renamed `TestDoctor` subtest fails.
   - In `plan.go`, `requireSigned`'s old next step (`"the owner commits trust/approvers on "+mainBranch()`):
     the renamed `TestScopeGuard` subtest fails.

No test is removed; the four `harness:claude` assertions are rewritten to the new output.

## How it is verified

| Command        | Asserts                                                                               | `main` | With the steps |
| -------------- | ------------------------------------------------------------------------------------- | ------ | -------------- |
| `make lint`    | regression: formatted, widths, docs index                                             | exit 0 | exit 0         |
| findings 1–4   | the four tests exit 0 and their four renamed subtests passed; prints the verbose log  | exit 1 | exit 0         |
| finding 1 docs | install guide states the bootstrap order, the protected paths and the approval's need | exit 1 | exit 0         |
| finding 3 docs | troubleshooting states one status line per check and the required missing rules       | exit 1 | exit 0         |
| `make test`    | regression: the suite                                                                 | exit 0 | exit 0         |
| `make remote`  | regression: the suite on `x86_64-linux` ([project](../specs/project.md) N1)           | exit 0 | exit 0         |

The planner's trial, in a throwaway clone of `e0458b1`: with step 1 alone, `TestDoctor` failed on
the old next step, four `TestHarness` subtests on the old line, `TestRoleLinks` on both texts and
`TestScopeGuard` on the old refusal; with every step, `koryph fmt` and `make lint` passed and the
three finding commands exited 0; on `e0458b1` each exited 1. Each break of step 8 failed as stated.
`make test` passed. `make remote` runs at implementation verify on the plan's commit.

## Expected size

28 added product lines, measured as `git diff --numstat` of the trial: `doctor.go` +24 −11 (the
`waive` signature, the count and the list, the summary, the `trust` next step, the function's
comment), `plan.go` +4 −3 (three next steps). Tests +58 −23 (`doctor_test.go` +41 −16,
`precommit_test.go` +8 −4, `roles_test.go` +9 −3); assets, docs and spec +25 −6; not counted. Beside it: `401692f` added the
waivers and the `disableSkillShellExecution` check as `doctor.go` +31 −10; 0119 changed one
refusal's condition as `remote.go` +2 −2.

## Risks

- **The rules print above the `FAIL` line**, before `runCheck` prints it, as `checkPlan` lists
  paths before its refusal; each check keeps one status line.
- **Only `deny` counts are tested nonzero**; `ask` rides the same code and shows `0` in each case.
- **The trust hint is `(owner)`**: an agent may not change git config; a human contributor sets
  their own clone's `user.email` as the hint says.
- **A clone without setup is the bootstrap path** the three refusals name; it is the owner's, as
  the install guide's setup section states. Only `requireSigned`'s message is tested; the other two
  are the same text in the same form.
- **`koryph approve` wraps a refusal from signing** in its own `sign with a key listed there`; the
  inner refusal, printed first, carries the bootstrap step. The wrapper is unchanged.
- **Left for later plans:** doctor does not check `CLAUDE.md`; the `skip` line of waived rules
  still joins them on one line.
