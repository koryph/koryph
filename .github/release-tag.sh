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
[ "$GITHUB_EVENT_NAME" != push ] || [ "$commit" = "$GITHUB_SHA" ] ||
  fail "$TAG is at $commit, not $GITHUB_SHA, which the push named"
git merge-base --is-ancestor "$commit" origin/main || fail "$commit is not on origin/main"
[ "$(git show "$commit:VERSION")" = "${TAG#v}" ] || fail "VERSION at $commit is not ${TAG#v}"
signers=$(mktemp)
git show "$commit:trust/approvers" >"$signers"
out=$(git -c gpg.ssh.allowedSignersFile="$signers" tag -v "$TAG" 2>&1) ||
  fail "the signature does not verify against trust/approvers: $out"
case $out in *'Good "git" signature for '*) ;; *) fail "the signature is not an SSH one: $out" ;; esac
echo "object=$(git rev-parse "refs/tags/$TAG")" >>"$GITHUB_OUTPUT"
echo "commit=$commit" >>"$GITHUB_OUTPUT"
