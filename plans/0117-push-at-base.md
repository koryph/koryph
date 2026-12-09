---
issue: none
spec: specs/engine.md
status: approved
size: 43
files:
  - internal/engine/config.go
  - internal/engine/push.go
  - internal/engine/push_test.go
  - assets/docs/workflow.md
  - specs/engine.md
verify:
  - make lint
  - test "$(go test -count=1 -run '^TestPush(Delegate)?$' -v ./internal/engine | grep -cE -- '--- PASS:.TestPush(Delegate)?/.*(its_own_plan_adds|replaces_the_key_that_signed_it|later_plan_sets_autonomy.merge_to_owner|became_delegate_after_its_Base)')" = 4
  - go test -count=1 -run '^(TestPush.*|TestMerge.*|TestApprove|TestDelegate|TestPrePush|TestConfig|TestMainBranch)$' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0117: push checks each done commit at its Base:

The 0.3.0 readiness audit's third gating finding ([engine](../specs/engine.md) UC7, F8, F14,
F15, N8; fix cycle F18). `koryph merge` checks its done commit's signature against
`koryph.toml`, the trust lists and the plan as `main` has them at `Base:`, before the plan's
own change can count. The pre-push check (`requireRecord` in `push.go`) checks the same commit
against `main`'s tip. So a plan that changes what decides the signature is judged by its own
change:

| Range to push                                                                             | Today                                      | After   |
| ----------------------------------------------------------------------------------------- | ------------------------------------------ | ------- |
| A plan replaces the key of the approver who merges it                                     | refused, and `main` cannot be pushed again | pushed  |
| A delegate's done commit, then a plan an approver merges sets `autonomy.merge` to `owner` | refused, and `main` cannot be pushed again | pushed  |
| A hand-made done commit signed by a key its own plan adds to `trust/approvers`            | pushed                                     | refused |
| A hand-made delegate's done commit, then a plan sets `autonomy.merge` to `delegate`       | pushed                                     | refused |

The owner decided the rule: each done commit is checked against the trust lists and policy at
its `Base:` only. A key or a delegated step removed later leaves the records before it
pushable; the owner resets `main` before pushing to drop them.

This plan comes after 0115, which puts the strict unknown-key check in `loadConfig`
(`config.go`); its steps are written against `config.go` as 0115 leaves it.

```mermaid
flowchart LR
  B["Base: (checked: the parent of the plan's first commit)"] --> P["policy (no unknown-key check),<br/>trust/approvers, trust/delegates,<br/>plans/slug.md as main had them there"]
  P --> M[koryph merge signs the done commit]
  P --> H[pre-push: requireSigned of that done commit]
  T[main's tip] --> L["loadConfig, strict: autonomy.push,<br/>direct_on_main for commits outside a plan"]
```

## Steps

Write the tests first, run them before the fix and keep the failing output for the report.

1. **The tests** (`push_test.go`).

   - `TestPush`, after the subtest `a skill merged by a plan an approver signed pushes`, two
     cases, each on a plan whose `files:` is `trust/approvers`, approved with `r.approved`
     (`trusted := "size: 1000\nfiles:\n  - trust/approvers\nverify: []\n"`), with `approvers`
     the text of `main:trust/approvers` read once before the first:

     - Plan `vouch`: its branch appends `signer(t, "stranger@example.com", "stranger")` to
       `approvers` and commits (`r.commit`); `main` fast-forwards to it (`git merge --ff-only`);
       a done commit is made by hand as the subtest `a done commit signed by a key in neither list is refused` makes one (status `done`, signed with `keys/stranger`, `--no-verify`,
       `docs(plans): mark vouch done`, `Base: <main~1>`). Subtest
       `a done commit signed by a key its own plan adds to trust/approvers is refused`: the
       push fails with `refused plans/vouch.md: it was last changed by <done[:7]>, which is not signed`, in the `refusal` form.
     - `git reset --hard origin/main`, then plan `rotate`: its branch replaces
       `signer(t, "test@example.com", "key")` in `approvers` with
       `signer(t, "test@example.com", "stranger")`, commits, and `koryph merge` merges it with
       our approver's key (`merging("rotate", "CONFIRM="+<plan/rotate>[:12])`). Subtest
       `a done commit pushes after its plan replaces the key that signed it`:
       `r.ok(t, r.pushing(t)...)`. It is the last case of `TestPush`, as `key` no longer
       signs after it.

   - `TestPushDelegate`: the subtest `a delegate's done commit is refused once autonomy.merge on main is owner` is removed: it sets `owner` with a direct commit to `koryph.toml`, which push
     refuses for that commit whatever this plan does, and the owner's rule reverses the
     behaviour it named. In its place:

     - After the delegate merges `o` (as today), plan `owner`, approved with
       `files:` `koryph.toml` and `plans/o.md`, sets `koryph.toml` to `merge = "owner"`,
       `push = "delegate"` on its branch and, in the same commit, replaces `  - Makefile` with
       `  - trust/approvers` in `plans/o.md`, so `o`'s plan at the tip reaches a protected path
       and only `o`'s plan at its `Base:` lets the delegate count (a one-line comment says so).
       It is merged with `merging("owner")`. Subtest
       `a delegate's done commit pushes after a later plan sets autonomy.merge to owner`:
       `r.ok(t, "koryph", "push")`.
     - `r.building(t, "late")`, `main` fast-forwards to `plan/late`, and a done commit is made by
       hand signed with `keys/delegate` (`docs(plans): mark late done`, `Base: <main~1>`); then
       plan `back` (`policy := "size: 1000\nfiles:\n  - koryph.toml\nverify: []\n"`) sets
       `merge = "delegate"`, `push = "delegate"` and is merged with
       `merging("back", "CONFIRM="+<plan/back>[:12])`. Subtest
       `a delegate's done commit is refused when autonomy.merge became delegate after its Base`:
       `koryph push` fails with `refused plans/late.md: it was last changed by <late's done[:7]>, which is not signed`, in the `refusal` form.
     - The subtest `and is refused without CONFIRM while the setting is owner` stays as it is.

   Before the fix, `vouch` is allowed ("was allowed"), `rotate` and `o` are refused at the
   pre-push hook, and `late`'s push is refused at `o`'s record, which is still in the range,
   instead of its own (with `o`'s files left as they were, `late` too is allowed).

2. **The policy at a commit** (`config.go`).

   - `policy() (config, toml.MetaData)` holds what `loadConfig` does after it sets `mainID`,
     but for the unknown-key check: the defaults, `koryph.toml` read with `onMain` at `mainID`,
     decoded, and its parse, type, value and range checks. It returns the config and the
     decoding's metadata (`toml.MetaData{}` with no file). Without `main`, `mainID` is empty,
     `onMain` finds no file and `policy` returns the defaults, as today.
   - `loadConfig` keeps changing to the top and setting `mainID` (refusing a clone without
     `main` as today), calls `policy()`, then runs 0115's unknown-key check on that metadata
     and config, unchanged, and returns the config. A comment says why the check stays here:
     only `main`'s own policy is refused for a key koryph does not know, since a done commit's
     `Base:` keeps the keys the koryph of its merge ignored.
   - The `mainID` comment gains: the pre-push check sets it to a done commit's `Base:` while it
     checks that commit's signature.

3. **The fix** (`requireRecord` in `push.go`). In the done-commit case, `base` is computed
   before the `Base:` comparison (no longer scoped to the `if`). The signature check runs in a
   closure that restores `mainID` in a `defer`, so a stop inside it cannot leave the run
   reading `Base:`:

   ```go
   func() {
   	defer func(tip string) { mainID = tip }(mainID)
   	mainID = base
   	at, _ := policy()
   	requireSigned("merge", done, id, readPlan(done).Files, at, trailer("Oversize") != "")
   }()
   ```

   with one comment above it: as merge did, against the policy, trust lists and plan `main`
   had at `Base:`, so a plan that changes them neither strands its own record nor vouches for
   it. `requireSigned` and `readPlan` are unchanged; a `Base:` with no `trust/approvers` is
   refused by `requireSigned`, and one with no `trust/delegates` or no `koryph.toml` counts no
   delegate, as at the merge. The rest of `requireRecord` (commits outside a plan against
   `workflow.direct_on_main`) and `push` (`autonomy.push`, its listing) read the tip through
   `loadConfig`, as today.

4. **The rule** (`assets/docs/workflow.md`, the line after the autonomy list):

   > Each check reads `[autonomy]` and the trust lists as `main` has them when it runs,
   > `autonomy.push` included. Only the push's check of a done commit's signature reads them,
   > and the commit's plan, as `main` had them at its `Base:`, where its merge read them:
   > removing a key or a delegated step later leaves the records before it pushable, and the
   > owner resets `main` before pushing to drop them.

5. **The spec** (`specs/engine.md`).

   - UC7 1b: "A done commit in the range is signed by no approver or allowed delegate of the
     main branch at its `Base:`, where its merge checked it: refused. A key or a delegated step
     removed later leaves the records before it eligible; the owner resets the main branch
     before pushing to drop them."
   - AC4 ends "and a done commit no approver or allowed delegate of `main` at its `Base:`
     signed; a plan that replaces the key that signed its own done commit still pushes."

6. **Break the fix** and report the failing assertions, then restore it: remove the whole
   closure and call `requireSigned("merge", done, id, readPlan(done).Files, c, ...)` at the tip
   as before. All four new subtests fail as before the fix: `vouch` allowed, `rotate` and `o`
   refused, `late` refused at `o`'s record.

One test is removed, named in step 1 with its reason.

## Expected size

43 added product lines by koryph's count, measured from a sketch built on 0115's sketch and
tested in a throwaway clone: `config.go` +33 −25 and `push.go` +10 −2. Net +16. Most of
`config.go`'s count is moved code that git counts as added: the defaults and the decode move
into `policy` below the `main` lookup (about 20 lines), around the unchanged unknown-key block;
new are `policy`'s header, return values and comment, the call and the two comments (about
10). `push.go`: `base` out of the `if` 2, the closure 6, the comment 2. Before 0115 and the
restoration fix the sketch measured 24. Measured beside it: `0113-release-0.3.0-fixes`, three
fixes, 35 against `size: 35`, and `0101-release-fixes` 62 against `size: 42`. Tests are about
+84 −4 and not counted.

## Risks

- **A key removed later does not reach records before it**, by the owner's rule: the approver
  who merges the revoking plan merges it on top of those records, and to drop them the owner
  resets `main` before pushing.
- **An unknown key at `Base:` is not refused**: records merged by 0.3.0, which ignored a
  misspelt key, stay pushable after 0115; the key's value is read as 0.3.0 read it, the
  default.
- **`files:` overlap**: `config.go` with 0115 (before this plan) and `specs/engine.md` with the
  role-files plan; run them in sequence.
- **The verify count runs both tests whole** (about 30 s): their subtests share one
  repository's state, so a filtered run would skip the pushes the later cases depend on. It
  fails before the change because the four subtests fail or do not exist.
