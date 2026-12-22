---
issue: none
spec: specs/releases.md
status: approved
size: 160
files:
  - .github/workflows/release.yml
  - .github/release-tag.sh
  - internal/cli/releasetag_test.go
  - docs/user/verify.md
  - docs/user/install.md
  - docs/dev/architecture.md
skills: []
verify:
  - make lint
  - make site-build
  - nix shell --inputs-from . nixpkgs#actionlint nixpkgs#shellcheck --command sh -c 'actionlint .github/workflows/release.yml && shellcheck -s sh .github/release-tag.sh'
  - |-
    o=$(go test -count=1 -v -run '^TestReleaseTagCheck$' ./internal/cli) || { printf '%s\n' "$o"; exit 1; }
    test "$(printf '%s\n' "$o" | grep -cE '^ +--- PASS: TestReleaseTagCheck/')" = 9
  - |-
    w=.github/workflows/release.yml
    # Every action pinned by a full commit id, with its version beside it.
    test -z "$(grep -E '^ *(- )?uses: ' "$w" | grep -vE '@[0-9a-f]{40} # v[0-9]')" || exit 1
    # Read-only by default; write and the OIDC token only in the job that signs and publishes.
    test "$(sed -n '/^permissions:/,/^$/p' "$w" | tr -d ' \n')" = 'permissions:contents:read' || exit 1
    test "$(sed -n '/^  release:/,$p' "$w" | grep -cE '^      (contents: write|id-token: write)')" = 2 || exit 1
    test "$(grep -cE 'contents: write|id-token: write' "$w")" = 2 || exit 1
    # The tag check runs first, and the remote's tags are never written.
    grep -Fq 'run: git show "$GITHUB_SHA:.github/release-tag.sh"' "$w" && grep -Fq -- '--verify-tag' "$w" || exit 1
    ! grep -nE 'git push|--cleanup-tag|git tag -[afs]|update-ref|--draft' "$w"
  - |-
    p=docs/user/verify.md
    ! grep -n 'Status:\*\* planned' "$p" || exit 1
    for s in 'cosign verify-blob' '3.1.6 or later' '--certificate-oidc-issuer https://token.actions.githubusercontent.com' \
      '.github/workflows/release.yml@refs/tags/v$v' '--certificate-github-workflow-trigger push' 'git get-tar-commit-id'; do
      grep -Fq -- "$s" "$p" || { echo "verify.md lacks $s"; exit 1; }
    done
  - grep -Fq 'koryph release next' docs/user/install.md && grep -Fq '| E32 |' docs/dev/architecture.md
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0212: a signed source archive for each koryph release

A koryph release is a tag the owner signs. Nothing published with it lets a stranger check a file they downloaded,
and the repository has no GitHub release: `gh api repos/koryph/koryph/releases` is empty, and the tags run from
`v0.1.0` to `v1.1.0`. This plan adds one workflow to koryph's own repository. When the owner's signed tag arrives it
checks the tag, makes the source archive from the tagged commit, signs it keylessly with Sigstore's cosign and
publishes the GitHub release with the notes, the archive and its bundle. Spec: [releases](../specs/releases.md) UC1,
UC2, F1, F3, F9, F12 to F14, AC4, AC6, AC15; [project](../specs/project.md); decision
[0011](../docs/decisions/0011-release-signing.md). The spec, project and decision changes land on `main` before the
approval. Checked against `main` at `ce1e0c9`.

```mermaid
flowchart LR
  O[owner: plan sets VERSION,<br/>koryph release next shows the notes] --> T[koryph release version:<br/>signed tag pushed]
  T --> C[check job, read-only:<br/>release-tag.sh, the notes]
  C --> Q{published already?}
  Q -->|yes| E[nothing signed or changed]
  Q -->|draft or none| S[git archive, cosign sign-blob,<br/>verify-blob]
  S --> P[gh release create --verify-tag:<br/>draft, both files, published]
  P --> V[consumer: cosign verify-blob,<br/>git get-tar-commit-id]
```

## Decided before this plan

The owner, 2026-12-21:

- **Sign on tag push.** The owner still runs `koryph release <version>`, which signs and pushes the tag with their key
  ([engine](../specs/engine.md) UC8, F20). A GitHub workflow then makes the source archive from that tag, signs it
  keylessly with cosign and publishes the release with notes, archive and signature.
- **koryph's own repository only.** In the owner's words: "We will build an optional signing capability that koryph
  can install as a later item, but this is only relevent for publically released project (not private projects)."
  UC3 becomes that later item.
- **Both repository settings**, the tag ruleset and immutable releases, are a precondition
  ([below](#precondition-the-repository-settings)).
- **The notes come from `koryph release next`; the landing page is left as it is; the run by hand signs.**

What follows from them:

- **`koryph release next` stays, with two uses.** The owner reads it before the plan that sets `VERSION`, and the
  workflow takes the notes from it (F13). Nothing in the code goes unused: `release init` and `release publish` of UC3
  were never built, and no `CHANGELOG.md` exists. Its existing tests, `TestReleaseNextCalculates` and
  `TestReleaseNextRefuses`, prove AC1, AC2 and AC5; no new test of version or notes is added.
- **No release commit.** F2 and AC3 go.
- **UC2 step 3, the history command, goes to later.** koryph's own project delegates approval and merge, so its
  records are signed by keys of `trust/delegates`, counted by the rules `main` had at each record's `Base:`. A check by
  `trust/approvers` would fail koryph's own history, and a right one is the push guard's merge-record rule, which
  needs koryph itself.

## Precondition: the repository settings

The owner's, before the first tag this workflow runs on. First what is set:

```sh
gh api repos/koryph/koryph/rulesets --jq '.[] | .name + " " + .target + " " + .enforcement'
gh api repos/koryph/koryph/immutable-releases --jq .enabled
```

A ruleset that lets only repository admins create, move or delete a `v*` tag. `koryph release` pushes as the owner, an
admin; the workflow never writes a tag. The install page already asks for `v*` tags to be protected.

```sh
gh api -X POST repos/koryph/koryph/rulesets --input - <<'EOF'
{"name": "release tags", "target": "tag", "enforcement": "active",
 "conditions": {"ref_name": {"include": ["refs/tags/v*"], "exclude": []}},
 "rules": [{"type": "creation"}, {"type": "update"}, {"type": "deletion"}],
 "bypass_actors": [{"actor_id": 5, "actor_type": "RepositoryRole", "bypass_mode": "always"}]}
EOF
gh api -X PUT repos/koryph/koryph/immutable-releases
```

Then they are read back. The ruleset must cover exactly `refs/tags/v*`, hold the three rules and let only the admin
role bypass; immutable releases must be on:

```sh
id=$(gh api repos/koryph/koryph/rulesets --jq '.[] | select(.name == "release tags") | .id')
test "$(gh api "repos/koryph/koryph/rulesets/$id" --jq '[.target, .enforcement,
  (.conditions.ref_name.include | join(",")), (.conditions.ref_name.exclude | length | tostring),
  ([.rules[].type] | sort | join(",")),
  (.bypass_actors | map("\(.actor_type):\(.actor_id):\(.bypass_mode)") | join(","))] | join(" ")')" = \
  'tag active refs/tags/v* 0 creation,deletion,update RepositoryRole:5:always'
test "$(gh api repos/koryph/koryph/immutable-releases --jq .enabled)" = true
```

Immutable releases lock a published release's
files and its tag; a draft's files can still be attached, which is the order the workflow uses: GitHub's guidance is
to create the draft, attach every file, then publish
([immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)).
Actions' default token is read-only already (`default_workflow_permissions: read`), and no environment is needed: a
`release` environment limited to tags would also block the run by hand on `main`.

## Steps

Each step is one commit.

1. **The tag check**, `.github/release-tag.sh`, and its test, `internal/cli/releasetag_test.go`. The workflow runs
   the script as its own commit holds it, `git show "$GITHUB_SHA:.github/release-tag.sh"`, while the tag stays
   checked out: on a tag's push `GITHUB_SHA` is the tagged commit, and on a run by hand it is `main`'s, so an older
   tag such as `v1.1.0`, which lacks the script, can still be checked. The checkout's whole history holds both. The
   test runs the same file. Its text is [below](#the-files). In order it
   requires:

   - a run started by a push, or by hand from `refs/heads/main` only. GitHub lets a run by hand start from a tag
     ([events](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows)),
     which would get the tag's certificate identity;
   - an annotated tag whose signed `tag` header is `$TAG`, as the verification page checks it;
   - on a push, the tagged commit equal to `GITHUB_SHA`, the commit the push named and the one the certificate will
     name;
   - the commit in `origin/main`'s history, and `VERSION` there equal to the version;
   - a signature good for `trust/approvers` as that commit holds it: `git tag -v` with that file as the allowed
     signers, whose output must hold `Good "git" signature for`.

   It writes the tag object's id and the commit to `$GITHUB_OUTPUT`, and on any failure a line naming it and nothing
   else.

   What ancestry proves, and what it does not: the commit is in `main`'s history. That its `trust/approvers` passed
   koryph's approval rules rests on `main`'s governance: `main` is pushed by `koryph push`, by the owner or a delegate
   as `[autonomy]` allows, whose pre-push guard checks each plan's signed done commit, and the repository's one
   collaborator is the owner (F12). The ruleset keeps the tag itself the owner's.

   **The test** builds a disposable repository with `newRepo` and an `origin`, with `VERSION` 1.2.3 on `main`. It
   signs tags with the test keys through `git -c gpg.format=ssh -c user.signingkey=<key> tag -s`. It runs
   `sh <repository>/.github/release-tag.sh` with `TAG`, `GITHUB_EVENT_NAME`, `GITHUB_REF`, `GITHUB_SHA` and a fresh
   `GITHUB_OUTPUT`. Nine cases, each with its own line:

   | Case                                                                  | Expected                                                              |
   | --------------------------------------------------------------------- | --------------------------------------------------------------------- |
   | `v1.2.3` signed with `key` on `main`, pushed, `GITHUB_SHA` its commit | exit 0; the output file holds `object=<tag id>` and `commit=<commit>` |
   | the same, run by hand from `refs/heads/main`                          | exit 0                                                                |
   | `v1.2.3` signed with `delegate`, a key not in `trust/approvers`       | `the signature does not verify against trust/approvers`               |
   | `v1.2.3` annotated, not signed                                        | the same line                                                         |
   | `v1.2.4` signed with `key` on the same commit                         | `VERSION at <commit> is not 1.2.4`                                    |
   | `v1.2.3` signed with `key` on a commit of a branch `side` only        | `<commit> is not on origin/main`                                      |
   | `refs/tags/v1.2.5` pointed at `v1.2.3`'s tag object                   | `the tag object at v1.2.5 is signed as v1.2.3`                        |
   | `v1.2.3` pushed, `GITHUB_SHA` another commit                          | `which the push named`                                                |
   | `v1.2.3` run by hand from `refs/tags/v1.2.3`                          | `a run by hand starts from main`                                      |

   Each failing case also expects the output file empty, so the signing job has nothing to sign.

2. **The workflow**, `.github/workflows/release.yml`, in the style of `site.yml`: actions pinned by commit, the
   workflow read-only, and both write permissions only in the job that needs them. Its text is [below](#the-files).

   - **`check`, read-only.** It checks out the tag with the whole history and `main` and runs step 1's script from the
     workflow's own commit. Then it
     makes the notes: the throwaway clone deletes its local copy of the tag, which `koryph release next` would take
     for the last release, and runs `nix develop --command koryph release next <version>`, adding the Orca minimum and
     two links (F13).
   - **`release`, with `contents: write` and `id-token: write`.** Its first step asks
     `gh release view <tag> --json isDraft`. Published: the run ends there, with a line, and nothing is installed or
     signed. Draft: an earlier run's, deleted later without `--cleanup-tag`, so the tag stays
     ([gh release delete](https://cli.github.com/manual/gh_release_delete)). `release not found`: none. Any other
     answer stops the run. Otherwise it checks out the commit, installs cosign v3.1.7 through
     `sigstore/cosign-installer`, and runs `git archive`, `git get-tar-commit-id`, `cosign sign-blob --yes --bundle`
     and the verification page's own `cosign verify-blob`, with the run's own event as the trigger. On a push only it
     publishes: the tag on the remote must still be the object checked, then one
     `gh release create --verify-tag` with both files. With files, `gh` creates a draft, uploads each file and only
     then publishes, and `--verify-tag` refuses a tag the remote lacks, where `gh` would otherwise create one
     ([gh release create](https://cli.github.com/manual/gh_release_create)).

   Why each choice:

   - **The token.** Every step of the `release` job, the two pinned actions included, can use its write token and
     mint the workflow's identity. `persist-credentials: false` only keeps the token out of the clone's git settings.
     So the job runs nothing but `gh`, git, the pinned checkout and cosign installer, and cosign. The dev shell, the
     pinned koryph and Nix run in `check`, which can write nothing and mint nothing.
   - **cosign 3.1.7.** cosign up to 3.1.2 accepted a legacy bundle that bypassed the certificate's identity
     ([GHSA-fx35-mq7g-6g98](https://github.com/sigstore/cosign/security/advisories/GHSA-fx35-mq7g-6g98), fixed in
     3.1.3), and four advisories of 2026-12-03 were fixed in 3.1.6. So the page asks for 3.1.6 or later, and the
     workflow takes v3.1.7, the newest ([releases](https://github.com/sigstore/cosign/releases)). The installer's own
     default is v3.1.5. For another version it first downloads v3.1.5, checks it against a digest written in the
     action itself, and verifies the requested release with it
     ([cosign-installer](https://github.com/sigstore/cosign-installer)).
   - **The bundle and the identity.** cosign 3 writes the Sigstore bundle by default
     ([signing blobs](https://docs.sigstore.dev/cosign/signing/signing_with_blobs/)). A workflow's certificate names
     `https://github.com/<repository>/.github/workflows/<file>@<ref>` under the issuer
     `https://token.actions.githubusercontent.com` ([CI quickstart](https://docs.sigstore.dev/quickstart/quickstart-ci/)).
     The certificate also carries the run's commit and its event, which `--certificate-github-workflow-sha` and
     `--certificate-github-workflow-trigger` check
     ([verify-blob](https://github.com/sigstore/cosign/blob/main/doc/cosign_verify-blob.md)).
   - **Reproducible.** `git archive` of a commit writes the commit's id into the archive's pax header, and its files
     take the commit's time, so the same git makes the same bytes from the tag. The consumer's check rests on the
     signature and the commit id, not on rebuilding the bytes.

3. **The pages**, which give the commands and leave the rules to the spec.

   - **`docs/user/verify.md`.** The lead's "Two checks show that the project's lock pins the signed tag's source."
     gains "From 1.2.0 a third checks the source archive a release publishes." The diagram gains
     `C -->|release workflow: git archive,<br/>cosign sign-blob| A[the signed archive]`. "The source archive" becomes:

     ````markdown
     ## The source archive

     From 1.2.0, each release publishes `koryph-<version>.tar.gz`, made by `git archive` from the tagged commit, and
     `koryph-<version>.tar.gz.sigstore.json`, its Sigstore bundle, signed keylessly by koryph's release workflow
     ([releases](../../specs/releases.md) F3). With [cosign](https://docs.sigstore.dev/cosign/system_config/installation/)
     3.1.6 or later (earlier versions have known verification bypasses), and `<version>` without its `v`:

     ```sh
     v=<version>
     curl -fLO "https://github.com/koryph/koryph/releases/download/v$v/koryph-$v.tar.gz"
     curl -fLO "https://github.com/koryph/koryph/releases/download/v$v/koryph-$v.tar.gz.sigstore.json"
     commit=$(gzip -dc "koryph-$v.tar.gz" | git get-tar-commit-id)
     cosign verify-blob "koryph-$v.tar.gz" --bundle "koryph-$v.tar.gz.sigstore.json" \
       --certificate-identity "https://github.com/koryph/koryph/.github/workflows/release.yml@refs/tags/v$v" \
       --certificate-oidc-issuer https://token.actions.githubusercontent.com \
       --certificate-github-workflow-sha "$commit" --certificate-github-workflow-trigger push
     echo "$commit"
     ```

     The check passes when both downloads succeed, cosign prints `Verified OK`, and the printed commit equals the
     signed `object` line of [the tag](#the-tag). Anything else is a failure. The archive is then what koryph's release
     workflow signed, in a run that the push of the tag `v<version>` started at that commit; the commit id in the
     archive is the workflow's signed statement, and the owner's signed tag names the same commit. It proves where the
     archive came from, not that its code is right.
     ````

   - **`docs/user/install.md`, Release (owner).** After the paragraph that starts "It refuses unless": "Before the plan
     that sets `VERSION`, `koryph release next [<version>]` prints the next version and the notes, and changes nothing.
     In koryph's own repository the pushed tag starts the release workflow ([verify](verify.md#the-source-archive))."

   - **`docs/dev/architecture.md`.** A row after E31, padded as the table is:

     ```markdown
     | E32 | GitHub → Actions → Releases | koryph's own repository only: a pushed `v*` tag runs `.github/release-tag.sh`, then `git archive`, keyless `cosign sign-blob` and `gh release create --verify-tag` | code: `.github/workflows/release.yml`; spec: `specs/releases.md` F12 to F14 |
     ```

## What proves it

- **Before the merge:** `TestReleaseTagCheck`'s nine cases, `actionlint` with `shellcheck` on both files, and the
  greps of `verify:`. The greps fix what the test cannot: every action pinned, the permissions in the right job, the
  script called as the tag step, `--verify-tag`, and no push, tag write or separate draft.

- **After the merge, before 1.2.0**, the run by hand on the last tag. It creates no tag and no release, and captures
  its own run's id from `gh workflow run`, which prints the run's address:

  ```sh
  url=$(gh workflow run release.yml -R koryph/koryph --ref main -f tag=v1.1.0) && id=${url##*/} && test -n "$id"
  gh run watch "$id" -R koryph/koryph --exit-status
  test "$(gh run view "$id" -R koryph/koryph --json conclusion,event,headBranch --jq '[.conclusion,.event,.headBranch]|join(" ")')" = 'success workflow_dispatch main'
  test "$(gh release list -R koryph/koryph --json tagName --jq length)" = 0
  ```

  `v1.1.0` suits it: an annotated tag the owner signed, on `main`, `VERSION` 1.1.0, its own `trust/approvers` and
  `orca-versions.toml`, and a pinned koryph (1.0.0) that has `release next`. It shows the tag check, the notes,
  keyless signing and the self-check. Its log entry names `refs/heads/main` and `workflow_dispatch`, which the page's
  command refuses.

- **After the 1.2.0 tag**, these close AC4, AC6 and AC15. In an empty directory, with `v=1.2.0`, `r=koryph/koryph`
  and `run` the id of the run that the tag's push started (`gh run list -R $r --workflow release.yml --event push`):

  ```sh
  # AC4: published, with the notes and exactly the two files.
  gh release view "v$v" -R "$r" --json isDraft,body,assets --jq '[.isDraft, (.body|test("### Taking it")), ([.assets[].name]|sort)]'
  # prints [false,true,["koryph-1.2.0.tar.gz","koryph-1.2.0.tar.gz.sigstore.json"]]
  # AC6: the page's command passes as written, and its commit equals the tag's signed object line.
  # AC6, refused: each of these must fail.
  cp "koryph-$v.tar.gz" changed.tar.gz && printf x >>changed.tar.gz
  id="https://github.com/$r/.github/workflows/release.yml@refs/tags/v$v"
  iss=https://token.actions.githubusercontent.com
  ! cosign verify-blob changed.tar.gz --bundle "koryph-$v.tar.gz.sigstore.json" --certificate-identity "$id" --certificate-oidc-issuer "$iss"
  ! cosign verify-blob "koryph-$v.tar.gz" --bundle "koryph-$v.tar.gz.sigstore.json" --certificate-identity "${id%@*}@refs/heads/main" --certificate-oidc-issuer "$iss"
  ! cosign verify-blob "koryph-$v.tar.gz" --bundle "koryph-$v.tar.gz.sigstore.json" --certificate-identity "$id" --certificate-oidc-issuer "$iss" --certificate-github-workflow-sha 0000000000000000000000000000000000000000
  ! cosign verify-blob "koryph-$v.tar.gz" --bundle "koryph-$v.tar.gz.sigstore.json" --certificate-identity "$id" --certificate-oidc-issuer "$iss" --certificate-github-workflow-trigger workflow_dispatch
  # AC15: a rerun signs and changes nothing.
  before=$(gh api "repos/$r/releases/tags/v$v" --jq '[.id, (.assets[]|[.id,.updated_at])]')
  attempt=$(gh run view "$run" -R "$r" --json attempt --jq .attempt)
  gh run rerun "$run" -R "$r"
  until test "$(gh run view "$run" -R "$r" --json attempt --jq .attempt)" -gt "$attempt"; do sleep 5; done
  gh run watch "$run" -R "$r" --exit-status
  test "$(gh run view "$run" -R "$r" --json attempt,conclusion --jq '"\(.attempt) \(.conclusion)"')" = "$((attempt + 1)) success"
  test "$(gh api "repos/$r/releases/tags/v$v" --jq '[.id, (.assets[]|[.id,.updated_at])]')" = "$before"
  gh run view "$run" -R "$r" --log | grep -F "v$v: published"
  ```

  AC15's failing tags are `TestReleaseTagCheck`'s. 0209's audit is of the code before the tag; these checks are
  recorded after it, and the criteria are ticked from that record.

## The landing page after a tag

Left as it is, by the owner's choice. `site.yml` runs on pushes to `main` only. A tag's own run was tried and removed by
[0106](0106-site-tag-deploy.md): GitHub Pages keyed the deployment by `GITHUB_SHA`, which the tag shares with the commit
already deployed, so the page kept naming the earlier release. The next push to `main` republishes it; in koryph that
is the plan that moves the flake to the new release.

## Expected size

`size: 160` added product lines: the workflow, 128, of which 19 are comments or blank, and the script, 29. Nothing is
removed. The product total goes from about 11,948 after 1.2.0's plan to about 12,105. Tests about 70 lines, docs about
30, and the spec and decision on `main` before the approval.

## Risks

- **The anchor is the repository.** The workflow trusts `trust/approvers` at the tagged commit, which is as sound as
  `main`'s governance. The ruleset keeps tags the owner's; the page tells a consumer to compare the key's fingerprint
  from outside.
- **`gh` and drafts.** The state step finds an earlier draft by its tag. If `gh` did not find one, the new release is
  published, and the old draft stays hidden until the owner deletes it; nothing wrong is published.
- **`GITHUB_SHA` on a tag push** is taken to be the tagged commit, which the certificate then names. If GitHub gave
  the tag object's id instead, step 1 fails on the first tag: closed, nothing signed.
- **The public log.** Each signing run adds an entry to Sigstore's log, the run by hand included. Entries cannot be
  removed; one under `refs/heads/main` or `workflow_dispatch` never passes the page's check.
- **cosign moves.** The page's floor is a version, not a pin; a later advisory raises it by a plan.

## The files

`.github/release-tag.sh`:

```sh
#!/bin/sh
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The release workflow's check of the tag $TAG, before anything is signed (specs/releases.md F12). It writes the tag
# object and its commit to $GITHUB_OUTPUT. Tested by internal/cli/releasetag_test.go.
set -eu
fail() {
	echo "release: $*" >&2
	exit 1
}
case $GITHUB_EVENT_NAME in
push) ;;
workflow_dispatch) [ "$GITHUB_REF" = refs/heads/main ] || fail "a run by hand starts from main, not $GITHUB_REF" ;;
*) fail "started by $GITHUB_EVENT_NAME" ;;
esac
[ "$(git cat-file -t "refs/tags/$TAG")" = tag ] || fail "$TAG is not an annotated tag"
named=$(git cat-file tag "refs/tags/$TAG" | sed -n '/^$/q;s/^tag //p')
[ "$named" = "$TAG" ] || fail "the tag object at $TAG is signed as $named"
commit=$(git rev-parse "refs/tags/$TAG^{commit}")
[ "$GITHUB_EVENT_NAME" != push ] || [ "$commit" = "$GITHUB_SHA" ] || fail "$TAG is at $commit, not $GITHUB_SHA, which the push named"
git merge-base --is-ancestor "$commit" origin/main || fail "$commit is not on origin/main"
[ "$(git show "$commit:VERSION")" = "${TAG#v}" ] || fail "VERSION at $commit is not ${TAG#v}"
signers=$(mktemp)
git show "$commit:trust/approvers" >"$signers"
out=$(git -c gpg.ssh.allowedSignersFile="$signers" tag -v "$TAG" 2>&1) || fail "the signature does not verify against trust/approvers: $out"
case $out in *'Good "git" signature for '*) ;; *) fail "the signature is not an SSH one: $out" ;; esac
echo "object=$(git rev-parse "refs/tags/$TAG")" >>"$GITHUB_OUTPUT"
echo "commit=$commit" >>"$GITHUB_OUTPUT"
```

`.github/workflows/release.yml`:

```yaml
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Publishes the GitHub release of a tag v<version> the owner signed and pushed: its notes, its source archive and the
# archive's keyless Sigstore bundle (specs/releases.md UC1). The tag is checked before anything is signed. Nothing here
# creates, moves or deletes a tag on the remote, or pushes. Run by hand from main with an existing tag, it does
# everything but publish.

name: release

on:
  push:
    tags: ['v*']
  workflow_dispatch:
    inputs:
      tag:
        description: An existing release tag to try; nothing is published
        required: true

permissions:
  contents: read

concurrency:
  group: release-${{ inputs.tag || github.ref_name }}
  cancel-in-progress: false

env:
  TAG: ${{ inputs.tag || github.ref_name }}

jobs:
  check:
    runs-on: ubuntu-latest
    outputs:
      commit: ${{ steps.tag.outputs.commit }}
      object: ${{ steps.tag.outputs.object }}
      notes: ${{ steps.notes.outputs.notes }}
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
          # The whole history and main, for the ancestry check and the notes.
          fetch-depth: 0
          ref: refs/tags/${{ env.TAG }}
      - id: tag
        # The check of this workflow's own commit, which an older tag may not hold.
        run: git show "$GITHUB_SHA:.github/release-tag.sh" >"$RUNNER_TEMP/release-tag.sh" && sh "$RUNNER_TEMP/release-tag.sh"
      - uses: cachix/install-nix-action@382a9ed9481c7c1f94f68b72ef105b3417c73877 # v32.1.0
      - id: notes
        name: The notes, from the commits since the last release
        run: |
          set -eu
          # koryph release next counts from the last release merged into HEAD, which would be this tag: the
          # throwaway clone forgets its local copy.
          git tag -d "$TAG" >/dev/null
          next=$(nix develop --command koryph release next "${TAG#v}" </dev/null)
          orca=$(sed -n 's/^minimum = "\(.*\)"$/\1/p' internal/doctor/orca-versions.toml)
          {
            echo 'notes<<KORYPH_NOTES'
            printf '%s\n' "$next" | sed 1d
            printf '\n### Taking it\n\n'
            printf -- '- Orca, if you use it: %s or later.\n' "$orca"
            printf -- '- Upgrading: https://koryph.build/user/install/#update\n'
            printf -- '- Verifying: https://koryph.build/user/verify/\n'
            echo KORYPH_NOTES
          } >>"$GITHUB_OUTPUT"

  release:
    needs: check
    runs-on: ubuntu-latest
    # Every step of this job, the pinned actions included, can use this token and mint this workflow's identity.
    permissions:
      contents: write # the release
      id-token: write # Sigstore's certificate
    env:
      COMMIT: ${{ needs.check.outputs.commit }}
      GH_REPO: ${{ github.repository }}
    steps:
      - id: state
        name: Published already, an earlier run's draft, or none
        env:
          GH_TOKEN: ${{ github.token }}
        run: |
          set -eu
          if out=$(gh release view "$TAG" --json isDraft --jq .isDraft 2>&1); then
            state=published
            if [ "$out" = true ]; then state=draft; fi
          else
            case $out in *'release not found'*) state=none ;; *) printf '%s\n' "$out" && exit 1 ;; esac
          fi
          echo "$TAG: $state" && echo "state=$state" >>"$GITHUB_OUTPUT"
      - if: steps.state.outputs.state != 'published'
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
          ref: ${{ needs.check.outputs.commit }}
      - if: steps.state.outputs.state != 'published'
        uses: sigstore/cosign-installer@881c63bd87e38389154debd8331404ce7ca8a3ab # v4.1.4
        with:
          cosign-release: v3.1.7 # 3.1.6 or later, as docs/user/verify.md asks
      - if: steps.state.outputs.state != 'published'
        name: The archive, signed and checked as the verification page checks it
        run: |
          set -eu
          a=koryph-${TAG#v}.tar.gz
          git archive --format=tar.gz --prefix="koryph-${TAG#v}/" -o "$a" "$COMMIT"
          test "$(gzip -dc "$a" | git get-tar-commit-id)" = "$COMMIT"
          cosign sign-blob --yes --bundle "$a.sigstore.json" "$a"
          cosign verify-blob "$a" --bundle "$a.sigstore.json" \
            --certificate-identity "https://github.com/$GH_REPO/.github/workflows/release.yml@$GITHUB_REF" \
            --certificate-oidc-issuer https://token.actions.githubusercontent.com \
            --certificate-github-workflow-sha "$GITHUB_SHA" --certificate-github-workflow-trigger "$GITHUB_EVENT_NAME"
      - if: github.event_name == 'push' && steps.state.outputs.state != 'published'
        name: Published, with both files, from the tag as checked
        env:
          GH_TOKEN: ${{ github.token }}
          NOTES: ${{ needs.check.outputs.notes }}
          OBJECT: ${{ needs.check.outputs.object }}
          STATE: ${{ steps.state.outputs.state }}
        run: |
          set -eu
          a=koryph-${TAG#v}.tar.gz
          if [ "$STATE" = draft ]; then gh release delete "$TAG" --yes; fi # the remote tag stays
          test "$(gh api "repos/$GH_REPO/git/ref/tags/$TAG" --jq .object.sha)" = "$OBJECT"
          pre=--latest
          case $TAG in *-*) pre=--prerelease ;; esac
          printf '%s\n' "$NOTES" >"$RUNNER_TEMP/notes.md"
          # With files, gh makes a draft, uploads them and only then publishes.
          gh release create "$TAG" --verify-tag "$pre" --title "$TAG" --notes-file "$RUNNER_TEMP/notes.md" "$a" "$a.sigstore.json"
```
