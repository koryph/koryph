<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Releases: provable, and easy to take

Inherits: the Owner, Contributor, Agent, Project, Remote and Maintainer actors, P1, P2 and N1
to N5 of [project](project.md). It changes UC2 and F9 of [engine](engine.md);
[what changes elsewhere](#what-changes-elsewhere) lists each. UC1, UC2, UC3, F1 to F6, F12 to F14,
AC1 to AC9 and AC15 as they stand are the owner's decisions of 2026-12-21: the release is signed on
the tag's push, for koryph's own repository only, with the remote's tag ruleset and immutable
releases on ([decision 0011](../docs/decisions/0011-release-signing.md)).

## Problem

koryph is public. A release is a tag the owner signs, and nothing published with it lets a
stranger check a file they downloaded. A project learns of a newer koryph only by looking, and
moving to it is hand-editing two files.

## Actors

| Actor       | What they want from this feature                                                    |
| ----------- | ----------------------------------------------------------------------------------- |
| Owner       | To decide each release and its version, with the publication automated              |
| Contributor | To learn that a newer koryph exists and move the project to it in one step          |
| Consumer    | Anyone taking a release: to check where it came from and who approved what is in it |

```mermaid
flowchart LR
  N[owner: koryph release next,<br/>a plan sets VERSION] --> T[koryph release version:<br/>the owner's signed tag]
  T --> C[workflow checks the tag<br/>against trust/approvers]
  C --> R[source archive signed keylessly,<br/>in the public transparency log]
  R --> P[published release:<br/>notes, archive, bundle]
  P --> V[consumer verifies]
  P --> K[koryph outdated: a newer release exists]
  K --> U[koryph upgrade on a plan's branch:<br/>flake input and lock rewritten]
```

## Use cases

### UC1 Publish a release of koryph from the owner's signed tag

- **Actor:** owner.
- **Goal:** the release is published on the remote with its notes, its source archive and the
  archive's signature.
- **Preconditions:** koryph's own repository, on GitHub, the only platform for now. Its rulesets
  let only repository admins update or delete `main` and create, move or delete a `v*` tag, and its
  releases are immutable once published; the owner sets all of it.
- **Criteria:** AC1, AC2, AC4, AC5, AC15.
- **Main flow:**
  1. The owner runs `koryph release next`, with a version or without one, which shows the version
     and the notes and changes nothing (F1). A plan sets `VERSION` to it, and is merged and pushed.
  2. The owner runs `koryph release <version>`, which signs the tag `v<version>` and pushes it
     ([engine](engine.md) UC8).
  3. The tag starts the release workflow, which checks the tag (F12).
  4. It makes the source archive from the tagged commit and signs it (F3).
  5. It publishes the release with the notes (F13), the archive and the signature.
- **Extensions:**
  - 1a. A version that is not a semantic version, is not greater than the last release or already
    has a tag: refused.
  - 1b. No version given and no commit since the last release would change the version, or the
    project has no release tag: it stops and asks for a version.
  - 3a. The tag fails a check of F12: the workflow fails, and nothing is signed or published.
  - 3b. The release is published already: the workflow says so, and signs and changes nothing
    (F14).
  - 5b. An earlier run left a draft: it is replaced, and the tag stays.
  - 5c. The workflow fails: run again, it finishes and repeats nothing published.
  - The owner runs the workflow by hand, from the main branch, with an existing tag: it does all
    but step 5, and its certificate names the main branch and a run by hand.

### UC2 Check where a release came from

- **Actor:** consumer.
- **Goal:** the consumer knows the archive was made by koryph's release workflow from the commit
  the owner's signed tag names.
- **Preconditions:** UC1.
- **Criteria:** AC6.
- **Main flow:**
  1. The consumer follows the project's verification page.
  2. One command checks the archive against its bundle and the public transparency log: the
     repository, the workflow, the tag, the commit its run was at, and that a tag's push started it.
     The archive's commit id is the workflow's signed statement of the commit it was made from, which
     the owner's signed tag must name.
  3. Later: one command that checks each plan's approval and done commit up to the tag. Which key
     counts depends on `[autonomy]` and the trust lists at each record's `Base:`, which only
     koryph's push check applies ([engine](engine.md) F14).
- **Extensions:**
  - 2a. The archive was changed, or was signed elsewhere: the check fails.

### UC3 Later: an optional signing capability for a public project

A project that koryph manages and that is released publicly may later take the same release
workflow from koryph, as an option; a private project never needs it. Until then nothing of this
spec applies to another project, and `koryph release <version>` releases it
([engine](engine.md) UC8). Criteria AC8 and AC9 wait for it.

### UC4 Learn that a newer koryph exists

- **Actor:** contributor.
- **Goal:** the contributor knows the running version, the newest release and whether they
  differ.
- **Preconditions:** none.
- **Criteria:** AC10, AC11.
- **Main flow:**
  1. The contributor runs `koryph outdated`.
  2. koryph asks koryph's repository for its release tags, through `git`.
  3. It prints the running version, the newest release, and whether a newer one exists.
- **Extensions:**
  - 2a. The repository cannot be reached: refused, saying so.
  - 3a. A development build: it prints the newest release and that this build has no release
    to compare.
  - 3b. Tags that are not `v<semantic version>`, and pre-releases, are ignored.
  - It exits 0 whether or not a newer release exists.
  - Entering the dev shell and `koryph doctor` never run this check.

### UC5 Move a project to a newer koryph

- **Actor:** contributor, on a plan's branch.
- **Goal:** the project's flake takes the chosen release, ready to commit.
- **Preconditions:** [engine](engine.md) UC1; the project's flake names koryph at a release
  tag.
- **Criteria:** AC12 to AC14.
- **Main flow:**
  1. The contributor runs `koryph upgrade`, with a version or without one.
  2. koryph finds the newest release as in UC4 unless a version was given.
  3. koryph rewrites the flake input to that tag, updates the lock for that input alone and
     commits the two files, with the subject `build(deps): koryph v<old> to v<new>`.
  4. The plan is reviewed and merged like any change. The next dev-shell entry rewrites
     `.koryph/` ([engine](engine.md) UC2).
- **Extensions:**
  - 1a. On the main branch: refused.
  - 2a. The repository cannot be reached, or the version has no release: refused, and no file
    changes.
  - 3a. The flake does not name koryph at a release tag: refused, saying what to edit.
  - 3b. The project is already at that release: it says so and changes nothing.
  - 3c. `flake.nix` or `flake.lock` has uncommitted changes: refused.
  - 3d. The lock cannot be updated, or the commit is refused: both files are put back as
    they were.
  - 3e. An older version, when named: allowed.

## Functional requirements

### Releasing

- **F1 The owner's decision** (UC1; AC1, AC2, AC5). A release happens only when the owner's
  signed tag reaches the remote ([engine](engine.md) F20). `koryph release next` gives the owner
  its version: one the owner names may be any semantic version without build metadata that is
  greater than the last release, by semantic versioning's order, in which a pre-release comes
  before its release. Otherwise it calculates it
  from the commit subjects since the last release that is not a pre-release: a breaking change
  (`!` after the type, or a `BREAKING CHANGE:` footer) gives the next major version, or the next
  minor one while the version is below 1.0.0; a `feat` gives the next minor; a `fix` the next
  patch; other types give no release. It changes nothing.
- **F2 Release commit.** Removed 2026-12-21: there is no release commit. `VERSION` changes by a
  plan, and the notes are kept in no file (F13).
- **F3 Provenance** (UC1, UC2; AC4, AC6). The release workflow makes the source archive from the
  tagged commit with `git archive`, so the archive carries that commit's id, and signs it with
  Sigstore's cosign, keylessly, as the workflow's own identity: the certificate names the
  repository, the workflow file and the tag. The archive and its bundle are published with the
  release, and the signature is in the public transparency log. No signing key is stored on the
  remote.
- **F4 What is signed by people** (UC2). The release tag is signed by an approver's key
  ([engine](engine.md) F20); each plan's approval and done commit by a key that counts
  ([engine](engine.md) F14). Other commits are not signed: the signed done commit covers each commit
  beneath it. Every commit an agent made names the agent in a trailer.
- **F12 The tag first** (UC1; AC15). Before anything is signed, the workflow requires: a run
  started by the tag's push, at the tag's commit, or by hand from the main branch; an annotated tag
  whose signed name is the tag's own; a signature that verifies against `trust/approvers` as the
  tagged commit holds it; that commit in the main branch's history, with `VERSION` there equal to
  the tag's version. That this `trust/approvers` passed koryph's approval rules rests on the main
  branch's governance, not on the check: the main branch is pushed by `koryph push`, whose pre-push
  guard requires each plan's commits to end in a done commit signed by a key that counts, and the
  repository's one collaborator is its admin, the owner. Before publishing, the tag on the remote
  must still be the object checked.
- **F13 Notes** (UC1; AC4). The notes have one source: `koryph release next` at the tagged commit,
  with the lowest Orca version of [orca](orca.md) F17 and links to the upgrade and verification
  pages. No file holds them.
- **F14 Safe to repeat** (UC1; AC15). The workflow never creates, moves or deletes a tag on the
  remote, and never pushes. It asks first whether the release is published; if it is, it signs and
  changes nothing, and an answer that is neither published, draft nor absent stops it. It replaces
  an earlier run's draft, and attaches both files to a draft before the release is published. Run
  by hand, it does all but publish.

### In a project

- **F5 One tracked file.** Later, with UC3.
- **F6 Doctor.** Later, with UC3.

### Taking a release

- **F7 Release check** (UC4, UC5; AC10, AC11). `koryph outdated`, `koryph upgrade` and `koryph stats`
  learn koryph's releases from its repository's tags, through `git`, at the address linked into
  the binary at build, which a fork's build can change. The binary still holds no
  network client.
- **F8 Upgrade writes and commits** (UC5; AC12 to AC14). `koryph upgrade` writes `flake.nix`
  and `flake.lock` and commits them, and only them, through the project's hooks.

### What a consumer reads

- **F9 Verification page** (UC2; AC6). The site has a page giving the commands of UC2 and what
  each proves.
- **F10 How koryph is built** (UC2). The site says that agents write the code, another
  harness reviews it, a plan's approval and merge are signed by the owner's key or, where
  `[autonomy]` delegates them, a delegate's, and the owner signs each release tag.
- **F11 Verified on the remote** (UC2). The owner's signing key is registered with the
  remote, so the signed commits show as verified there. The owner does this.

## Non-functional requirements

| Id  | Category      | Requirement                                                                      | Observed by            | Gate |
| --- | ------------- | -------------------------------------------------------------------------------- | ---------------------- | ---- |
| N1  | Security      | The remote holds no long-lived signing key for releases                          | the review of the plan | no   |
| N2  | Security      | The binary holds no network client ([engine](engine.md) N6 stands)               | the release audit      | no   |
| N3  | Reliability   | The release workflow run again for the same tag repeats nothing done             | AC15                   | no   |
| N4  | Observability | A release's record is public: the tag, the release and the signature's log entry | the verification page  | no   |

## What changes elsewhere

- [engine](engine.md) F9: `koryph outdated` and `koryph upgrade` also run `git` against
  another machine, and `koryph upgrade` runs `nix`, which fetches the release.
- [engine](engine.md) UC2: step 1 is done by `koryph upgrade`.

## Acceptance criteria

- [ ] AC1: `koryph release next` without a version prints the calculated version and the notes and
  changes nothing.
- [ ] AC2: `koryph release next <version>` takes that version; one not greater than the last
  release, or already tagged, is refused.
- AC3: removed 2026-12-21, with F2.
- [ ] AC4: a published release carries its notes, its source archive and the archive's bundle,
  whose certificate names the repository, the workflow and the tag; the archive names the tagged
  commit.
- [ ] AC5: with no commit since the last release that changes the version, `koryph release next`
  without a version stops and asks for one.
- [ ] AC6: the verification page's archive command passes on a published release and fails on a
  changed archive.
- AC7: later, with UC2 step 3.
- AC8 and AC9: later, with UC3.
- [x] AC10: `koryph outdated` prints the running version, the newest release and whether a
  newer one exists; with the repository unreachable it is refused.
- [x] AC11: `go list -deps` still shows no `net/http`.
- [x] AC12: `koryph upgrade` on a plan's branch rewrites the flake input to the newest
  release, updates the lock for that input only and commits the two files alone.
- [x] AC13: `koryph upgrade <version>` takes that version; a version with no release, and a
  run on the main branch, are refused with no file changed.
- [x] AC14: at the release already taken, `koryph upgrade` says so and changes nothing.
- [ ] AC15: the tag check passes a tag the owner signed on the main branch and fails, writing
  nothing for the signing job, on an unlisted key, an unsigned tag, a `VERSION` that differs, a
  commit off the main branch, a tag signed under another name, a push that named another commit
  and a run by hand from another ref; run again on a published release, the workflow signs and
  changes nothing; run by hand, it publishes nothing.

## Out of scope

- Remotes other than GitHub.
- Built binaries in a release: it carries the source archive only.
- Signing every commit, and signing with Sigstore outside a release.
- semantic-release and other release tools: koryph calculates the version itself.
- Package-manager builds outside Nix.
- Checking for a newer koryph without being asked.
- A release workflow in another project, until UC3.
