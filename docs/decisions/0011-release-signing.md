<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0011: A release is signed on its tag's push, in koryph's repository only

**Date:** 2026-12-21 · **Status:** accepted (owner, 2026-12-21). Behaviour is in
[releases](../../specs/releases.md) UC1, F3, F12 to F14.

## Context

A koryph release was a tag the owner signs, with nothing a stranger could check a downloaded file
against. The releases spec planned a release made and tagged by a workflow after the owner's
approval on the remote, installed into every project by `koryph release init`.

## Decided by the owner

| Choice                                                                                    | Instead of                                                | Why                                                                                                                                       |
| ----------------------------------------------------------------------------------------- | --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| The owner signs and pushes the tag with `koryph release`; a workflow publishes from it    | a workflow that calculates, tags and commits the release  | The owner's key stays the one decision; the workflow writes no ref                                                                        |
| The workflow signs the source archive keylessly with Sigstore's cosign, in the public log | a signing key stored on the remote; no archive signature  | No long-lived key to keep or leak; anyone can check the archive without koryph                                                            |
| koryph's own repository only; an optional capability for public projects later            | a workflow file `koryph release init` writes in a project | A private project has no stranger to prove anything to, and a tracked file of koryph's would break [project](../../specs/project.md) P3   |
| `main` and the tags protected by rulesets, releases immutable, set by the owner           | the workflow's checks alone                               | The token that publishes a release may also write refs; only the remote can stop `main`, a tag or a published release being changed by it |

## Consequences

- One workflow and one script in koryph's repository, against [0001](0001-reboot.md): no new
  command, gate or orchestration in the binary; `koryph release` and `koryph release next` are
  unchanged.
- The trust in `trust/approvers` at the tagged commit is the trust in `main`'s governance.

## Revisit when

- A project koryph manages is released publicly and wants the same.
- GitHub or Sigstore change what a certificate of a workflow names.
