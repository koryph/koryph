---
issue: none
spec: specs/engine.md
status: approved
size: 28
files:
  - internal/engine/approve.go
  - internal/engine/approve_test.go
  - internal/engine/diff_test.go
  - internal/engine/push.go
  - internal/engine/push_test.go
  - Makefile
  - assets/docs/workflow.md
  - docs/dev/testing.md
  - specs/orca.md
  - assets/docs/orca.md
  - docs/user/orca.md
skills: []
verify:
  - make lint
  - d=$(mktemp -d) && go build -o "$d/koryph" ./cmd/koryph && mkdir "$d/none" && for a in 'approve a' 'diff a' 'diff'; do (cd "$d/none" && "$d/koryph" $a >/dev/null 2>"$d/err"; s=$?; test "$s" != 2 && ! grep -q '^usage' "$d/err") || { echo "koryph $a"; cat "$d/err"; exit 1; }; done
  - out=$(go test -count=1 -timeout 30m -run '^(TestConfirmAnswer|TestApproveUsage|TestDiffUsage)$' -v ./internal/engine 2>&1); s=$?; printf '%s\n' "$out"; [ "$s" -eq 0 ] || exit "$s"; for t in TestConfirmAnswer TestApproveUsage TestDiffUsage; do printf '%s\n' "$out" | grep -qE "^--- PASS[:] $t " || { echo "$t did not pass"; exit 1; }; done
  - grep -qE '^[[:space:]]+answered[(]what, tty[)]$' internal/engine/push.go && tr -s '\n' ' ' <assets/docs/workflow.md | grep -qF 'Answer `y` or `yes`, in upper or lower case, on a terminal or set `CONFIRM`'
  - test "$(make -n test)" = 'go test -timeout 30m ./...' && grep -qE '^[|] `make test` +[|] `go test -timeout 30m [.]/[.][.][.]`' docs/dev/testing.md
  - j() { tr '\n' ' ' | tr -s ' '; } && r='Never reopen a supervisor or worker with Orca.s resume[:] start it again with `koryph role`' && for c in F18 F19 rule limit user; do case $c in F18) awk '/^- [*][*]F18 /,/^- [*][*]F19 /' specs/orca.md | j | grep -qE " 13[.] $r";; F19) awk '/^- [*][*]F19 /,/^### Permission prompts/' specs/orca.md | j | grep -qE 'Orca.s resume .*role and tool limits are gone.*Accepted[:] rule 13[.]';; rule) awk '/^12[.] /,/^## Limits/' assets/docs/orca.md | j | grep -qE " 13[.] $r";; limit) sed -n '/^## Limits/,$p' assets/docs/orca.md | j | grep -qE 'Orca.s resume .*role and tool limits are gone [(]rule 13[)]';; user) j <docs/user/orca.md | grep -qE "$r";; esac || { echo "no resume rule ($c)"; exit 1; }; done
  - go test -count=1 -timeout 30m ./...
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0174: follow-up fixes to the engine's commands and test target

Four small fixes collected after 0128 and the 0.4.0 release. Fixes a and c are defects against a
use case or target the engine already states. Fix b is a behaviour change the spec allows, not a
defect: today's code matches its docs ("Answer `y`") and UC6 2 says only "the owner confirms", so
taking `yes` in either case is the owner's choice to approve. Fix d is the rule the owner approved
for Orca's resume (Owner answers, 1): one rule in [Orca](../specs/orca.md) F18 and one limit in
F19, and the pages that state them. No criterion changes, and the plan ticks none. Neither spec's
order of building has a row for them: the plan is a fix plan, like 0113.

| Fix | What changes                                                                                 | Satisfies                                                                                                                                                                                             |
| --- | -------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| a   | `koryph approve` and `koryph diff` refuse a wrong argument count or a flag with a usage line | [engine](../specs/engine.md) UC4 1 (`koryph approve <slug>`), UC5 2 and 2a (`koryph diff` with one slug or none); [project](../specs/project.md) N5, a refusal says what to do next                   |
| b   | The terminal confirmation takes `y` or `yes` in either case                                  | A behaviour change the spec allows, not a defect: [engine](../specs/engine.md) UC6 2 ("the owner confirms"), UC7 and UC8 through the confirmation paragraph of [workflow](../assets/docs/workflow.md) |
| c   | `make test` passes `-timeout 30m`                                                            | [project](../specs/project.md) N1 and [engine](../specs/engine.md) AC3: the tests pass                                                                                                                |
| d   | Never reopen a supervisor or worker with Orca's resume                                       | Owner answers, 1: [Orca](../specs/orca.md) F18 rule 13 and an F19 limit, stated on the page of F18 (AC9) and in [the user's guide](../docs/user/orca.md)                                              |

Left out, each for the reason given:

- GitHub's GH013 rejection of the v0.4.0 tag push: the owner's, with GitHub.
- The third short Orca run (checks 3, 6, 7a, 12, 19), `deny` offered to the supervisor with
  Orca's switch off (0128 findings 21 and 22) and the orphaned supervisor pane (finding 25): each
  needs an Orca run.
- The merge note that claimed `koryph merge` reran verify: already corrected in
  `research_notes/reviews/note-0167.md`; nothing in the repository states it.
- The language guides' cross-guide criteria: done by 0171.

## Steps

1. **One operand for `approve` and `diff`** (`internal/engine/approve.go`). Today `Command`
   joins every argument into the plan name, so `koryph approve a b` is refused as the plan
   `'a b'` and `koryph approve --help` as the plan `'--help'`; `koryph diff` does the same.
   - Add `usage(name string) int`: it prints `usage: koryph <line>` on standard error for the
     line of `Usage` that names the command, and returns 2, the status `cmd/koryph` already
     gives a usage error and `koryph stats` gives a bad flag.
   - `approve`: unless there is exactly one argument and it does not start with `-`, return
     `usage(name)` before anything is read. Otherwise call `approve(args[0])`. The comment
     "Joined, a missing or extra argument is refused as a plan name" goes.
   - `diff`: with more than one argument, or one that starts with `-`, return `usage(name)`;
     with none or one, as today.
   - Nothing else changes: one argument still goes through `requireSlug` and every refusal after
     it (AC29, AC16). `make approve` without `P=` now gets the usage line instead of
     `'' is not a plan name`.
   - Tests: `TestApproveUsage` (in `approve_test.go`) runs the shared binary outside any clone
     with no argument, `a b`, `--help`, `-h`, `a --help` and `--dry-run`, and checks each exits 2
     with nothing on standard output and exactly `usage: koryph approve PLAN` on standard error.
     `TestDiffUsage` (in `diff_test.go`) does the same for `diff` with `a b`, `--help`, `-h` and
     `--stat` and `usage: koryph diff [PLAN]`. One helper in `approve_test.go` runs a case for
     both. The `verify:` loop checks only that `approve a`, `diff a` and `diff` are not usage
     errors.
2. **The confirmation answer** (`internal/engine/push.go`). `confirm`, which the owner-mode
   merge, the owner-mode push and every release share, takes only a lowercase `y`.
   - Add `answered(what string, in io.Reader)`: it reads one line from `in` and refuses `what`
     unless that line, with surrounding space trimmed, is `y` or `yes`, compared without case.
     The refusal is today's, unchanged.
   - `confirm`'s terminal branch prints the prompt `[y/N]` as today, closes the terminal with
     `defer` and calls `answered(what, tty)` in place of its own read and comparison; its comment
     says `y or yes`. The `CONFIRM` path is unchanged. A reader in place of the terminal, because
     the tests open no terminal ([engine](../specs/engine.md) AC8).
   - Test: `TestConfirmAnswer` (in `push_test.go`) gives `answered` a string reader and recovers
     what it stops with. It takes `y`, `Y`, `yes`, `YES`, `Yes` and `y` with a space on each side,
     each with and without a newline; it refuses with today's refusal, exactly, the empty answer,
     a bare newline, `n`, `no`, `ye`, `yy`, `yess`, `yes please`, and `n` followed by a line `y`.
   - `assets/docs/workflow.md`: "Answer `y` on a terminal" becomes "Answer `y` or `yes`, in
     upper or lower case, on a terminal". That page owns the fact.
3. **The test target's timeout** (`Makefile`, `docs/dev/testing.md`). `go test` stops a package
   after 10 minutes by default; `internal/engine` takes about 250 s on an idle host and was
   measured at about 1030 s on a loaded one, so `make test`, and every `verify:` that runs it,
   fails under load though no test failed. `test:` runs `go test -timeout 30m ./...`, about
   1.75 times the loaded measurement; the row of `make test` in `docs/dev/testing.md` says the
   same. The tests themselves are unchanged.
4. **Orca's resume** (`specs/orca.md`, `assets/docs/orca.md`, `docs/user/orca.md`). 0128's
   recorded run, finding 24: Orca's "resume in a tab" restarted a koryph session as
   `claude --resume` without `koryph role`'s `--agents` and `--agent`, and the role and its tool
   limits were gone. The owner's rule, word for word in each place: "Never reopen a supervisor
   or worker with Orca's resume: start it again with `koryph role`."
   - `specs/orca.md`: F18 gains it as rule 13, after rule 12. F19 gains one limit before the
     "Not run" bullet: Orca's resume of a koryph session restarts it as `claude --resume`
     without `koryph role`'s `--agents` and `--agent`, so its role and tool limits are gone
     (plan 0128's recorded run). Accepted: rule 13.
   - `assets/docs/orca.md`: the same rule 13 after rule 12, and the same limit last under
     `## Limits`, ending "(rule 13)".
   - `docs/user/orca.md`, under "Start a supervisor": the rule, then that Orca's resume restarts
     the session without the role and its tool limits.

## Expected size

28 added product lines, from a trial of the steps on a scratch clone of `ff6dac7`:
`approve.go` 15 (the helper with its comment, 8; the two checks, 7), `push.go` 12 (the helper
with its comment, 7; the import, 1; the terminal branch, 3; the comment, 1), `Makefile` 1; 9
lines removed. Tests 51 lines, docs 11. Basis in merged fix plans' first commits
(`git log --numstat`): 0078 added 22 product lines for `size: 10`, 0115 19 for 30, 0080 7 for 8,
0113 2 for 35.

## Risks

- The usage line is not N5's four-part refusal: it says what to type and nothing else, as
  `cmd/koryph`'s usage does today. N5 is no gate.
- 30 minutes is a margin over one measurement on one loaded host; a host slower still fails the
  same way. The suite's speed is For the owner, 2.
- The confirmation change applies to merge and push as well as release, since they share one
  prompt.
- Rule 13 is advice to the supervisor and the user: nothing stops Orca's resume. It is not
  `koryph role`'s line, which still names rule 12 only.

## Trial

On scratch clones of `ff6dac7`, each line run through `nix develop --command sh -c`: each
verify line passes `sh -n`, holds no `: ` and reads back as a string through `yq`. With the steps
applied, lines 1 to 6 exit 0 (`make lint` after `koryph fmt`), and lines 4 to 6 exit 0 under
macOS's own `sh` and grep as well. On `ff6dac7` as it stands, lines 3 to 6 each exit 1; line 2
exits 0 there, as it should, since it checks only that a right call is not a usage error.
Breaks, each exit 1: `answered` returning where it refuses (line 3, every refused answer taken);
`approve` and `diff` refusing only `-h` and `--help` (line 3, `--dry-run` and `--stat`);
`approve` taking no argument (line 3); `diff` refusing any argument (line 2, `koryph diff a`);
`confirm` comparing with `y` itself again (line 4); the workflow page without "in upper or lower
case" (line 4); each of the five places of step 4 left out alone, and rule 13 written in F19
rather than F18 (line 6, naming the place). Line 7, the whole suite, exits 0 with the steps
applied (`internal/engine` 366 s).

## For the owner

1. **Orca's resume of a supervisor.** Answered: step 4.
2. **The suite's time.** No requirement sets how long koryph's own tests may take, and
   [test tiers](../specs/test-tiers.md) says a longer timeout is no fix for a flaky test.
   These tests are slow under load, not flaky, so step 3 is a timeout and not a fix of a test.
   Recommendation: accept 30 minutes now, and track making `internal/engine` faster (it builds
   and drives many throwaway repositories) as its own item.
3. **Siblings left as they are.** `role` and `brief` (ROLE [PLAN]), `release` (VERSION) and
   `upgrade` ([VERSION]) also join their arguments and refuse the joined text; `review` and
   `merge` drop arguments past the second without a word. Only `approve` and `diff` take a slug
   as their sole operand, so only they change. Recommendation: leave the joiners, which refuse
   already; take `review` and `merge` dropping extras into a later fix plan if wanted.
4. **`--help` exits 2.** The item says refuse, so `koryph approve --help` prints the usage line
   on standard error with status 2, while `koryph stats -h` prints its help with status 0.
   Recommendation: keep 2; these commands have no help text beyond the line.

## Owner answers

The owner answered on 2026-12-16: (1) add the rule, in this plan: specs/orca.md gains, in F19 and as rule 13 of F18, "Never reopen a supervisor or worker with Orca's resume: start it again with `koryph role`", and assets/docs/orca.md and docs/user/orca.md say the same; (2) a 30-minute timeout for `make test`; (3) leave the joining commands as they are; (4) `--help` on approve and diff prints the usage line and exits 2.
