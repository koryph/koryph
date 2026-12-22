<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Verify a release

A koryph release is a tag, `v<version>`, signed by the owner. A project takes it as a flake
input that `flake.lock` pins. Two checks show that the project's lock pins the signed tag's
source. From 1.2.0 a third checks the source archive a release publishes.

```mermaid
flowchart LR
  T[the signed tag] -->|ssh-keygen -Y verify<br/>against trust/approvers| C[the tagged commit]
  C -->|nix flake prefetch:<br/>rev and NAR hash| L[the project's flake.lock]
  C -->|release workflow: git archive,<br/>cosign sign-blob| A[the signed archive]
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
for signer in $(ssh-keygen -Y find-principals -f "$t/signers" -s "$t/signature"); do
  ssh-keygen -Y verify -f "$t/signers" -I "$signer" -n git -s "$t/signature" <"$t/payload" && break
done
sed '/^$/q' "$t/payload" | grep -E '^(object|tag) '
```

The check passes when one verification prints
`Good "git" signature for <email> with <type> key SHA256:<fingerprint>`, which means a key the
tag's [trust list](../dev/security.md#trust-lists) names signed the tag as it is, and the signed
`tag` line names `<tag>`; anything else is a failure. The signed `object` line is the tagged
commit. The check shows which key signed, not whose key it is: compare the fingerprint with one
you trust from outside the repository.

## The pinned source

In the same clone:

```sh
nix flake prefetch --json "git+file://$PWD?ref=refs/tags/<tag>"
```

Nix resolves the tag again, so compare its `locked.rev` with the signed `object` id as well as
with the `rev` of koryph's input in your project's `flake.lock`, and its `hash` with that input's
`narHash`. The check passes when all are equal; any difference is a failure. Nix checks the `narHash` each time it fetches the input.

## The source archive

From 1.2.0, each release publishes `koryph-<version>.tar.gz`, made by `git archive` from the tagged commit, and
`koryph-<version>.tar.gz.sigstore.json`, its Sigstore bundle, signed keylessly by koryph's release workflow
([releases](../../specs/releases.md) F3). With [cosign](https://docs.sigstore.dev/cosign/system_config/installation/)
3.1.6 or later (earlier versions have known verification bypasses), `<version>` without its `v`, and `<commit>` the
signed `object` line's id from [the tag](#the-tag), once that check has passed:

```sh
v=<version>
commit=<commit>
a=koryph-$v.tar.gz
curl -fLO "https://github.com/koryph/koryph/releases/download/v$v/$a" &&
  curl -fLO "https://github.com/koryph/koryph/releases/download/v$v/$a.sigstore.json" &&
  test "$(gzip -dc "$a" | git get-tar-commit-id)" = "$commit" &&
  cosign verify-blob "$a" --bundle "$a.sigstore.json" \
    --certificate-identity "https://github.com/koryph/koryph/.github/workflows/release.yml@refs/tags/v$v" \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    --certificate-github-workflow-sha "$commit" --certificate-github-workflow-trigger push
```

The check passes when the commands exit 0 and cosign prints `Verified OK`: both files were downloaded, and the
commit id in the archive is the signed tag's. Anything else is a failure. The archive is then what koryph's release
workflow signed, in a run that the push of the tag `v<version>` started at that commit; the commit id in the
archive is the workflow's signed statement, and the owner's signed tag names the same commit. It proves where the
archive came from, not that its code is right.
