---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - assets/roles/steward.md
  - internal/cli/roles_test.go
skills: []
verify:
  - make lint
  - make site-build
  - o=$(go test -count=1 -v -run '^(TestRoleLinks|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; test "$(printf '%s\n' "$o" | grep -cE -e '--- PASS[:] TestRoleLinks/(the_steward_tells_its_host_by_two_variables|the_steward_reads_little_to_start)')" -eq 2
  - make test
  - nix develop --command koryph doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0205: the steward tells its host

In the recorded Grok runs of [0200](0200-live-runs.md), G6 sitting 2 (`runs/0200c`, koryph `a79a13a`), a steward in Grok
running in a Rex pane judged its host "a plain terminal" and gave the plain terminal's manual handoff. Its page names
the three host pages but not how to tell which one applies, and koryph's code has no check. In sitting 1 the same
steward looked at the `REX`/`ORCA` variables on its own and found Rex. This plan corrects one page, and the sentence it
replaces is quoted from `main` at `81d3298`.

| Found                                                                 | Remedy                                                                                    | Serves                                 |
| --------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | -------------------------------------- |
| The steward guessed its host and took a Rex pane for a plain terminal | Its page names the variable each host sets and the one command per variable that shows it | onboarding UC4 3, F5, AC12, AC14, AC15 |

F5 has the steward read only its own host's page, and UC4 step 3 has it start roles as that page says; neither holds
if the steward picks the wrong page. No spec changes and no mark moves.

## Decided before this plan

- **By the planner, from the hosts' own docs:** Rex's skill (`rex __internal skill --feature-session-naming=false`)
  says "Rex sets `REX_BLOCK` when it opens a terminal. It identifies your terminal pane". Orca's skill
  (`orca skills get orca-cli`) says "In a terminal, `ORCA_TERMINAL_HANDLE`, when set, is your own handle". Neither
  page of koryph names either variable today; `assets/docs/rex.md` names only `REX_SERVER`.

## Design

- **On the steward's page, where it picks the host page.** Every host's steward reads it there; a host page cannot say
  "read me", since the steward must already know its host to open it.
- **`printenv` of one name, each alone.** It is a read and changes nothing. `printenv` given both names prints only the
  values, so its output could not say which one was set; one command per name can. Run alone, as `assets/docs/rex.md`
  already asks for its `capture`, it is not a chain or a loop for Grok's auto-review to put to the owner.
- **Both probes first, exclusive cases.** A shell started in one host and opened in the other may carry both
  variables; the steward then asks the owner which host holds its pane and reads no host page until the answer, as F5
  lets it read only its own host's.
- **Neither set is not proof of a plain terminal.** Orca's skill says its variable is set "when" it is, so a missing one
  may hide Orca. The steward reads the plain terminal's page, which starts nothing itself, and says that it found no
  Rex pane or Orca terminal, so the owner can correct it; a correction means reading that host's page instead.
- **No code.** koryph could pass the host to the role, but the steward's page already decides by facts it can check;
  a check in code would be a new option the spec does not ask for.
- **Budgets.** The steward's start is 10,583 bytes and 176 lines on `main`, by `TestBudget`; its ceilings are 32,768
  bytes and 500 lines. This plan adds about 550 bytes and 4 lines. No page in the supervisor's start changes.

## Steps

One commit. Run `koryph fmt` on each changed file.

1. **The steward.** `assets/roles/steward.md`, step 1, the last bullet of its list:

   ```markdown
   - your host's page: [`.koryph/docs/rex.md`](../docs/rex.md) in a Rex pane,
     [`.koryph/docs/orca-steward.md`](../docs/orca-steward.md) in an Orca terminal,
     [`.koryph/docs/terminal.md`](../docs/terminal.md) in a plain terminal.
   ```

   becomes:

   ```markdown
   - your host's page: first run `printenv REX_BLOCK`, which Rex sets in each of its panes, then
     `printenv ORCA_TERMINAL_HANDLE`, which Orca may set in its terminals, each alone. When only the
     first prints a value, read [`.koryph/docs/rex.md`](../docs/rex.md); when only the second does,
     [`.koryph/docs/orca-steward.md`](../docs/orca-steward.md). When both do, ask the owner which host
     holds this pane and read no host page until they answer. When neither does, read
     [`.koryph/docs/terminal.md`](../docs/terminal.md) and tell the owner that you found no Rex pane or
     Orca terminal; if they correct you, read that host's page instead.
   ```

2. **The test,** in the same commit: `TestRoleLinks`, its table of sentences. No new test function.

   | New subtest                                   | Page               | Sentences                                                                                 |
   | --------------------------------------------- | ------------------ | ----------------------------------------------------------------------------------------- |
   | `the steward tells its host by two variables` | `roles/steward.md` | the new bullet, from "first run `printenv REX_BLOCK`" to "read that host's page instead." |

   The existing subtest `the steward reads little to start` ends with "your host's page:", which the new bullet keeps;
   the `verify:` line counts it so that a later edit cannot drop that prefix unseen.

## What the tests do not show

They find sentences, not that a model follows them. A Grok steward in a Rex pane, run again, shows whether it runs the
two commands, picks `rex.md`, and is asked nothing for them by Grok's auto-review.

## Expected size

No product line; `size: 1` is the least the form allows. About 7 lines in the test and 4 net in the page.

## Risks and unknowns

- **0200's rerun rule.** 0200 says "What is committed later to a page or to code that a row rests on means running that
  row again." Every steward row rests on `roles/steward.md`: C4 to C6, G4 to G6 and O1 to O7. On 2026-12-21 the owner
  decided that after 0201 and 0204 only Grok's G6 runs again; the same reasoning would rerun only G6 here, as the row
  that found this. That is the owner's decision, not this plan's.
- **0200 is open.** It does not list `roles/steward.md`; nobody works on its branch while this plan runs.
- **The variables are the hosts', not koryph's.** A Rex or Orca release that renames one, or an Orca terminal without
  its variable, sends the steward to the plain terminal's page; it says so to the owner, who corrects it. No test can
  see that.
- **Inherited values.** A plain terminal opened from a Rex pane's shell, or the reverse, may carry the other host's
  variable. That is unusual configuration and gets this line, no code.
