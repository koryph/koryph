---
issue: kp-3m7
spec: specs/engine.md
status: approved
size: 3
files:
  - specs/engine.md
  - assets/docs/rex.md
  - internal/engine/config.go
  - internal/engine/review_test.go
  - internal/engine/merge.go
  - internal/engine/merge_test.go
  - docs/user/config.md
  - assets/docs/workflow.md
  - assets/roles/supervisor.md
  - assets/roles/reviewer.md
  - assets/docs/review.md
  - docs/dev/security.md
  - assets/docs/orca.md
  - specs/orca.md
verify:
  - make lint
  - grep -qE '^- \[x\] AC1[:] a project whose flake' specs/engine.md && ! grep -qF 'the audit has not recorded the run' specs/engine.md && grep -qF '](../plans/0132-fresh-project-findings.md#result)' specs/engine.md && grep -qx '## Result' plans/0132-fresh-project-findings.md && ! grep -qE '[|] pending +[|]' plans/0132-fresh-project-findings.md
  - tr -s '\n' ' ' <assets/docs/rex.md | grep -qF 'trust each clone and each plan worktree first'
  - go test -count=1 -run '^(TestMerge|TestReview|TestMergeDelegate|TestMergeSize)$' -v ./internal/engine
  - grep -qE '^[|] `refinement[.]docs` +[|] `\["\*[.]md"\]` +[|]' docs/user/config.md && grep -qE '^[|] `refinement[.]uncounted`, `tests` +[|] none +[|]' docs/user/config.md && tr -s '\n' ' ' <specs/engine.md | grep -qF 'The effective refinement settings ([defaults](../docs/user/config.md#koryphtoml)) name the globs' && ! tr -s '\n' ' ' <specs/engine.md | grep -qF '`koryph.toml` names the globs'
  - tr -s '\n' ' ' <assets/docs/workflow.md | grep -qF 'tip (`git status` shows nothing), as a recorded job' && tr -s '\n' ' ' <assets/docs/review.md | grep -qF 'it is a pass only when its `status` is `0`' && tr -s '\n' ' ' <assets/roles/reviewer.md | grep -qF 'and the job records of the [verify output]'
  - tr -s '\n' ' ' <docs/dev/security.md | grep -qF 'sandbox may not keep it from a cockpit host' && tr -s '\n' ' ' <assets/roles/reviewer.md | grep -qF 'Read only the clone and the task; never run a cockpit host' && ! tr -s '\n' ' ' <assets/docs/orca.md | grep -qF 'sandbox cannot reach' && ! tr -s '\n' ' ' <specs/orca.md | grep -qF 'sandbox cannot reach'
  - tr -s '\n' ' ' <assets/docs/review.md | grep -qF 'the reviewer judges in its review whether each line over the cap is needed' && tr -s '\n' ' ' <assets/roles/supervisor.md | grep -qF 'the owner signs the done commit carrying the `OVERSIZE` reason' && ! tr -s '\n' ' ' <assets/docs/review.md | grep -qiF 'scope review' && ! tr -s '\n' ' ' <assets/roles/supervisor.md | grep -qiF 'scope review' && ! tr -s '\n' ' ' <specs/engine.md | grep -qiF 'scope review' && ! grep -qiF 'scope review' internal/engine/merge.go internal/engine/merge_test.go
  - make test
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0132: the fresh-project run ticks engine AC1; its findings

A throwaway project took koryph at `bdefcde` as a flake input and ran the whole loop: entry, setup
and doctor (the owner's half), then a spec and plan, `koryph approve`, an implementer started by
`koryph role` in Rex, verification, an independent review, `koryph merge` and `koryph push`. Every
element passed, including a second run of entry and setup that changed nothing ([Result](#result)). [Engine](../specs/engine.md) AC1 is open only because
no run was recorded in the repository; this plan records it and ticks AC1.

The run held eleven findings. Three were the run's own (a plan that called the README
documentation, a weak `verify:` line, a non-bare fixture origin) and
one was positive (push showed git's own refusal, plan 0130). The rest are koryph's, checked on
`bdefcde`:

| #   | Finding                                                                                              | Cause on `bdefcde`                                                                                                                                                                                                                                                                                                          | Here                                                       |
| --- | ---------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- |
| 1   | With no `koryph.toml`, a 9-line `README.md` counted as product: 13 lines against `size: 5`           | `policy` (`config.go:146-158`) sets no `Refinement.Docs`; `lines` (`review.go:152-173`) counts every path no glob matches as product; [config](../docs/user/config.md) lists the default as "none"                                                                                                                          | step 3                                                     |
| 2   | `koryph role reviewer <plan>` has no route for the supervisor's verify output; FAIL kind 1           | `task` (`roles.go:378-389`) composes the plan, spec, branch and worktree only; [review](../assets/docs/review.md#evidence-not-claims) says "read the verify output itself"; the run got it in through Codex's stdin                                                                                                         | step 4                                                     |
| 3   | The read-only Codex reviewer listed and captured panes of another Rex session, read home skill files | `role` starts Codex as `codex exec --sandbox read-only [--model m] <text>` with the whole environment (`roles.go:480-490`); koryph ships no Codex baseline (`assets/harness/` holds only `claude/`); [rex](../assets/docs/rex.md#limits): "Any process of the owner's user can read, type into, start and close every pane" | step 5                                                     |
| 4   | No role or command runs the scope review past `size_cap`                                             | [refinement](../assets/docs/review.md#refinement) requires "a planning-tier read ... at the project's review independence"; the reviewer role is `tier: standard`; the runner ran Codex by hand, without the user's planning-tier model                                                                                     | step 6                                                     |
| 5   | The implementer's first launch in the plan worktree stopped at the folder-trust question             | Claude Code asks per folder; the worktree is a folder it never opened. [rex](../assets/docs/rex.md)'s Start pitfall says "trust each clone first"                                                                                                                                                                           | not koryph's to fix: step 2 names worktrees in the pitfall |
| 6   | After its turn the implementer pane showed `koryph merge` as a ghost suggestion                      | Claude Code's prompt suggestion. [rex](../assets/docs/rex.md)'s Observe pitfall already says capture "shows ghost suggestions as typed"; the baseline denies `koryph merge` (`assets/harness/claude/settings.json:40-41`)                                                                                                   | not koryph's to fix; no change                             |
| 7   | "Approve rewrote a quoted `verify:` string unquoted"                                                 | Approve did not: `commitStatus` (`approve.go:232-236`) replaces only the `status:` line, and the approval commit's diff is that line; the draft commit already held the entry unquoted. `koryph fmt`'s `mdformat` drops quotes YAML does not need and keeps those an entry holding `: ` needs (scratch trial)               | not a defect; no change                                    |

## Steps

1. **AC1**, `specs/engine.md`: `- [ ] AC1:` becomes `- [x] AC1:`, and its last line,
   `Missing: the audit has not recorded the run in a fresh project; the release plan's record holds it.`,
   becomes `Recorded run: [0132's Result](../plans/0132-fresh-project-findings.md#result).`, the
   form `specs/orca.md` uses to cite 0123's Result. The criterion's text is unchanged.

2. **Trust per worktree**, `assets/docs/rex.md`, the Start row's pitfall: "The first launch in an
   untrusted clone stops at the folder-trust question; trust each clone first." becomes "The
   first launch in an untrusted folder stops at the folder-trust question; trust each clone and
   each plan worktree first." The rest of the cell is unchanged.

3. **Markdown is docs by default** (finding 1). `policy` in `internal/engine/config.go` sets
   `Refinement.Docs` to `["*.md"]` with the other defaults, as koryph's own `koryph.toml` sets it.
   `docs/user/config.md`: the `refinement.uncounted`, `tests`, `docs` row splits, and `docs` gets
   its own row, default `["*.md"]`: "Doc globs, as above; `*` matches across directories, so every
   Markdown file is a doc. A project whose product is Markdown sets `[]`". `specs/engine.md` F16:
   "`koryph.toml` names the globs" becomes "The effective refinement settings
   ([defaults](../docs/user/config.md#koryphtoml)) name the globs", the rest of the sentence
   unchanged. The tests that counted
   Markdown as product with no `refinement.docs` follow:

   - `TestMerge`, whose first merge is "a user with no settings file", pins the default: its
     trailers become `Product: 0`, `Docs: 2`, `Total: 7`. Its over-cap fixtures `z.md` and `y.md`
     become `z.txt` and `y.txt`, so they stay product and the size-cap and 2.28 cases still test
     what they name; the reason's trailers become `Total: 12`.
   - `TestReview` (no `koryph.toml`): the card's size line becomes 1 product line and docs +14,
     with a comment that Markdown is a doc without `koryph.toml`.
   - `TestMergeDelegate`: the trailers become `Product: 0`, `Docs: 1`, `Total: 10`.

4. **The verify output is koryph's job records** (finding 2). Docs only.

   - `assets/docs/workflow.md`, Verify, which owns the supervisor's act, becomes: "The supervisor
     runs every `verify:` command in the plan's worktree, clean at the branch's tip (`git status`
     shows nothing), as a recorded job,
     `koryph job "$name" "$line"`, each with its own name and `line` holding the entry's YAML
     value. For a compute host the job's line is the `koryph remote` command that runs it
     ([compute](compute.md))." `assets/roles/supervisor.md` step 2 ("run the plan's `verify:`
     commands yourself") and `assets/docs/orca.md` rule 01 (each run only as a job) stay as they
     are.
   - `assets/docs/review.md`, Evidence, not claims, which owns what the evidence is: "Read the
     verify output itself: for each `verify:` line, the record of the supervisor's
     [job](workflow.md), the directory `koryph/jobs/<name>/` in the one that
     `git rev-parse --git-common-dir` names. A record is that line's when its `line` is that line
     or the `koryph remote` command that runs it and its `commit` is the branch's tip; it is a
     pass only when its `status` is `0`." The plan worktree shares that directory with the clone; what a record holds
     stays on `docs/user/jobs.md`.
   - `assets/roles/reviewer.md`: the reading it may do becomes "`git diff`, `git log`, `git show`,
     and the job records of the [verify output](../docs/review.md#evidence-not-claims)".

5. **A read-only role and the cockpit host** (finding 3). Docs only.

   - `docs/dev/security.md` gets one known limit: "**A read-only role's sandbox may not keep it
     from a cockpit host's socket.** Codex's read-only sandbox let a reviewer list and capture Rex
     panes. The reviewer role's rule never to run a cockpit host's command
     ([reviewer](../../assets/roles/reviewer.md)) guides it; nothing enforces it."
   - `assets/roles/reviewer.md` gets, after its shell rule: "Read only the clone and the task;
     never run a cockpit host's command."
   - The sandbox stops being the reason the reviewer is no Orca worker: in `assets/docs/orca.md`,
     "because its read-only sandbox cannot reach Orca's command line" becomes "because it never
     runs a cockpit host's command ([reviewer](../roles/reviewer.md))"; `specs/orca.md` F13's
     first sentence becomes "The reviewer never runs a cockpit host's command, so it is never an
     Orca worker." F13's record of the 0123 run is unchanged.

6. **No separate scope review** (finding 4). Over `size_cap × S` the one reviewer judges in its
   review whether each line over the cap is needed, and the owner signs the done commit carrying
   the `OVERSIZE` reason. The engine enforces the reason and the signature, as now. No new role.

   - `assets/docs/review.md`, Refinement: the size-cap bullet becomes "Over `size_cap × S` product
     lines (default 2) the reviewer judges in its review whether each line over the cap is needed,
     and the owner signs the done commit carrying the `OVERSIZE=<reason>`. `koryph merge` refuses
     the change without the reason, and the done commit counts only when an approver's key signs
     it." The diagram's dotted edge leaves the review, not the implementation, for "the reviewer
     judges each line over the cap; the owner signs the done commit with OVERSIZE".
   - `assets/roles/supervisor.md` step 4: "stop for the scope review" becomes "the reviewer judges
     the lines over the cap and the owner signs the done commit carrying the `OVERSIZE` reason",
     the refinement link kept.
   - `specs/engine.md` F17 becomes **Over the cap**: "Over `refinement.size_cap` times the target
     (default 2) the reviewer judges in its review whether each line over the cap is needed, and
     the change merges only with the owner's reason and an approver's key, never a delegate's."
   - `internal/engine/merge.go`: the refusal's next step becomes "have the reviewer state whether
     each line over the cap is needed; merge with OVERSIZE=<reason> and an approver's key".
     `TestMergeSize` follows: its regex, the subtest's name (refused without `OVERSIZE`), and its
     reason `scope reviewed`, now `each line needed`.

7. `koryph fmt`. No other file changes.

## Expected size

3 product lines: step 3's one line in `policy` and step 6's two lines of the refusal, measured by
`git diff --numstat` in the trial (`config.go` +1 -1, `merge.go` +2 -2). Tests +14 -13; docs +44
-33.

A scratch clone of `bdefcde` held steps 1 to 7 uncommitted, so each record's `commit` is
`bdefcde`; the red run had `config.go` and `merge.go` put back as on `bdefcde`, the green run had
them as steps 3 and 6 write them. Both ran the focused line through `koryph job` built at `bdefcde`.

Red, `koryph/jobs/red-0132/` (`line` is verify's fourth entry, `status` `1`), excerpts:

```text
    merge_test.go:86: message:
        "docs(plans): mark c done\n\nround 1: fine\n\tindented[2J\nFix cycles: 0\n\nProduct: 2\nTests: 0\nDocs: 0\nSize: 1000\nTotal: 9\n..."
    --- FAIL: TestMerge/the_done_commit's_body_is_the_note_and_its_trailers_the_measured_numbers;_a_user_with_no_settings_file_merges_at_the_default_floor_and_the_record_says_session (0.01s)
    merge_test.go:320: trailers:
        Product: 5
        Tests: 0
        Docs: 0
        Size: 2
        Total: 17
    --- FAIL: TestMerge/the_reason_is_in_the_done_commit (0.01s)
    merge_test.go:399: trailers:
        Product: 1
        Tests: 0
        Docs: 0
        Size: 1000
        Total: 11
    --- FAIL: TestMergeDelegate/and_the_done_commit_carries_the_Delegated_trailer (0.01s)
    precommit_test.go:228: failed, but not with /(?m)refused the merge: plan/c adds 3 lines of product code, over 2 times its size: 1\. Next: have the reviewer state whether each line over the cap is needed; merge with OVERSIZE=<reason> and an approver's key \(owner\)$/:
        koryph merge: refused the merge: plan/c adds 3 lines of product code, over 2 times its size: 1. Next: have a planning-tier scope review read every product line against the plan and the spec; if still over, merge with OVERSIZE=<reason> and an approver's key (owner)
    --- FAIL: TestMergeSize/over_size_cap_times_size:_the_merge_is_refused_without_OVERSIZE (0.13s)
    review_test.go:21: no line matches /^size +1 product lines added, 0\.10x of the expected 10; tests \+0, docs \+14, removed -1; the tip holds 8 product lines$/:
        size     15 product lines added, 1.50x of the expected 10; tests +0, docs +0, removed -1; the tip holds 23 product lines
    --- FAIL: TestReview/the_card_shows_actual_against_expected_size (0.00s)
FAIL	github.com/koryph/koryph/internal/engine	39.930s
```

Green, `koryph/jobs/green-0132/` (same `line`, `status` `0`, no `--- FAIL` line):

```text
--- PASS: TestMerge (17.08s)
--- PASS: TestMergeDelegate (7.91s)
--- PASS: TestMergeSize (12.63s)
--- PASS: TestReview (2.17s)
PASS
ok  	github.com/koryph/koryph/internal/engine	40.199s
```

## Risks

- **AC1 is ticked from this plan's Result, not an audit's reading.** The old `Missing:` line named
  the audit; the reviewer of this plan and the owner's approval read the Result instead.
- **UC1's precondition names a release tag; the run took a commit** (`bdefcde`, after plan 0130).
  AC1's text asks only for a flake input, which the run used.
- **The default changes the count of a project with no `refinement.docs`.** Markdown it counted
  as product is now docs; a project whose product is Markdown sets `docs = []`. koryph's own
  `docs = ["*.md"]` now equals the default; it stays, `koryph.toml` being the owner's.
- **The over-cap judgement is the reviewer's, at its tier and the project's independence**, not a
  planning-tier read. The engine checks the `OVERSIZE` reason and the approver's signature on the
  done commit, not the judgement.

## Result

koryph: `bdefcdefc699b7c803c4491c4d3f2b7b4c38ec66`, the throwaway project's flake input (its
`flake.lock` names that rev); harnesses claude (implementer) and codex (reviewer), review
independence `harness`; autonomy default (approve, merge and push the owner's); no `koryph.toml`.

| Element                          | Result | Observed                                                                                                               |
| -------------------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------- |
| First entry writes `.koryph/`    | pass   | the owner's `koryph doctor` afterwards: every check ok, "installation OK: a refusal is policy, not breakage"           |
| `koryph setup` enables the hooks | pass   | `koryph doctor`: every check ok, `hooks` among them                                                                    |
| A second run changes nothing     | pass   | the owner ran the line below after the first run: setup printed "hooks already installed", then `unchanged`            |
| Role launch                      | pass   | `koryph role implementer hello` in a Rex pane; after the owner trusted the worktree, two commits with `Plan:` trailers |
| Verification                     | pass   | the plan's three `verify:` lines exit 0 in the worktree; `git diff --stat` shows only the plan's two files             |
| Independent review               | pass   | Codex read-only; PASS with 0 gating findings once given the verify output; scope review PASS for 13 lines on `size: 5` |
| Signed merge                     | pass   | the done commit signed by the owner, with `Product: 13`, `Size: 5`, `Independence: harness` and `Oversize:` trailers   |
| Push                             | pass   | origin's `main` at the done commit, after the coordinator detached the fixture origin's `HEAD`                         |

The owner's line for the second run, in the project after its first run. The shell hook runs
entry again; the line prints `unchanged` only when setup succeeds and the tree, `.koryph/`, the
hooks' contents and execute bits and `info/exclude` match before and after:

```sh
c=$(git rev-parse --git-common-dir); s() { git status --porcelain --ignored; find .koryph "$c/hooks" -type f -exec shasum {} +; find "$c/hooks" -type f -perm -u+x; shasum "$c/info/exclude"; }; a=$(s) && nix develop --command koryph setup && b=$(s) && [ "$a" = "$b" ] && echo unchanged
```
