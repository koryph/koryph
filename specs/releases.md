<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Releases: automated, provable, and easy to take

Inherits: the Owner, Contributor, Agent, Project, Remote and Maintainer actors, P1, P2 and N1
to N5 of [project](project.md). It changes P3 there and UC2, UC8, F9 and F20 of
[engine](engine.md); [what changes elsewhere](#what-changes-elsewhere) lists each.

## Problem

koryph is public. A release is cut by hand from the owner's machine, nothing lets a stranger
check where a release came from, a project learns of a newer koryph only by looking, and moving
to it is hand-editing two files. The same holds for every project koryph manages.

## Actors

| Actor       | What they want from this feature                                                    |
| ----------- | ----------------------------------------------------------------------------------- |
| Owner       | To decide each release and its version, with the mechanics automated                |
| Contributor | To learn that a newer koryph exists and move the project to it in one step          |
| Consumer    | Anyone taking a release: to check where it came from and who approved what is in it |
| Maintainer  | To release koryph the way every project it manages is released                      |

```mermaid
flowchart LR
  O[owner starts the release<br/>on the remote] --> C[workflow calculates the version<br/>and notes; changes nothing]
  C --> A{owner approves<br/>that version?}
  A -- no --> X[nothing changed]
  A -- yes --> R[release commit: VERSION, changelog<br/>tag, published release]
  R --> P[source archive signed keylessly,<br/>in the public transparency log]
  P --> V[consumer verifies]
  R --> K[koryph outdated: a newer release exists]
  K --> U[koryph upgrade on a plan branch:<br/>flake input and lock rewritten]
```

## Use cases

### UC1 Release from the remote, with the owner's approval

- **Actor:** owner.
- **Goal:** a new version is tagged and published with its notes and its signed source archive.
- **Preconditions:** the project has the release workflow (UC3); the remote is GitHub, the only
  platform for now.
- **Criteria:** AC1 to AC5.
- **Main flow:**
  1. The owner starts the release workflow on the remote, with a version or without one. A
     version the owner gives may be any semantic version greater than the last release,
     a pre-release such as `0.3.0-rc.1` included.
  2. koryph calculates the version from the Conventional Commit subjects since the last
     release tag, unless the owner gave one (F1). It shows the version and the release notes
     and changes nothing.
  3. The owner approves that version in the remote's protected environment.
  4. The workflow commits `VERSION` and `CHANGELOG.md` to the main branch in one commit, tags
     that commit `v<version>`, and publishes the release on the remote with the notes and the
     source archive.
  5. The workflow signs the archive, and the signature is published with the release (F3).
- **Extensions:**
  - 1a. A version that is not a semantic version, is not greater than the last release or already
    has a tag: refused before step 3, and nothing changes.
  - 2a. No version given and no commit since the last release would change the version: the
    workflow stops and says so.
  - 2b. No version given and the project has no release tag: the workflow stops and asks
    for a version.
  - 3a. The owner rejects: nothing changes. To release another version, the owner starts
    again and names it.
  - 4a. The main branch moved after step 2: refused, and nothing is published.
  - 4b. The remote refuses the commit or the tag: the workflow fails with nothing published.
  - 4c. The workflow fails after the tag is on the remote: running it again for that version
    finishes the release and repeats nothing already done.
  - Someone other than the owner starts it: step 3 still waits for the owner.

### UC2 Check where a release came from

- **Actor:** consumer.
- **Goal:** the consumer knows the release was built by the project's release workflow from
  the tagged commit, and that what is in it was approved by the owner.
- **Preconditions:** UC1.
- **Criteria:** AC6, AC7.
- **Main flow:**
  1. The consumer follows the project's verification page.
  2. One command checks the archive against its signature and the public transparency log:
     the repository and the workflow that signed it. A second prints the commit the archive
     was made from, which is the tagged one.
  3. One command checks that each plan's approval and done commit up to the tag is signed by
     a key in `trust/approvers`.
- **Extensions:**
  - 2a. The archive was changed, or was built elsewhere: the check fails.
  - 3a. A workflow commit is unsigned or signed by another key: the check names it.

### UC3 Put the release workflow into a project

- **Actor:** owner.
- **Goal:** the project can be released as in UC1.
- **Preconditions:** [engine](engine.md) UC1.
- **Criteria:** AC8, AC9.
- **Main flow:**
  1. On a plan's branch, the owner runs `koryph release init`.
  2. koryph writes the one workflow file the remote needs. It holds no release logic: it
     checks out the project, enters its dev shell and hands over to `koryph release next`,
     which shows the version and the notes, and after the approval to
     `koryph release publish`, which makes the release (F5).
  3. koryph prints what only the owner can set on the remote: the protected environment and
     its approver, and the rule that lets the workflow push the release commit.
  4. The plan is merged like any change.
- **Extensions:**
  - 1a. On the main branch: refused; the file is tracked and goes through a plan.
  - 2a. The file exists and is what koryph writes: nothing changes.
  - 2b. The file exists and differs: koryph replaces it.
  - A project without the file: nothing of this spec applies to it, and
    `koryph release <version>` still releases it ([engine](engine.md) UC8). With the file,
    that command is refused and names the workflow.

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

- **F1 Owner's decision** (UC1; AC1, AC2, AC5). A release happens only after the owner
  approved its version on the remote. The owner may name any version greater than the last
  release, by semantic versioning's order, in which a pre-release comes before its release.
  Otherwise koryph calculates it from the commit subjects since the last release that is
  not a pre-release: a breaking change (`!` after the type, or a `BREAKING CHANGE:` footer) gives the next
  major version, or the next minor one while the version is below 1.0.0; a `feat` gives the
  next minor; a `fix` the next patch; other types give no release. The release is made the
  same way for either.
- **F2 Release commit** (UC1; AC3). The release commit changes `VERSION` and `CHANGELOG.md`
  and nothing else. Those two files may change on the main branch without a plan, by the
  release workflow alone.
- **F3 Provenance** (UC1, UC2; AC4, AC6). The workflow makes the source archive from the tag
  and signs it with Sigstore's cosign, keylessly, as the workflow's own identity. The
  signature is published with the release and is in the public transparency log; the
  archive carries the tagged commit's id. No signing key is stored on the remote.
- **F4 What is signed by people** (UC2; AC7). A plan's approval and its done commit stay
  signed by an approver's key, as today. Other commits are not signed: the signed done commit
  covers each commit beneath it. Every commit an agent made names the agent in a trailer.

### In a project

- **F5 One tracked file** (UC3; AC8, AC9). The workflow file is the only file of this feature
  a project tracks. The release steps and the signing come from the project's
  pinned koryph and are not tracked. The signing tool is fetched where the workflow runs, not
  into the dev shell.
- **F6 Doctor** (UC3; AC9). Where the workflow file exists, `koryph doctor` reports one that
  differs from what this koryph writes.

### Taking a release

- **F7 Release check** (UC4, UC5; AC10, AC11). `koryph outdated`, `koryph upgrade` and `koryph stats`
  learn koryph's releases from its repository's tags, through `git`, at the address linked into
  the binary at build, which a fork's build can change. The binary still holds no
  network client.
- **F8 Upgrade writes and commits** (UC5; AC12 to AC14). `koryph upgrade` writes `flake.nix`
  and `flake.lock` and commits them, and only them, through the project's hooks.

### What a consumer reads

- **F9 Verification page** (UC2; AC6, AC7). The project's site has a page giving the commands
  of UC2 and what each proves.
- **F10 How koryph is built** (UC2). The site says that agents write the code, another
  harness reviews it, and the owner approves each plan and signs each merge.
- **F11 Verified on the remote** (UC2). The owner's signing key is registered with the
  remote, so the signed commits show as verified there. The owner does this.

## Non-functional requirements

| Id  | Category      | Requirement                                                                       | Observed by            | Gate |
| --- | ------------- | --------------------------------------------------------------------------------- | ---------------------- | ---- |
| N1  | Security      | The remote holds no long-lived signing key for releases                           | the review of the plan | no   |
| N2  | Security      | The binary holds no network client ([engine](engine.md) N6 stands)                | the release audit      | no   |
| N3  | Reliability   | A release run again for the same version repeats nothing done and finishes        | to be measured: UC1 4c | no   |
| N4  | Observability | A release's record is public: the release commit, the tag and the signature's log | the verification page  | no   |

## What changes elsewhere

- [project](project.md) P3: a project tracks one file of koryph's, the release workflow, and
  only when its owner ran UC3.
- [engine](engine.md) UC8 and F20: a project with the release workflow is released by UC1;
  the tag is made by the workflow after the owner's approval, not signed with the owner's
  key. `koryph release <version>` stays for a project without it and is refused in one with it.
- [engine](engine.md) F9: `koryph outdated` and `koryph upgrade` also run `git` against
  another machine, and `koryph upgrade` runs `nix`, which fetches the release.
- [engine](engine.md) UC2: step 1 is done by `koryph upgrade`.

## Acceptance criteria

- [ ] AC1: a release started without a version shows the calculated version and notes and
  waits; rejected, it leaves the main branch, the tags and the releases as they were.
- [ ] AC2: a release started with a version releases that version; one not greater than the
  last release, or already tagged, is refused before the approval.
- [ ] AC3: the release commit changes `VERSION` and `CHANGELOG.md` only, and the tag names
  it.
- [ ] AC4: a published release carries its notes, its source archive and the archive's
  signature, whose certificate names the repository and the workflow; the archive names the
  tagged commit.
- [ ] AC5: with no commit since the last release that changes the version, a release started
  without a version stops and says so.
- [ ] AC6: the verification page's signature command passes on a published release and
  fails on a changed archive.
- [ ] AC7: the verification page's history command passes on the main branch and names an
  unsigned or wrongly signed approval or done commit.
- [ ] AC8: `koryph release init` on a plan's branch writes the workflow file, a second run
  changes nothing, and on the main branch it is refused.
- [ ] AC9: `koryph doctor` passes with the workflow file as written and with none, and
  reports a changed one.
- [x] AC10: `koryph outdated` prints the running version, the newest release and whether a
  newer one exists; with the repository unreachable it is refused.
- [x] AC11: `go list -deps` still shows no `net/http`.
- [x] AC12: `koryph upgrade` on a plan's branch rewrites the flake input to the newest
  release, updates the lock for that input only and commits the two files alone.
- [x] AC13: `koryph upgrade <version>` takes that version; a version with no release, and a
  run on the main branch, are refused with no file changed.
- [x] AC14: at the release already taken, `koryph upgrade` says so and changes nothing.

## Out of scope

- Remotes other than GitHub.
- Built binaries in a release: it carries the source archive only.
- Signing every commit, and signing with Sigstore outside a release.
- semantic-release and other release tools: koryph calculates the version and makes the
  release itself.
- Package-manager builds outside Nix.
- Checking for a newer koryph without being asked.
