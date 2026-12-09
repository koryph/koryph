<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Verify a release

A koryph release is a tag, `v<version>`, signed by the owner. A project takes it as a flake
input that `flake.lock` pins. Two checks show that the project's lock pins the signed tag's
source.

```mermaid
flowchart LR
  T[the signed tag] -->|ssh-keygen -Y verify<br/>against trust/approvers| C[the tagged commit]
  C -->|nix flake prefetch:<br/>rev and NAR hash| L[the project's flake.lock]
```

`<tag>` below is the release's tag, as the project's flake input names it.

## The tag

In a clone of koryph's repository, with the tag's signature and the rest of the tag object in
temporary files:

```sh
t=$(mktemp -d)
git show <tag>:trust/approvers >"$t/signers"
git cat-file tag <tag> >"$t/tag"
sed '/^-----BEGIN SSH SIGNATURE-----$/,$d' "$t/tag" >"$t/payload"
sed -n '/^-----BEGIN SSH SIGNATURE-----$/,$p' "$t/tag" >"$t/signature"
signer=$(ssh-keygen -Y find-principals -f "$t/signers" -s "$t/signature")
ssh-keygen -Y verify -f "$t/signers" -I "$signer" -n git -s "$t/signature" <"$t/payload"
```

The last command exits 0 and prints
`Good "git" signature for <email> with <type> key SHA256:<fingerprint>` when a key the tag's
[trust list](../dev/security.md#trust-lists) names signed the tag as it is; any other outcome is a
failure. It shows which key signed, not whose key it is: compare the fingerprint with one you
trust from outside the repository.

## The pinned source

In the same clone:

```sh
nix flake prefetch --json "git+file://$PWD?ref=refs/tags/<tag>"
```

Compare its `locked.rev` and `hash` with the `rev` and `narHash` of koryph's input in your
project's `flake.lock`. The check passes when both are equal; a difference in either is a
failure. Nix checks the `narHash` each time it fetches the input.

## The source archive

**Status:** planned. Each release publishes a source archive signed keylessly in a public
transparency log, with one command that checks the archive's signature and one that checks the
signatures of every plan's approval and done commit up to the tag
([releases](../../specs/releases.md)).
