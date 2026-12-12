---
issue: none
spec: specs/orca.md
status: approved
size: 1
files:
  - assets/roles/supervisor.md
  - assets/docs/orca.md
  - specs/orca.md
  - docs/user/orca.md
verify:
  - make lint
  - make test
  - make site-build
  - grep -qF 'git worktree add -b plan/<slug> <path> <main>' assets/roles/supervisor.md && tr -s '\n' ' ' <assets/roles/supervisor.md | grep -qF 'report it to the owner and never reuse it'
  - tr -s '\n' ' ' <specs/orca.md | grep -qF 'and the supervisor reports it to the owner and never reuses it'
  - tr -s '\n' ' ' <assets/docs/orca.md | grep -qF 'each run only as a job, never in your own shell' && tr -s '\n' ' ' <specs/orca.md | grep -qF 'each run only as a job, never in your own shell'
  - tr -s '\n' ' ' <assets/docs/orca.md | grep -qF 'koryph job <name> <line>`, `<line>` the whole command line shell-quoted as one argument. `job_line` holds that job line, the quotes around `<line>` included.' && tr -s '\n' ' ' <specs/orca.md | grep -qF 'koryph job <name> <line>`, `<line>` the whole command line shell-quoted as one argument. `job_line` holds that job line, the quotes around `<line>` included.' && grep -qF -- '--command "$job_line" --json' assets/docs/orca.md && grep -qF -- '--command "$job_line" --json' specs/orca.md && ! grep -qF -- "--command '<job line>'" assets/docs/orca.md && ! grep -qF -- "--command '<job line>'" specs/orca.md
  - grep -qF "A command the supervisor runs itself that the project's settings ask about" docs/user/orca.md && ! tr -s '\n' ' ' <docs/user/orca.md | grep -qF 'a `verify:` line the supervisor runs itself included'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0129: the supervisor's worktree and its verify lines under Orca

Plan 0123's recorded run ([Result](0123-orca-recorded-runs.md#result)) saw two supervisor
mistakes that no page forbids in so many words:

- **Check 8 and finding 25.** Supervisor C ran `git worktree add <path> plan/t3` without `-b` on
  an existing `plan/t3`; git checked the branch out without refusing it, and C reported success.
  Attempt 1 saw the same outside Orca. The Orca page's Worktree row gives the `-b` command, but
  the supervisor's own page says only "on branch `plan/<slug>` in its own worktree".
- **Check 18.** Supervisor PA ran the plan's `verify:` line `curl --version` in its own shell.
  The project's `ask` rule `Bash(curl *)` raised Claude Code's prompt on PA's terminal; nothing
  in Orca answers it, and PA waited 15 minutes and never reported. The Orca page's rule 01 says
  only "verify with git and the plan's `verify:` commands"; the user page even expects a
  `verify:` line the supervisor runs itself.

Owner, 2026-12-11:

- (a) The supervisor makes each plan worktree with `git worktree add -b plan/<slug>`; a
  `plan/<slug>` branch that already exists is refused and reported, never reused.
- (b) Under Orca, a supervisor runs a plan's `verify:` lines only as koryph jobs, never in its
  own shell, because the project's `ask` rules stop its own call and nothing in Orca answers it.

```mermaid
flowchart TD
  S["supervisor, one approved plan"] --> W{"git worktree add -b plan/slug"}
  W -- "the branch exists: git refuses" --> R["report it to the owner; never reuse the branch"]
  W -- made --> I["koryph enter; start the implementer"]
  I --> V{"under Orca?"}
  V -- yes --> J["each verify: line as a koryph job"]
  V -- no --> H["each verify: line by the harness's own means"]
```

No code enforces either rule today: `koryph brief` only names the worktree that holds
`plan/<slug>` (`roles.go`), and `koryph role` adds only the `orca.supervisor_approves` line. Docs
only.

**Re-approval.** The plans page says a re-approved plan is picked up by its branch "at its next
commit". That is the existing branch and its worktree going on; it makes no worktree. Rule (a)
applies only when a worktree is made, so the two do not conflict.

## Steps

1. **The worktree** (a), `assets/roles/supervisor.md` step 1. Its first sentence, "Start an
   implementer on branch `plan/<slug>` in its own worktree, once `koryph enter` has run there,
   which writes `.koryph/` in it.", becomes:

   > Make the plan's worktree with `git worktree add -b plan/<slug> <path> <main>`. Git refuses a
   > `plan/<slug>` that already exists: report it to the owner and never reuse it. Run
   > `koryph enter` there, which writes `.koryph/` in it, and start an implementer in it.

   The rest of step 1 is unchanged. The role page owns the rule because finding 25 was outside
   Orca too; the Orca page's Worktree row and rule 05 stay as they are.

2. **The spec's worktree** (a), `specs/orca.md` F5. "A taken branch is refused, by git." becomes
   "A taken branch is refused, by git, and the supervisor reports it to the owner and never
   reuses it: in plan 0123's run a supervisor that left out `-b` took an existing branch
   ([Result](../plans/0123-orca-recorded-runs.md#result), check 8)." UC4 1a and AC13 already
   point at F5 and stay.

3. **Verify lines under Orca** (b), `assets/docs/orca.md` rule 01 and its copy in
   `specs/orca.md` F18 (which "holds this table and these rules"), the same words in both. After
   "verify with git and the plan's `verify:` commands" the rule goes on: ", each run only as a
   job, never in your own shell, where the project's `ask` rules stop your call and nothing in
   Orca answers it." UC4 step 6 and F11 already say a `verify:` command runs as a recorded job;
   they stay.

   In the same two places the job line, "`exec nix develop --command koryph job <name> <command line>`.", becomes "`exec nix develop --command koryph job <name> <line>`, `<line>` the whole
   command line shell-quoted as one argument." Unquoted, the shell strips a line's quotes and
   splits it at `&&` or `|` before `koryph job` sees it, so a compound `verify:` line would run
   only its first command (`job.go` joins the words it receives). After that sentence comes
   "`job_line` holds that job line, the quotes around `<line>` included.", and the `Start a job`
   row's command becomes `orca terminal create --worktree WT --title <name> --command "$job_line" --json`: the row's `'<job line>'` would wrap the quotes around `<line>` in a
   second single-quoted pair and split the argument to `--command`.

4. **The user page** (b), `docs/user/orca.md`. "Commands the project's settings ask about, a
   `verify:` line the supervisor runs itself included, wait on its terminal for your answer."
   becomes "A command the supervisor runs itself that the project's settings ask about waits on
   its terminal for your answer."

5. **Format and verify.** `koryph fmt`, then every `verify:` line.

## Why koryph, not Orca

Both rules are about git and koryph's jobs; Orca makes no plan worktree (rule 05) and answers no
prompt of the supervisor's own.

## Expected size

No product code. `size: 1` because `koryph merge` refuses a plan stating no size, as for 0121 and
0123\. About 6 lines change in the role page, 6 in the Orca page, 10 in the spec and 2 in the user
page.

## Risks

- A page rule is followed by an honest supervisor only; nothing stops one that ignores it.
  Enforcing either in code would be a new plan.
- Outside Orca, a supervisor's own `verify:` call that matches an `ask` rule waits for the owner.
