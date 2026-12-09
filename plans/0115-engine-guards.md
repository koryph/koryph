---
issue: none
spec: specs/engine.md
status: approved
size: 30
files:
  - internal/engine/config.go
  - internal/engine/doctor.go
  - internal/engine/doctor_test.go
  - internal/engine/precommit_test.go
  - internal/engine/release_test.go
  - internal/engine/remote.go
  - internal/engine/remote_test.go
  - internal/engine/merge.go
  - internal/engine/merge_test.go
  - internal/engine/approve.go
  - internal/engine/approve_test.go
  - docs/user/config.md
  - specs/go-structure.md
verify:
  - make lint
  - test "$(go test -count=1 -run '^(TestApprove|TestRemote|TestMerge|TestMergeIndependence)$' -v ./internal/engine | grep -cE -- '--- PASS:.Test(Approve|Remote|Merge|MergeIndependence)/(approving_it_again|koryph_host_with_an_empty_name|the_placeholder_OVERSIZE|a_misspelt_key)')" = 4
  - go test -count=1 -run '^(TestApprove|TestDelegate|TestRemote|TestMerge|TestMergeIndependence|TestDoctor|TestHarness|TestRelease|TestRoles|TestRoleProject|TestConfig)$' ./internal/engine
  - make test
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0115: four engine guards from the 0.3.0 readiness audit

The readiness audit of 0.3.0 ([engine](../specs/engine.md) UC16) holds four findings in the
engine's guards. This plan is their fix cycle (F18): each fix changes what its finding names
and nothing else, and each starts from a test that fails without it. The audit's other
findings are not part of it.

| Finding | What is wrong today                                                                                                                                | What it breaks                                                                                     |
| ------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| 1       | An unknown key in `koryph.toml` on main, such as `review.independnce`, fails only `koryph doctor`; every other command keeps that key's default    | [engine](../specs/engine.md) F13, F15: a misspelt setting can lower the review level merge accepts |
| 2       | `koryph host "" on` matches an indented pool entry by its indent and rewrites its platform                                                         | [go-structure](../specs/go-structure.md) F16, the `host` row                                       |
| 3       | `OVERSIZE='<reason>'` passes the merge size cap with the placeholder as the owner's reason                                                         | [engine](../specs/engine.md) F17, AC22                                                             |
| 4       | `koryph approve` of a plan whose status on main is `approved` commits nothing, which git refuses, and reports a failure with a doctor hint, exit 4 | [engine](../specs/engine.md) UC4, N9                                                               |

```mermaid
flowchart LR
  T["koryph.toml on main"] --> L["loadConfig: parse, types,<br/>unknown keys, ranges"]
  L -->|refused, 3| C[every command that loads policy]
  L -->|the same refusal| D["doctor's config check: FAIL"]
  D -. "no second decode" .- T
```

## Steps

Write each finding's test first, run the four before any fix and keep the failing output for
the report.

1. **The tests.**

   - **Finding 1** (`TestMergeIndependence` in `merge_test.go`). After the subtest
     `a bad review.independence is refused naming the three`, commit
     `[review]\nindependnce = "harness"\n` as `koryph.toml` on main (`r.onMain`) and add the
     subtest `a misspelt key is refused by every command, not read as the default`:
     `koryph status` is refused (`r.fails`, form `refusal`) with
     `` `refused to use koryph\.toml: unknown key review\.independnce\.` ``. Before the fix
     `koryph status` exits 0.
   - **Finding 2** (`TestRemote` in `remote_test.go`). After the subtest
     `koryph host turns it back on`, write the pool as `hostsPool` plus the line
     `"  box-i x86_64-linux on 1\n"` and add the subtest
     `koryph host with an empty name is refused, and the pool is unchanged`:
     `koryph host "" on` (`r.try`) exits with status `refused` (3) and its output holds
     `the host name is empty`, and the pool's bytes are the ones written. Then write
     `hostsPool` back, so the later subtests read the pool they read today. Before the fix the
     command exits 0 and the line reads `  box-i on on 1`.
   - **Finding 3** (`TestMerge` in `merge_test.go`). After the subtest
     `a branch adding over twice the size is refused` and before `and nothing moved`, add the
     subtest `the placeholder OVERSIZE=<reason> is no reason`: the merge of `z` with
     `OVERSIZE=<reason>` is refused with
     `` `adds 5 lines of product code, over 2 times its size: 2` ``. Before the fix it passes
     the cap and is refused later for the note's missing `Over target:` line.
   - **Finding 4** (`TestApprove` in `approve_test.go`). After the subtest
     `only the status line changes, and an approver's approval is not marked delegated`,
     keep main's commit and add the subtest
     `approving it again is refused, and main is unchanged`: `approveAs("key", "t")` is
     refused with `` `plans/t\.md on main already has status: approved` `` and main is the
     kept commit. Before the fix it fails with `the signed commit setting plans/t.md to approved failed (exit status 1)`.

2. **Finding 1, the loader** (`loadConfig` in `config.go`). Keep the metadata `toml.Decode`
   returns. Right after the parse and type errors, move doctor's unknown-key block here as it
   is: each undecoded key outside `[instructions]` and each `[autonomy]` key other than
   `approve`, `merge` and `push` becomes `unknown key <key>`; sorted and joined with `, `,
   they are refused through `configRefuse`. Doctor's wording is kept, so its tests'
   expected lines hold.

3. **Finding 1, doctor** (`doctor.go`).

   - The `config` check loses its second decode: the `onMain("koryph.toml")` read, the
     `toml.Decode` into a throwaway `config` and the unknown-key block, and the file its
     `toml` import. The loader's refusal reaches the check as `loadErr`, which it already
     re-raises, so doctor prints `config: refused to use koryph.toml: unknown key ...` as
     today.
   - The `harness:claude` check's condition loses
     `slices.Contains([]string{"approve", "merge", "push"}, step)` and the comment line
     `Only the known steps: an unknown key such as autonomy.release lifts nothing.`: the
     loader now refuses any other step, so no other key reaches the check.

4. **Finding 1, the fixtures that hold an unknown key.** They now stop at the loader:

   - `TestConfig` (`precommit_test.go`, the `koryph.toml` committed before
     `direct_on_main on main lets the Makefile change on main`) drops `[commit]\ntypo = 1\n`.
     Without the change its three subtests up to `so does deleting it` are refused as
     `unknown key commit.typo`.

   The next two drop `release = "delegate"` and keep the other three steps delegated:

   - `TestRelease` (`release_test.go`, the commit `chore: delegate every step`). Without the
     change its subtests `a remote that refuses the tag ...` and
     `in a clone whose main branch is trunk ...` are refused as `unknown key autonomy.release`.
   - `TestHarness` (`doctor_test.go`, the subtest
     `doctor fails a project whose settings lack the release and setup deny rules even with every step delegated`).
     Its check that the output holds `unknown key autonomy.release` is removed: with the key
     refused the config would not load and nothing would be delegated, so the subtest would
     pass without testing what its name says. `TestDoctor`'s `an unknown key in koryph.toml on main` keeps covering an unknown `[autonomy]` step.

5. **Finding 1, the page** (`docs/user/config.md`, the paragraph above the key table). An
   unknown key joins what stops the command, the sentence that commands ignore it goes, and
   a paragraph says how to recover:

   > A missing main branch in a repository with commits, an unparseable file, an unknown key
   > or a value of the wrong type or outside its range stops every command that reads the
   > file and fails `koryph doctor`'s `config` check, naming each unknown key; keys under
   > `[instructions]` have [their own check](#project-instructions). `koryph enter` still
   > writes `.koryph/` and exits 0, and `koryph stats` gives every figure but the lines, which
   > hold the reason.
   >
   > The commit guard, `koryph approve` and `koryph merge` read the file from main too, so a
   > key a new koryph no longer reads is deleted through a plan before the upgrade. Once
   > upgraded, run that plan with the previous pin's koryph
   > (`nix shell github:koryph/koryph/<previous tag>#koryph`), which still reads the key, and
   > keep it first on `PATH` for the git hooks as well as for the commands.

   `enter`'s exit 0 and `stats`' partial report are today's behaviour for any refused
   `koryph.toml` and do not change.

6. **Finding 2** (`setHost` in `remote.go`). After the state check and before `places()`,
   an empty name is refused: `refuse("the pool change", "the host name is empty", "name a host that koryph hosts lists", "you")`, with the comment that an empty name matches any
   indented entry and would rewrite its platform. In `specs/go-structure.md` F16 the `host`
   row reads `An empty name, or a missing or empty state, is refused, 3, and the pool is unchanged; so is a name the pool does not list, 3; operands past the second are ignored`, the bullet `Fixed: an empty host name ...` and the change-table row `An empty host name is refused, 3 ...` go, and
   `Two calls change:` becomes one sentence for the remaining change. The refusal is then
   behaviour kept, a row of F16's table; when AC16's table test is built it carries this
   subtest's case, exit 3 and the pool unchanged.

7. **Finding 3** (`merge` in `merge.go`). After `oversize` is read, the placeholder
   `<reason>` empties it, with the comment that the placeholder pasted as it is states no
   reason, as for the note's lines (`stated`). The cap then refuses as without `OVERSIZE`,
   and no `Oversize:` trailer can carry the placeholder.

8. **Finding 4** (`approve` in `approve.go`). After `readPlan` and before the size check, a
   plan whose status on main is `approved` is refused, wrapped as `koryph fmt` leaves it:

   ```go
   if p.Status == "approved" {
   	refuse("the approval", file+" on "+mainBranch()+" already has status: approved",
   		"to change the plan, edit it with status: draft, commit it, then koryph approve "+slug, "owner")
   }
   ```

   The next step names a draft and a new approval only for a plan that changes, the rule of
   [plans](../.koryph/docs/plans.md) for changing scope; an unchanged plan needs nothing. The
   reason states the status line, not that the approval verifies: `approvedPlan` decides
   that, and its callers are doctor's plan check, the commit guard on a plan branch and
   `koryph merge`.

9. **Break each fix in turn**, after `koryph fmt` on every changed file, and report the failing assertion of each, then restore it:
   the loader's unknown-key block removed (`TestMergeIndependence`, the misspelt key, and
   `TestDoctor`'s unknown-key subtests); the empty-name refusal removed (`TestRemote`, the
   empty name: exit 0, not 3, and `  box-i on on 1` in the pool); the placeholder check removed
   (`TestMerge`, the placeholder: refused for `Over target:`, not the cap); the `approved`
   check removed (`TestApprove`, approving again: exit 4, `the signed commit ... failed`).

No test is removed. The assertion that doctor names `unknown key autonomy.release` in
`TestHarness` is removed (step 4), with its reason.

## Expected size

30 added product lines, counted from the formatted diff of a sketch built and tested in a
throwaway clone:
`config.go` +17 −1 (the moved block 16, the kept metadata 1), `approve.go` +4, `merge.go` +4,
`remote.go` +4, `doctor.go` +1 −23 (the second decode, the import and the harness guard).
Net +6. The audit gave about 12 moved for finding 1, 4 for finding 2, 2 for finding 3 and
none for finding 4. Measured beside it: `0113-release-0.3.0-fixes`, the 0.3.0 audit's three
code findings, landed 35 against `size: 35`; `0101-release-fixes` landed 62 against
`size: 42`. Tests are about +27 −7, docs and spec +6 −12; not counted.

## Risks

- **An unknown key now stops every command.** A project whose `koryph.toml` still holds a key
  a koryph release removed (`[[format]]`, the old `refinement.fix_share`) can no longer
  commit, approve or merge until the owner corrects the file on main, as a wrong-type value
  already does; before, only doctor failed. Both keys removed so far predate v0.1.0, so no
  released koryph wrote or read them. Step 5's page gives the recovery: delete the key
  before upgrading, or repair it through the previous pin.
- **The spec is silent on two contracts this plan sets.** [engine](../specs/engine.md) names
  unknown keys only as doctor's finding (F24, AC27, which still hold); the loader's refusal
  follows `docs/user/config.md` as step 5 rewrites it. UC4 has no extension for a plan
  already approved; N9 asks only that a rerun be safe, which today's exit 4 already is. The
  owner decided that every command refuses an unknown key (3); the audit and this plan's
  review ask approve to refuse a plan already approved (3).
- **Approving a `done` plan** is not refused: it still commits `status: approved` over the
  done record. Left for a later plan.
- **Verify command 2 counts passing subtests by name**: it counts 0 before the change, on
  main where the subtests do not exist and with them but without the fixes, and 4 after.
  Step 9 shows each assertion fails against the old code.
