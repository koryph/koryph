#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# make release V=x.y.z (owner): sign and push the release tag for main. No tests run here:
# make merge ran every verify: on the commit main points at.
set -euo pipefail
# shellcheck source=assets/scripts/plan.sh
. "$(dirname "${BASH_SOURCE[0]}")/../assets/scripts/plan.sh"
require git yq

v=${1:-}
tag=v$v
require_clean_main "the release"
git fetch --quiet --no-tags origin 2>/dev/null ||
  refuse "the release" "origin cannot be reached" "check the network and origin's URL, then make release again" owner
head=$(git rev-parse --verify "$MAIN^{commit}")
[[ $head == "$(git rev-parse --verify --quiet refs/remotes/origin/main || true)" ]] ||
  refuse "the release" "main is not equal to origin/main" "make push first, or fetch what origin has" owner
[[ $v == "$(cat VERSION)" ]] ||
  refuse "the release" "V='$v' is not VERSION ($(cat VERSION))" "set VERSION in a plan, merge and push it, then run make release V=\$(cat VERSION)" owner
# With the checks above, an unchanged VERSION names a release that already exists.
[[ -z $(git tag --list "$tag") && -z $(git ls-remote --tags origin "refs/tags/$tag") ]] ||
  refuse "the release" "the tag $tag already exists" "bump VERSION in a plan; a released tag is never moved" owner
key=${PLAN_SIGNING_KEY:-$(git config --get user.signingkey || true)}
key=${key/#\~/$HOME}
[[ -n $key && -r $key ]] ||
  refuse "the release" "there is no readable signing key" "set user.signingkey in this repository (or PLAN_SIGNING_KEY)" owner

pushed=0
# A refused or unconfirmed run leaves no local tag behind.
untag() { ((pushed)) || git tag -d "$tag" >/dev/null 2>&1 || true; }
trap untag EXIT
git -c gpg.format=ssh -c user.signingkey="$key" tag -s -m "koryph $v" "$tag" "$head"
git_with_main_approvers tag -v "$tag" 2>/dev/null ||
  refuse "the release" "the tag's signature does not verify against $(trust_names approvers) on main" "sign with a key listed there" owner
git --no-pager show --no-patch "$tag"
confirmed "the release" "$head" "Push tag $tag?"
git push origin "refs/tags/$tag"
pushed=1
