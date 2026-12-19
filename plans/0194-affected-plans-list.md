---
issue: none
spec: specs/onboarding.md
status: approved
size: 1
files:
  - assets/roles/designer.md
  - assets/roles/onboarder.md
  - assets/roles/steward.md
  - internal/cli/roles_test.go
  - specs/onboarding.md
skills: []
verify:
  - make lint
  - make site-build
  - git grep -n 'reports the open plans' -- specs/onboarding.md; test $? -eq 1
  - o=$(go test -count=1 -v -run '^(TestRoleLinks|TestBudget)$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }; test "$(printf '%s\n' "$o" | grep -cE -e '--- PASS[:] TestRoleLinks/the_(designer_names_the_plans|designer_reports_the_list|designer_shows_the_page|onboarder_shows_the_page|steward_quotes_the_plans)')" -eq 5
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0194: the list of affected plans goes into the commit

Run B of [0191](0191-onboarding-runs.md), on `0fdd22e`, passed every row but 13b. This plan changes the words of
three role pages and no code. Spec: UC5; AC10 and AC13. F5, F8 and AC13 say nothing else and stay.

| What the run showed                                                                                                                                                                                                                                                              | Here   |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 13b failed. The designer gave its list of affected plans in its pane alone, and the pane closes with the session. The steward read git and said that git holds no such list. When the runner gave it the list, it stated both plans rightly, but in its own words                | Step 1 |
| 10c passed, but the page committed was not the page shown: the pre-commit hook refused the approved page as not formatted, and the onboarder ran `koryph fmt` after the approval. Only the padding of a table changed. The designer can meet the same, since it shows a page too | Step 2 |

## Steps

Each step is one commit.

1. **The list in the commit.** Git is what the steward reads, and it outlives the pane.

   - **The designer's page, step 7:** "In the commit message's body, list each plan not `done` whose spec rests on
     a changed section, one line each, `- plans/<slug>.md: <reason>`, or say that none does", and last:
     "Committed or not, your report of an approved change holds the same list." The two replace the sentence that
     asks for the report alone.
   - **The steward's page, step 8:** "When it has ended, read the list of affected plans in the message body of its
     commit. Quote the list to the owner word for word, every line as it stands, before anything you add.
     Where it ended without such a commit, say so; when the change waits for a planner, ask the owner for the list in
     the designer's report and quote that." A dropped change has no list, and a change waits for a planner where
     `workflow.direct_on_main` does not list `specs/*`.
   - **UC5, steps 3 and 4** and a new extension 4a say the same.

2. **Format, then show.** The onboarder's step 5 and the designer's step 7 each say: "before each showing, format
   the page with `koryph fmt specs/project.md`". So a corrected page is formatted too, and the text the owner
   approves is the text committed.

`TestRoleLinks` has one row for each of the five sentences: four are new, and the designer's old row for its
report follows the new words.

## What was tried

In a throwaway clone, with the patch applied. The five rows fail on `main`'s pages and pass on the new ones. The
commit-msg hook checks the subject alone and limits no body: it took a message with such a list, with a line of 170
characters. Git reads no line of the list as a trailer, so the list cannot pass for a `Plan:` trailer.
`TestBudget` measures, before and after, of 32768 bytes:

| Role      | Before | After |
| --------- | ------ | ----- |
| designer  | 15351  | 15606 |
| onboarder | 17089  | 17162 |
| steward   | 9551   | 9827  |

## Expected size

No product line: pages, the spec and a test. `size: 1` is the least the form allows.

## Risks

- Whether the steward now quotes the list as it stands is shown by a run, not by a test. After the merge 0191
  repeats the rows its table names for the three pages: 10b, 10c, 12a to 12k, 13a and 13b, without the owner. There
  B7 gives the steward no list, so only the commit can. 10a stands. Rows 11a to 11e have not run yet, so sitting A
  takes the new candidate.
- The extension 4a has no recorded run: the fixtures let `specs/*` go straight to `main`.
