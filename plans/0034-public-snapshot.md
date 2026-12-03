---
issue: none
spec: specs/engine.md
status: approved
size: 25
files:
  - docs/decisions/*
  - plans/*
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0034: A tree and a history fit to publish

koryph goes public ([decision 0004](../docs/decisions/0004-engine.md)), and neither its tree nor
its history may name a project that consumes it. Two decision records and nine plans do, and so
do four commit messages and the older versions of those files. Covers AC13 of the
[spec](../specs/engine.md).

## Steps

```mermaid
flowchart LR
  S[this plan: the tree<br/>names no project] --> W[engine work continues;<br/>no commit names one]
  W --> R[at publication: rewrite history<br/>in a fresh copy, check it]
  R --> P[push the copy to a new<br/>public koryph/koryph]
  R --> A[the old repository<br/>becomes the private archive]
```

1. **The tree.** The two decision records and the nine plans say "a pilot project" (or "the
   pilot project's") wherever they name one, and "the pilot's tracker" for its tracker. Nothing
   else in them changes.
2. **Check.** `git grep -i` for each project name the owner gives the supervisor prints
   nothing.

## At publication

The owner, or the coordinating session if the owner's permissions then allow it. No plan may be
approved and unmerged.

1. In a fresh mirror clone outside the checkout, rewrite every commit with `git filter-repo`:
   `--replace-text` for file contents and `--replace-message` for commit messages, from a list
   of names kept outside the repository. Every commit, date and author survives; ids and
   signatures change, and the review notes are carried to the new ids.
2. Check the copy: `git log --all -p` names no project, the tree equals `main`'s tree at the
   same commit, and `make test` passes in it.
3. Push the copy to a new, empty, public `koryph/koryph`, never to the old repository: a host
   keeps force-pushed commits reachable by id. The old repository is renamed and stays private.
4. Tags are not carried. The first public release is the engine's, signed on the new history.

## Expected size

About 25 lines changed in eleven files.

## Risks

- **Signatures do not survive a rewrite.** Completed plans are not checked again, so only the
  record of who signed is lost; the archive keeps it.
- **A name survives outside the patterns** (a different spelling, an encoded string). Step 2 of
  the publication runs on the rewritten copy, case-insensitively.
- **The owner's email and signing key are public** in file headers and `trust/approvers`. They
  are the owner's to keep or change before publication.
