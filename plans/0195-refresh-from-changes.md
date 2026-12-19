---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - assets/roles/onboarder.md
  - internal/cli/roles_test.go
  - specs/onboarding.md
skills: []
verify:
  - make lint
  - make site-build
  - git grep -n 'A refresh shows nothing to change' -- specs/onboarding.md; test $? -eq 1
  - o=$(go test -count=1 -v -run '^(TestRoleLinks|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; test "$(printf '%s\n' "$o" | grep -cE -e '--- PASS[:] TestRoleLinks/the_onboarder_checks_approved_steering')" -eq 1
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0195: a refresh checks the steering against what changed

Row 11e of [0191](0191-onboarding-runs.md) failed on `0135b34`. This plan changes the words of one role page and no
code. Spec: UC3; AC11. F8 and AC11 say nothing else and stay.

**What the run showed.** A decision record was changed so that one approved statement became wrong. That statement
cites the record. The refresh read the whole project again, as at the first adoption, and looked for what the
steering lacks. It left the wrong statement standing and proposed seven additions. None came from the change, and
one was a statement the owner had dropped ten minutes before. Nothing was committed, so the approval stood.

**The cause.** The page gives a refresh the whole adopt procedure. It never says to check the approved statements
against their evidence, and nothing tells the onboarder what is new since the approval.

## Steps

One commit.

1. **The onboarder's page** gets a step of its own for a refresh, and step 4 sends the onboarder there when the main
   branch holds approved steering. The rule of step 4 on what may be read still holds. The new step says:

   - It applies in adopt mode, with approved steering on the main branch. Every other start goes on to step 6. After a
     stopped refresh, step 1's rule for a stopped onboarder holds, and then step 6.
   - The evidence is what changed on the main branch since the last commit there that touched `specs/project.md`, or
     since an earlier commit the owner names, and the tracker command. It gives both git commands.
     Step 4's rules for the tracker hold.
   - Read each changed file as the main branch holds it, not the working tree, and its diff; of a deleted file, the diff
     alone. Do it with one read-only sub-agent for each area with changes, or alone.
   - Check each approved statement that a change bears on, whether or not it cites the changed file, and correct it
     where the file or the tracker now says otherwise.
   - Add a statement only for what a change itself brought; from the tracker alone, only when its output shows that it
     is new, and otherwise ask the owner.
   - Mark only what was corrected or added. When the owner drops a correction, put the approved statement back.
   - With nothing to correct or add, say so, name the commit compared with, write nothing and end.

2. **UC3** gets the extensions 1a and 1b, which say the same and replace 3c.

3. **`TestRoleLinks`** gets one row, for the sentences on checking and adding.

## What this gives up

- **A statement that was already wrong when it was approved** is not looked for, nor is a fact that the adoption
  missed. The owner can name an earlier commit, and any session can change the steering through the designer.
- **Every commit that touches the page moves the starting point,** also a designer's change of one section. A file
  that changed before such a commit, and was not checked then, is not checked later, unless the owner names an
  earlier commit. A commit that marks the last refresh would need a record of its own; that is more machinery
  than this fault asks for.
- **A change whose proposals the owner dropped** comes up again at the next refresh, since nothing was committed.

The gains beside the fix: a statement the owner dropped comes back only when a change brings it, a refresh without
changes starts no sub-agent, and the proposals are few.

## What was tried

In a throwaway clone, with the patch applied. The new row fails on `main`'s page and passes on the new one; lint and
the site build pass. In the clone of sitting A the two git commands name the commit of the approved steering, and
after the runner's edit the one changed record. `TestBudget` measures 18725 of the 32768 bytes for the onboarder,
before 17162. No session has run with the new words.

## Expected size

No product line: a page, the spec and a test. `size: 1` is the least the form allows.

## Risks

- Whether a refresh now finds the wrong statement is shown by a run, not by a test. After the merge 0191 repeats
  11d and 11e.
- That run changes one file. It says little about a refresh after hundreds of commits, where the onboarder reads
  many files.
