---
issue: none
spec: specs/engine.md
status: draft
size: 15
files:
  - docs/decisions/*
  - plans/*
verify:
  - make lint
  - make test
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0034: A tree fit to publish, then one clean public commit

koryph goes public ([decision 0004](../docs/decisions/0004-engine.md)), and neither its tree nor
its history may name a project that consumes it. Two decision records and nine plans do, and so
does the history, which also holds tracker ids and another project's files. Covers AC13 of the
[spec](../specs/engine.md). Runs before the engine work, so that work lands in public history
with its review records.

## Steps

```mermaid
flowchart LR
  S[this plan: scrub the tree,<br/>drop completed plans] --> M[merged and pushed<br/>to the private origin]
  M --> A[owner: private origin<br/>becomes the archive]
  A --> C[owner: one signed commit<br/>of main's tree]
  C --> P[owner: push to a new<br/>public koryph/koryph]
```

1. **Decision records.** `docs/decisions/0001-reboot.md` and `0003-project-assets.md` say "a
   pilot project" wherever they name one. Nothing else in them changes.
2. **Completed plans.** Every plan with `status: done` is deleted (28 files, about 1,970 lines).
   Their commits and review notes do not survive the snapshot, and the specs, decisions and
   docs own every fact that is still true. The private archive keeps them.
3. **Draft plans.** The three drafts that link to a deleted plan lose the link and keep the
   sentence; 0018 says its branch is in the private archive.
4. **Check.** `git grep -i` for each project name the owner gives the supervisor prints
   nothing, in the tree and in this branch's commit messages.

## After the merge (owner)

No plan may be approved and unmerged when this runs.

1. Push `main` to the private origin, then rename that repository on GitHub (for example to
   `koryph-archive`); it stays private and keeps the history, the tags and
   `plan/0018-review-bindings`.

2. Create an empty public `koryph/koryph`. Locally point `archive` at the renamed repository
   and `origin` at the new one.

3. Make one signed commit of `main`'s tree and move `main` to it (`git commit-tree` runs no
   hooks, and the tree does not change, so the checkout stays clean):

   ```sh
   git branch pre-public main
   c=$(git -c gpg.format=ssh commit-tree -S 'main^{tree}' -m "chore: koryph, public from here")
   git update-ref refs/heads/main "$c"
   ```

4. Repeat step 4's check on `git log main`, then push: `make push`, or `git push origin main`
   if it refuses a first commit.

5. Delete the local tags once the archive holds them. The first public release is the engine's.

## Expected size

About 15 lines changed in the decision records and drafts; about 1,970 removed.

## Risks

- **Review history restarts.** Records of the 28 completed plans are reachable only in the
  archive. The records that matter for the engine start after this.
- **A name survives outside the grep** (an image, an encoded string). The tree holds only
  text, and step 4 runs on the final commit.
- **The owner's email and signing key are public** in file headers and `trust/approvers`. They
  are the owner's to keep or change before step 3.
