<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Review

Every change is reviewed twice before it reaches `main`: by an agent on a different harness from
the one that wrote it, then by the owner at `make merge`. The owner also reviews every push
(`make push` lists the commits). This page is what both reviews check.

## Evidence, not claims

- Read the verify output itself. "Tests pass" from the implementer is not evidence.
- Each acceptance criterion has a test that fails without the change; ask for that failure.
- A result that depends on timing, the host or a retry is a defect, not a pass.

## Runaway checks (why: [decision 0001](../decisions/0001-reboot.md))

Answer each for every change; any "yes" needs a reason in the plan or the change goes back.

1. **Does Orca, a harness or git already do this?** koryph adds only what is missing
   ([architecture](architecture.md)).
2. **Does it add machinery** (a daemon, a protocol, a scheduler, a cache, a new check, a
   generator)? Then it needs its own decision record ([decision 0001](../decisions/0001-reboot.md)).
3. **Did it grow beyond its plan?** Compare the diffstat with the plan's expected size; more than
   about twice that is a finding.
4. **Is anything specific to one project?** koryph stays generic.
5. **Is there a second copy** of logic, configuration or prose that already exists elsewhere?
   Remove the cause instead of adding a check that they agree.

## Quality

- **Correct and secure:** no secrets, no bypass flags, nothing exposed beyond loopback, least
  privilege; failures fail closed where a guard is involved.
- **Efficient:** no repeated work (re-running unchanged checks, polling where an event exists),
  no unbounded loops or queues.
- **Understandable:** a casual reader follows each file; functions do one thing; names say what
  things are. Inline comments only where the code cannot say why a check exists or what its
  result implies; never restating obvious code.
- **Markdown, adversarially:** flag every sentence that repeats another page, narrates history,
  hedges or explains what the reader knows. No size limit, but every line costs context.
- **Boundaries:** no reaching into another component's internals or data; contract changes in
  their own plan; no new file that every feature must edit.
- **Deterministic tests:** injected clocks, no sleeps, no host-dependent outcomes.

## Verdict

Reply `PASS` or `FAIL`, then numbered findings with `file:line`, most severe first. Report only
real problems; formatting is `make fmt`'s job. One full review per plan; after fixes, review
only the fix.

## Stopping

- At most one fix round per plan, for findings that break or weaken a guard in an ordinary
  setup.
- A finding that only refuses, needs unusual configuration or paths, or lies outside the plan's
  steps becomes one line under the page's known limits, or a new plan. Never another round.
- A plan whose diffstat is more than twice its `size:` goes back to its planner before merge.
