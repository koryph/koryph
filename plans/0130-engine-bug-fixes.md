---
issue: kp-27d kp-bq4 kp-z9z
spec: specs/engine.md
status: approved
size: 59
files:
  - internal/engine/merge.go
  - internal/engine/approve.go
  - internal/engine/plan.go
  - internal/engine/push.go
  - internal/engine/run.go
  - internal/engine/merge_test.go
  - internal/engine/approve_test.go
  - internal/engine/push_test.go
  - internal/engine/review_test.go
  - internal/engine/setup_test.go
  - assets/docs/plans.md
  - docs/user/troubleshooting.md
  - docs/user/config.md
  - docs/user/install.md
  - specs/engine.md
  - specs/go-structure.md
verify:
  - make lint
  - test "$(go test -list '^TestPushFetch$' ./internal/engine | grep -c '^TestPushFetch$')" = 1
  - go test -count=1 -run '^(TestApprove|TestMerge|TestPushFetch|TestReview|TestSetup)$' -v ./internal/engine
  - grep -qE '^- \[x\] AC29[:]' specs/engine.md && grep -qE '1d\. The plan.s `verify[:]`' specs/engine.md && grep -qE '1g\. The plan already has `status[:] done`' specs/engine.md && grep -qE '1c\. `origin` cannot be fetched' specs/engine.md && tr -s '\n' ' ' <specs/go-structure.md | grep -qF 'is refused by `koryph approve`' && tr -s '\n' ' ' <specs/go-structure.md | grep -qF 'except the standard error of `koryph push`' && ! tr -s '\n' ' ' <specs/go-structure.md | grep -qF 'passes every read of the plan' && tr -s '\n' ' ' <assets/docs/plans.md | grep -qF 'quote one that holds' && grep -qE 'koryph enter[:] warning[:] ' docs/user/troubleshooting.md && ! grep -qF 'prints either and exits 0' docs/user/troubleshooting.md
  - make test
  - make remote T=test PLATFORM=x86_64-linux
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0130: approve refuses a verify: merge cannot run; merge and push say what happened; enter warns

Three refusals of the engine name the wrong cause or come too late, and `koryph enter` prints a
refusal while it exits 0. Each was reproduced on `6d872fc`, the first three by the tests of
step 5, and each excerpt below is what main printed there:

- **A rerun of `koryph merge` on a merged plan** names the wrong next step. `merge` looks for
  `plan/<slug>` (`merge.go:25`) before it reads the plan, and reads it through `approvedPlan`
  (`merge.go:35`, `plan.go:91-100`), which knows only "approved or not". With the branch deleted
  by the merge (`merge.go:104-108`) it says
  `refused the merge: there is no branch plan/c. Next: name an existing plan branch (owner)`;
  with the branch checked out in a worktree, which the merge leaves (`merge.go:106-111`), it says
  `refused work on plan/h: plans/h.md on main has status 'done', not 'approved'. Next: koryph approve h (owner)`.
- **`koryph push` against an origin that rejects the key** says `origin cannot be reached. Next: check the network and origin's URL` (`push.go:27-29`). `git()` captures git's
  standard error into the exit error and drops it (`run.go:52-62`, `exec.Cmd.Output`), so
  neither ssh's `Permission denied (publickey).` nor git's own line reaches the person, and koryph
  guesses the network. A missing repository at origin's URL gets the same line.
- **`koryph approve` signs a plan whose `verify:` merge refuses.** `approve` checks the status,
  the size and the status line (`approve.go:156-178`) and never `verify:`; `plan.Verify` is
  `any` (`plan.go:35`). An unquoted entry holding `: `, such as
  `- grep -q 'AC17: recorded run' f`, decodes as a mapping; so does nothing else reject it until
  `rebaseAndVerify` (`merge.go:155-164`) refuses `verify: ... is not a list of commands` when the
  branch is behind, after the work is done. Approve signed a mapping entry, a single string, a
  number and an absent `verify:` alike.
- **`koryph enter` prints a refusal and exits 0.** A clone checked out detached with no `main`
  prints
  `koryph enter: refused to read koryph.toml: there is no branch main to read it from. Next: create it from origin's (git branch main origin/main) (you)`
  and exits 0, so a `verify:` chaining `koryph enter &&` goes on as if nothing was refused. The
  refusal comes from `loadConfig` (`config.go:118`), which enter calls only to remove 0.1.0's
  sub-agent files; `.koryph/` was already written. The status is dropped on purpose
  (`approve.go:91-93`; `setup.go:126`, "Command ignores its status so the shell never fails").

```mermaid
flowchart TD
  A["koryph approve"] --> V{"verify: a list,<br/>each entry a string?"}
  V -- no --> RA["refused: write a list of strings"]
  V -- yes --> S["signed approval"]
  M["koryph merge"] --> B{"plan/slug exists?"}
  B -- no --> N{"plans/slug.md on main<br/>with status: done?"}
  N -- no --> RN["refused: no branch, as today"]
  N -- yes --> RM
  B -- yes --> AP{"approvedPlan:<br/>status done?"}
  AP -- yes --> RM["refused: already merged;<br/>Next: koryph push, if origin lacks it"]
  AP -- no --> C["the checks of today"]
  P["koryph push"] --> F{"git fetch origin,<br/>its stderr shown"}
  F -- fails --> RP["refused below git's output"]
  F -- succeeds --> R["check the range, as today"]
  E["koryph enter"] --> ES{"a stop?"}
  ES -- yes --> W["koryph enter: warning: ...,<br/>exit 0"]
  ES -- no --> E0["exit 0, as today"]
```

## Steps

0. **Tests first** (step 5 says what they hold): write them before any other change, run
   `go test -count=1 -run '^(TestApprove|TestMerge|TestPushFetch|TestSetup)$' -v ./internal/engine`
   against main's code, and keep its output for the report. It must show these subtests
   failing: `TestApprove/make approve refuses a verify: that is not a list of strings, and main is unchanged` (`was allowed` four times), `TestMerge/merging a done plan again says it is merged, with its branch deleted or checked out` (the two messages above), and both
   `TestPushFetch` subtests (`origin cannot be reached`), and the three `TestSetup` subtests of
   step 8 (`refused the entry` twice, then `koryph enter: koryph.toml on main does not parse`). After steps 1 to 4 and 8 the same command passes; keep that
   output too.

1. **The shape, in one place**, `plan.go`: after the `plan` type, a method

   ```go
   // listed reports whether verify: is a list of commands, each one string.
   func (p plan) listed() bool {
   	commands, isList := p.Verify.([]any)
   	return isList && !slices.ContainsFunc(commands, func(c any) bool { _, isString := c.(string); return !isString })
   }
   ```

   This is `rebaseAndVerify`'s condition today, unchanged. The `Verify` field's comment becomes
   `checked to be a list of commands at approval and when they run`.

2. **Approve refuses it** (UC4 1d, AC29), `approve.go`, in `approve`, after the size refusal and
   before `signingKey`, so nothing is signed:

   ```go
   // merge runs verify: only as such a list, so a plan approved with another shape is refused after the work.
   if !p.listed() {
   	refuse(
   		"the approval",
   		file+"'s verify: is not a list of commands, each one string",
   		"write it as a list of strings (verify: [] for none), quoting an entry that holds ': ', "+
   			"and commit it on "+mainBranch(),
   		"owner",
   	)
   }
   ```

   An absent `verify:` is refused too, as merge refuses it; `verify: []` passes, as in merge.

3. **Merge uses it, and answers a rerun** (UC6 1g, AC29), each path reading the plan once:

   - `plan.go`, `planOnMain`: everything after its missing-file refusal moves into a new
     `parsePlan(slug, text string, strict bool) plan`, comment
     `// parsePlan reads text as plans/<slug>.md on main, as planOnMain does.`; `planOnMain`
     ends `return parsePlan(slug, text, strict)`. Its refusals and messages are unchanged.

   - `plan.go`, before `approvedPlan`, the refusal both paths give:

     ```go
     func refuseMerged(slug string) {
     	refuse(
     		"work on plan/"+slug,
     		fmt.Sprintf("plans/%s.md on %s has status: done, so it is already merged", slug, mainBranch()),
     		"koryph push, if origin lacks it; further work takes a new plan",
     		"owner",
     	)
     }
     ```

   - `plan.go`, `approvedPlan`: before its `p.Status != "approved"` refusal,
     `if p.Status == "done" { refuseMerged(slug) }`. This answers a merge whose branch is still
     there (checked out in a worktree): it reaches `approvedPlan` (`merge.go:35`) as today, which
     today names `koryph approve` as the next step.

   - `merge.go`, `merge`: in the `rev-parse` refusal's block, before the refusal,

     ```go
     // A merge deletes the branch, so a merged plan says so; any other plan, or none, has no branch.
     if text, planned := onMain("plans/" + slug + ".md"); planned && parsePlan(slug, text, false).Status == "done" {
     	refuseMerged(slug)
     }
     ```

     Only a `done` plan changes the refusal; a plan with any other status, or none (a mistyped
     slug), keeps `there is no branch plan/<slug>`, as on main. A merge whose branch exists
     reads the plan once, at `merge.go:35`, as today.

   - `rebaseAndVerify`: its first two lines become `if !p.listed() {`; after the refusal's
     closing brace, `commands := p.Verify.([]any)`. The refusal's text stays: it is now reached
     only by a plan approved before step 2.

4. **Push shows git's words** (UC7 1c, AC29), `push.go`, in `push`: the `git("fetch", ...)`
   call and its refusal become

   ```go
   // git's own output tells an unreachable origin from a rejected key.
   fetch := exec.Command("git", "fetch", "--quiet", "origin")
   fetch.Stderr = os.Stderr
   if err := fetch.Run(); err != nil {
   	refuse("the push", "git fetch origin did not succeed (output above)", "fix what it reports, then koryph push again",
   		"owner")
   }
   ```

   The same form as the push's own failure (`push.go:50-54`). koryph does not classify the
   failure from git's text, which differs by transport, server and locale. Owner, 2026-12-11:
   git's output is enough.

5. **Tests**, on the `newRepo` rig, written in step 0:

   - `approve_test.go`, `TestApprove`, after the size subtest: four drafts committed with
     `--no-verify`, each `status: draft`, `size: 1`, `files: [docs/user/*]` and one shape:
     `mapping` (`verify:` with the unquoted entry `- grep -q 'AC17: recorded run' f`), `scalar`
     (`verify: make test`), `number` (`- 1`), `absent` (no key); and `quoted`, the mapping's
     entry in double quotes. Subtest
     `make approve refuses a verify: that is not a list of strings, and main is unchanged`:
     each of the four fails matching `plans/<slug>\.md's verify: is not a list of commands` in
     the `refusal` form, and main's id is unchanged. Subtest
     `a quoted entry holding ': ' is one command`: `quoted` approves.

   - `merge_test.go`, `TestMerge`:

     - The setup of `a verify: that is not a list of commands is refused` no longer goes
       through `r.approved` (step 2 refuses it): it commits `plans/e.md` as a draft, then the
       same front matter with `status: approved` in a commit signed with `keys/key` (`-c gpg.format=ssh -c user.signingkey=...`, `-S`, `--no-verify`), subject
       `docs(plans): approve e`, with a one-line comment that this is an approval made before
       approve checked `verify:`. The subtest itself is unchanged.
     - After `it stays where it was, and the merge says how to remove it`: subtest
       `merging a done plan again says it is merged, with its branch deleted or checked out`:
       for `c` (merged earlier, branch deleted) and `h` (merged with its branch checked out in
       a worktree), `merging(slug, "CONFIRM=x")` fails with the whole output
       `^koryph merge: refused work on plan/<slug>: plans/<slug>\.md on main has status: done, so it is already merged\. Next: koryph push, if origin lacks it; further work takes a new plan \(owner\)\n$`;
       before it, `plans/q.md` is committed on main with `--no-verify` as a draft
       (`status: draft`, `size: 1`, `files: [docs/user/*]`, `verify: []`) with no branch;
       `merging(slug, "CONFIRM=x")` for `q` (a draft) and `typo` (neither plan nor branch)
       fails matching `^koryph merge: refused the merge: there is no branch plan/<slug>\.`;
       main's id is unchanged.

   - `push_test.go`, new `TestPushFetch`: `newRepo`, `core.hooksPath` unset, `koryph setup`,
     `origin` set to `ssh://git@origin.invalid/p.git`.

     - `an origin that rejects the key is refused with git's own output`: with
       `GIT_SSH_COMMAND=echo 'Permission denied (publickey).' >&2; exit 255 #` (the `#` drops
       the arguments git appends; no ssh, no network), `koryph push` fails matching
       `(?s)Permission denied \(publickey\)\..*\nkoryph push: refused the push: git fetch origin did not succeed \(output above\)`
       in the `refusal` form. The pattern is split across two string literals for `lint.width`.
     - `an origin that does not exist is refused with git's own output`: `origin` set to a
       missing path under the repository; the output matches
       `(?s)does not appear to be a git repository.*git fetch origin did not succeed`.

   - `review_test.go`, `TestReview`: its draft `plan` has no `verify:`, which step 2 refuses
     (the trial's whole-package run failed there); it gains `verify: []\n` after `size: 10\n`,
     before `files:`, so the branch's later edit that appends `  - Makefile` to `files:` is
     unchanged. Nothing it asserts changes.

   In the trial each of these mutations failed a row, and the unmutated code passed:

   - deleting step 2's refusal, and `listed` returning `isList` alone (each fails the approve
     subtest);
   - deleting `approvedPlan`'s `done` refusal (`h`), deleting the `onMain` block in `merge`
     (`c`), dropping its `Status == "done"` condition (`q`), and calling `approvedPlan` there in
     place of `refuseMerged` (`q`, `approvedPlan`'s draft refusal): each fails the rerun
     subtest;
   - dropping `fetch.Stderr = os.Stderr` (both `TestPushFetch` subtests).

   No test is removed. Every other test passes unchanged: the remaining approval fixtures supply
   a valid list of strings. `TestDoctor`, which runs `approvedPlan` through doctor's `plan`
   check, passes unchanged.

6. **The plan format**, `assets/docs/plans.md`: after "`size:` follows
   [refinement](review.md#refinement).", add: "Each `verify:` entry is one string: quote one
   that holds `: `, which YAML reads as a mapping; `verify: []` lists none. `koryph approve` refuses any
   other shape."

7. **Specs**:

   - `specs/engine.md`:
     - UC4: criteria add AC29; new extension: "1d. The plan's `verify:` is absent or is not a
       list of commands, each one string (an unquoted entry holding `: ` reads as a mapping):
       refused before anything is signed."
     - UC6: criteria add AC29; new extension: "1g. The plan already has `status: done`:
       refused, saying it is merged, whether its branch was deleted or is checked out."
     - UC7: criteria add AC29; new extension: "1c. `origin` cannot be fetched: refused below
       git's own output, which tells an unreachable origin from a rejected key."
     - New **AC29**, ticked, after AC28, written `- [x] AC29: ...`: `koryph approve` refuses a
       plan whose `verify:` is absent, a single string or a list holding an entry that is not a
       string, with the main branch unchanged, and approves one whose entry holding `: ` is
       quoted; `koryph merge` of a plan with `status: done` is refused saying it is merged, with
       its branch deleted or checked out, while a slug with neither plan nor branch still gets
       the missing-branch refusal, as does a draft plan with no branch; and a `koryph push` whose fetch of `origin` fails
       shows git's output above its refusal.
   - `specs/go-structure.md` (planned; it states today's behaviour, which steps 2 and 4 change):
     - F10's last sentence becomes: "The same input is accepted and refused as today, at the
       same moment: a `verify:` that is not a list of commands is refused by `koryph approve`
       and, for a plan approved before that check, when a stale branch is re-verified."
     - F9's last sentence becomes: "Today a captured `git` child's failure gives the subcommand
       and the status alone; `koryph push`'s fetch of `origin` streams git's standard error to
       the person." AC10 is unchanged.
     - F20's captured item becomes: "captured, where koryph reads the output itself: `git`'s,
       except the standard error of `koryph push`'s fetch of `origin`, which is inherited;".
     - AC11 becomes: "a plan whose `verify:` is not a list of commands is refused by
       `koryph approve` with today's message; one approved before that check is shown by
       `koryph review` and merged while its branch is on the main branch's tip; with the branch
       behind, the merge is refused with today's message and the main branch is unchanged."

8. **Enter warns** (kp-z9z). Owner, 2026-12-11: keep enter's exit 0 and print its stops as a
   warning, not `refused`.

   - `run.go`, `run`: enter's stops are printed through `run`'s `stop` case, and an unexpected
     panic through its `default` case (`Command` runs `run(name, enter)` and returns 0). Both
     print one prefix, set before the `defer`:

     ```go
     // The shell hook runs enter, whose status Command drops, so every stop there is a warning.
     prefix := "koryph " + command + ": "
     if command == "enter" {
     	prefix += "warning: "
     }
     ```

     The `stop` case becomes

     ```go
     case stop:
     	msg := r.msg
     	// A warning names no refusal, so it loses the "refused <what>: ".
     	if command == "enter" && r.status == refused {
     		_, msg, _ = strings.Cut(msg, ": ")
     	}
     	fmt.Fprintf(os.Stderr, "%s%s\n", prefix, msg)
     	status = r.status
     ```

     and the `default` case's `"koryph %s: stopped unexpectedly (%v). Next: koryph doctor\n", command, r`
     becomes `"%sstopped unexpectedly (%v). Next: koryph doctor\n", prefix, r`; `status = failed`
     stays. `strings` is imported. Every other command prints and exits as today. The no-main
     case then prints
     `koryph enter: warning: there is no branch main to read it from. Next: create it from origin's (git branch main origin/main) (you)`
     and exits 0; a failure prints `koryph enter: warning: ` and its whole message. No refusal
     enter reaches (`the entry`, `to read koryph.toml`, `to use koryph.toml`) holds `: ` in its
     `<what>`.

   - `setup_test.go`: after `notEnabled`,
     `// warning is a stop of koryph enter, which exits 0.` and
     `` var warning = regexp.MustCompile(`(?m)^koryph enter: warning: [^:]+\. Next: .+ \((owner|you)\)$`) ``;
     the two subtests `enter refuses to replace a .koryph/ that holds tracked files ...` match
     `warning` in place of `refusal`. `[^:]+` fails a line that keeps `refused <what>: `. Before
     `enter does nothing outside a repository`: a fresh `clone(t, "main")` with
     `c.onMain("koryph.toml", "[\n")` (it does not parse; `policy` fails, `config.go:161`) and
     subtest `enter warns of a failure and exits 0`: `c.ok(t, "koryph", "enter")` returns exactly
     `koryph enter: warning: koryph.toml on main does not parse. Next: koryph doctor\n`.

   - `docs/user/troubleshooting.md`: "`koryph enter` prints either and exits 0" becomes
     "`koryph enter` prints either as a warning, adding `koryph enter: warning: ` and omitting a
     refusal's `refused <what>: `, and exits 0".

   - `docs/user/config.md`: "`koryph enter` still writes `.koryph/` and exits 0" becomes
     "`koryph enter` still writes `.koryph/`, warns and exits 0".

   - `docs/user/install.md`, [entering the dev shell](install.md#entering-the-dev-shell): "A
     refusal is printed and ends entry." becomes "A refusal is printed as a warning and ends
     entry."

   - No spec states enter's refusal form; `specs/go-structure.md` F16's "`enter` always 0"
     stands.

   In the trial, discarding `strings.Cut`'s result failed both refusal subtests; dropping both
   `command == "enter"` checks failed all three; adding `warning: ` for refusals alone failed
   `enter warns of a failure and exits 0`.

## Expected size

59 added product lines, measured: the change was written in a throwaway clone of `1c0e6d1`,
formatted by `koryph fmt`, passed `make lint` and the whole `internal/engine` package
(`go test -count=1 ./internal/engine`, 216 s); step 0's command failed the four subtests of
steps 2 to 4 against `6d872fc`'s product code and the three `TestSetup` subtests against
`1c0e6d1`'s, and passed with the change; each mutation of steps 5 and 8 failed its row.
`plan.go` +24 −1 (`listed` 5, a blank, the field's comment; `parsePlan`'s split 5;
`refuseMerged` 9 with its blank; the `done` check 3), `merge.go` +6 −2 (the `onMain` block and
its comment 4, `listed` in `rebaseAndVerify` 1 −2, `commands :=` 1), `push.go` +6 −2,
`approve.go` +10 (the formatter puts each argument of a refusal on its line), `run.go` +13 −2
(the import 1, the prefix and its comment 5, the `stop` case 7 −1, `default` 0 −1).
Comparable: [0115](../plans/0115-engine-guards.md) (`size: 30`) fixed four engine guards, each
from a failing test.
Tests 86 lines; docs and specs about 20; neither counts.

## Risks

- **A plan with no `verify:` can no longer be approved.** Today one merges while its branch is
  on main's tip and is refused when behind; step 2 makes approve refuse it as merge does. On
  `main` only `plans/0000-orca-validation-spike.md` and `plans/0096-go-code-review-spike.md`
  lack `verify:`; both are `done` and have no `size:`, which approve already refuses. A future
  spike writes `verify: []`.
- **A plan approved before this change** keeps merge's late refusal, which stays for it; the
  owner re-approves it, as was done for 0124.
- **The push's next step names no cause.** git's lines above it do: for an ssh key, ssh's
  `Permission denied (publickey).` and git's `Could not read from remote repository`; a
  rejected passphrase is asked for and answered on the terminal by ssh, as before.
- **`approvedPlan` names `done` for every caller.** doctor's `plan` check and the commit hook
  on a merged plan's branch now say it is merged and that further work takes a new plan,
  instead of naming `koryph approve`.
- **A rerun of merge without a note or a key** gets that refusal first, as today; with the same
  arguments as the merge, it gets step 3's.
- **Enter's failures warn too.** A failure or unexpected stop (`Next: koryph doctor`) of enter
  is printed as a warning, as its refusals are; all still exit 0.
