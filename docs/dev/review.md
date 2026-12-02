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
3. **Is there a second copy** of logic, configuration or prose that already exists elsewhere?
   Remove the cause instead of adding a check that they agree.

## Quality

- **Correct and secure:** no secrets, no bypass flags, nothing exposed beyond loopback, least
  privilege; failures fail closed where a guard is involved.
- **Efficient:** no repeated work (re-running unchanged checks, polling where an event exists),
  no unbounded loops or queues.
- **Understandable:** a casual reader follows each file; functions do one thing; names say what
  things are.
- **Markdown, adversarially:** flag every sentence that breaks AGENTS.md's Markdown rule or
  explains what the reader knows.
- **Boundaries:** no reaching into another component's internals or data; contract changes in
  their own plan; no new file that every feature must edit.

## Verdict

Reply `PASS` or `FAIL`, then at most five numbered findings with `file:line`, most severe first.
A finding is one of:

- an acceptance criterion is not met;
- a guard lets through the ordinary form of a mistake (quote the command);
- something no step names, or a second copy.

Each finding gives its fix's added lines and what could be deleted instead. Formatting is
`make fmt`'s job. One full review per plan; after fixes, review only the fix.

## Supervising

- Only unmet criteria and guard let-throughs go back to the implementer, for one round.
  Everything else is dropped.
- A fix adds a test only where none exists.
- Measure added lines with git, against the plan's `size:`.
- No stacked branches. A plan is approved only when it is next to be built.
