---
issue: none
spec: specs/engine.md
status: approved
size: 6
files:
  - assets/harness/claude/settings.json
  - assets/docs/rex.md
  - assets/roles/steward.md
  - internal/cli/doctor_test.go
  - internal/cli/roles_test.go
  - docs/dev/security.md
  - docs/dev/architecture.md
  - docs/user/install.md
  - docs/user/config.md
  - flake.nix
  - flake.lock
  - .claude/settings.json
skills: []
verify:
  - make lint
  - |-
    o=$(go test -count=1 -v -timeout 30m ./...); s=$?; printf '%s\n' "$o"; [ "$s" -eq 0 ] || exit "$s"
    for name in \
      TestHarness/doctor_fails_a_project_whose_settings_lack_the_release,_setup_and_host_deny_rules_even_with_every_step_delegated \
      TestRoleLinks/Rex_ends_a_handed_text_by_a_line_the_text_does_not_hold \
      TestRoleLinks/a_supervisor_in_Rex_ends_its_report_by_a_line_the_report_does_not_hold \
      TestRoleLinks/a_supervisor_in_Rex_runs_its_reviewer_as_a_recorded_job \
      TestRoleLinks/the_steward_starts_no_supervisor_without_the_hooks \
      TestRoleLinks/the_steward_starts_a_planner_for_a_plan_changed_or_dropped \
      TestBudget
    do printf '%s\n' "$o" | grep -F -e "--- PASS: $name (" >/dev/null || { echo "not passed: $name"; exit 1; }; done
  - |-
    v=$(python3 -c 'import json
    n = json.load(open("flake.lock"))["nodes"]
    k = [m for m in n.values() if m.get("original", {}).get("repo") == "koryph"]
    assert k == [n[n["root"]["inputs"]["release"]]] and k[0]["inputs"]["release"] == [], k
    print(k[0]["original"]["ref"].removeprefix("v"))') || exit 1
    nix develop --command koryph version | grep -Fx "koryph $v"
  - test "$(grep -cE '"Bash\(koryph host( \*)?\)"' .claude/settings.json)" -eq 2
  - make site-build
  - nix develop --command koryph doctor && git diff --exit-code -- flake.lock
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0211: follow-ups before the 1.2.0 release

Seven small gaps found while 1.1.0 and the recorded runs were worked through. Each is closed by a rule, a sentence or
one line of Nix; no Go code changes but tests. Checked against `main` at `8bb2a7a` and the branch of
[0209](0209-release-1.2.0.md) at `36ca242`.

| #   | Found                                                                                                                                                                           | Remedy                                               | Serves                 |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- | ---------------------- |
| 1   | An agent may run `koryph host NAME on` or `off` and `make host`, though changing the host pool is the owner's; the baseline denies only naming the pool's file                  | four deny rules                                      | engine F15, AC20       |
| 2   | A brief that holds a line `TASK` ends the Rex here-document early, and the shell runs the rest of the brief as commands; a report that holds a line `REPORT` does the same      | another word in both places                          | onboarding F5          |
| 3   | The steward starts a supervisor in a clone without koryph's hooks; only `koryph push` and `koryph rebase` refuse, once the work is done                                         | step 4 reads doctor's `hooks` line                   | onboarding UC4 3h, AC6 |
| 4   | After a steering change nothing says who carries out what the owner chooses for each affected plan, and the steward commits nothing                                             | a planner commits a change or a drop                 | onboarding UC5 step 4  |
| 5   | A supervisor in Rex is not told how to run a reviewer that is no sub-agent; in [0191](0191-onboarding-runs.md) one reviewer's pane closed before its verdict was read           | the first task names the recorded job                | onboarding F5          |
| 6   | `flake.lock` gains one koryph release and one nixpkgs with each release, here and in each project that takes koryph                                                             | the release's own `release` input follows this flake | engine F7, AC10        |
| 7   | Grok's auto-review puts read-only git and Rex commands to the owner, and the role waits: eight minutes once in [0200](0200-live-runs.md), while the owner was at something else | `docs/user/config.md` says to watch the pane         | none; a user page      |

## Order

This plan starts from `main` once 0209 is merged: both change `docs/user/install.md` and `docs/dev/architecture.md`.
It merges before 1.2.0 is tagged, so that one release brings all eight new baseline rules and the short lock.

## Decided before this plan

Both by the owner, 2026-12-21, in answers the coordinating session relayed:

- **A changed or dropped plan goes to a planner, and a kept plan leaves no record** (row 4). A new steward cannot see
  that the owner chose to keep a plan, and may ask again.
- **koryph's own `.claude/settings.json` gains the two `koryph host` rules** (row 1, step 2).

By this plan:

- **No Grok permission file** (row 7). The owner allows commands in their own Grok settings: an allow rule in the
  project's `.grok/config.toml` would let the project grant itself permissions.
- **`koryph hosts` stays allowed.** It only shows the pool.

## Steps

Each step is one commit, with its test. Run `koryph fmt` on each changed file.

1. **The host rules** (row 1).

   - `assets/harness/claude/settings.json`, in `permissions.deny` after `"Bash(make release *)",`:

     ```json
         "Bash(koryph host)",
         "Bash(koryph host *)",
         "Bash(make host)",
         "Bash(make host *)",
     ```

     `koryph doctor` reads the baseline, so it requires them with no change to its code. No `[autonomy]` step lifts them.

   - `docs/dev/security.md`, Agent permissions: "`koryph approve`, `merge`, `rebase`, `push`, `release` and `setup`, as
     commands" becomes "`koryph approve`, `merge`, `rebase`, `push`, `release`, `setup` and `host`, as commands".

   - `docs/dev/architecture.md`, row E30: "`setup`, `onboard`, `release` to agents" becomes "`setup`, `onboard`,
     `release`, `host` to agents".

   - `docs/user/install.md`, Update, a paragraph after the one that begins "From 1.1.0, koryph 1.2.0 adds four for":

     ```markdown
     It adds four more for the host pool, which is the owner's to change: `Bash(koryph host)`,
     `Bash(koryph host *)`, `Bash(make host)` and `Bash(make host *)`. Doctor requires them in every mode.
     ```

   - `internal/cli/doctor_test.go`, `TestHarness`, the case "doctor fails a project whose settings lack the release and
     setup deny rules even with every step delegated" becomes "doctor fails a project whose settings lack the release,
     setup and host deny rules even with every step delegated". The four rules join the ones its settings are
     `without`, `"ask 0, deny 6"` becomes `"ask 0, deny 10"`, and its list ends, after `"deny Bash(make release *)"`,
     with the four in the baseline's order, each after `deny `. With every step delegated it shows that no mode lifts
     them. Before the rules are added doctor counts six and the case fails.

2. **koryph's own settings** (row 1). `.claude/settings.json`, in `permissions.deny` after
   `"Bash(koryph release *)",`: `"Bash(koryph host)",` and `"Bash(koryph host *)",`. It holds the two make rules already.

   The owner said yes to this change of an agent's own permissions. koryph's own `koryph doctor` requires both rules once
   its dev shell runs 1.2.0.

3. **The Rex page** (rows 2 and 5). `assets/docs/rex.md`:

   - The "Hand over" row: after "then the text and a line `TASK`." comes "When the text itself holds a line `TASK`, put
     another word in both places."

   - The supervisor's first task: its last line, "The answer comes back as typed text in your pane.", is followed, still
     inside the block, by:

     ```text
     When a text of yours itself holds a line REPORT, put another word in both places.
     Run a reviewer that is not your sub-agent in the plan's worktree, never in a pane of its own, as
     koryph job review-<slug>-<n> 'koryph role reviewer <slug>', <n> being 1 for the first review and one more for
     each later one. Read its verdict in the job's record. When the owner has answered you, pass the answers to the
     reviewer inside that job line, as "The owner's answers" in .koryph/docs/plans.md says.
     ```

   The place is the first task, not `assets/roles/supervisor.md`: the supervisor's start has 48 bytes left after 0209.

4. **The steward's page** (rows 3 and 4). `assets/roles/steward.md`:

   - Step 4, a bullet before "its `files:` overlap those of an unfinished plan":

     ```markdown
     - the `hooks` line of `koryph doctor`, run now, does not say `ok`: tell the owner to run `koryph setup`
       first;
     ```

   - Step 8: its last sentence, "The owner keeps, changes or drops each plan.", is followed by:

     ```markdown
     Before one that is in work changes or is dropped, have them end its supervisor. Then start a planner
     with their words: it commits the edit on the main branch with `status: draft`, so that the plan is
     approved again, or the plan's deletion with the reason in the commit's message. A kept plan needs no
     record.
     ```

     `koryph approve` refuses a plan that still says `approved`, so the edit sets `draft`, as
     `assets/docs/plans.md` already asks of a change of scope.

5. **The tests of steps 3 and 4,** each in the commit of the step it covers: rows of the sentence table in `TestRoleLinks`,
   `internal/cli/roles_test.go`. No new test function. Each fails before its step.

   | New subtest                                                              | Page               | Sentences                                                                            |
   | ------------------------------------------------------------------------ | ------------------ | ------------------------------------------------------------------------------------ |
   | `Rex ends a handed text by a line the text does not hold`                | `docs/rex.md`      | step 3's first                                                                       |
   | `a supervisor in Rex ends its report by a line the report does not hold` | `docs/rex.md`      | "When a text of yours itself holds a line REPORT, put another word in both places."  |
   | `a supervisor in Rex runs its reviewer as a recorded job`                | `docs/rex.md`      | from "Run a reviewer that is not your sub-agent" to "in .koryph/docs/plans.md says." |
   | `the steward starts no supervisor without the hooks`                     | `roles/steward.md` | step 4's bullet, without its semicolon                                               |
   | `the steward starts a planner for a plan changed or dropped`             | `roles/steward.md` | step 4's second text, whole                                                          |

6. **One release in the lock** (row 6). `flake.nix`, after `inputs.release.url`:

   ```nix
     # Only that release's own dev shell uses its release input: without it the lock holds one release, not all of them.
     inputs.release.inputs.release.follows = "";
   ```

   Then `nix flake lock`, and both files are committed. In a copy of `main`'s flake this took the lock from 5,363 to 1,546
   bytes, five koryph releases to one and six nixpkgs to two; the dev shell still evaluated, and a flake that took the
   copy as its input locked one koryph release behind it. `koryph upgrade` rewrites the URL's version alone, so the
   line stays.

7. **Grok's questions** (row 7). `docs/user/config.md`, the **Grok** bullet, after "whose git directory lies outside.":

   ```markdown
   Its auto-review may put even read-only `git` and Rex commands to you, and the role waits until you answer:
   watch its pane.
   ```

## For the release notes

The 1.2.0 notes list these four beside 0209's four:

> Four more rules join the Claude baseline's `permissions.deny`: `Bash(koryph host)`, `Bash(koryph host *)`,
> `Bash(make host)` and `Bash(make host *)`. `koryph doctor` requires them in every autonomy mode. A project whose users
> have Claude fails `koryph doctor` after the upgrade until `permissions.deny` in its `.claude/settings.json` has them,
> or `koryph.toml` waives them with a reason: list that file in the upgrade's plan.

Unlike the rebase rules, these reach a project that delegates its merges too. A project that takes 1.2.0 also gets a
shorter `flake.lock`: one earlier koryph release behind koryph, not five.

## Known limits

- The rules match the plain forms, as those for `approve` and `merge` do: `nix develop --command koryph host` or
  `make HOST=x host` is not matched.
- The tests of steps 3 and 4 find sentences. They do not show that a model follows them, and no recorded run is planned.
- A steward started after the owner chose "keep" may ask about that plan again.
- A project that takes koryph still locks one earlier koryph release and its nixpkgs, which it never builds.

## Expected size

`size: 6` added product lines: four in the baseline and two in `flake.nix`. `.claude/settings.json` and `flake.lock` are
uncounted. Tests grow by about 25 lines and docs by about 25. The supervisor's start does not change; the steward's grows
by about 450 bytes, far under its ceilings.

## Risks

- **A plan beside this one.** Any plan that changes `docs/user/install.md`, `flake.nix` or `assets/docs/rex.md` before the
  release, such as one for signing, does not run at the same time.
- **The lock moves more than it should.** `nix flake lock` only drops nodes here. A changed `rev` in the diff of
  `flake.lock` is a finding.
