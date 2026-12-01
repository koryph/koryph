#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Every page under docs/ must be reachable from an index: each page from the README.md in its
# own directory, each directory's README.md from its parent's. Agents load indexes, not
# directories, so an unlisted page is invisible to them. See docs/dev/context.md.
set -euo pipefail
LIB_PREFIX=docs-index
# Parameter expansion, not dirname: lib.sh must load before any tool is known to exist.
here=.
[[ $0 != */* ]] || here=${0%/*}
# shellcheck source=assets/scripts/lib.sh
. "$here/lib.sh"
require git awk grep sed find sort dirname basename
top=$(git rev-parse --show-toplevel)
cd "$top/docs"

# The links in an index, outside code (fenced blocks and inline spans), where a link-shaped text
# is only an example.
links() {
  awk '/^ {0,3}(```|~~~)/ { fenced = !fenced; next } !fenced { gsub(/`[^`]*`/, ""); print }' "$1" |
    grep -o '](\([^)]*\))' | sed 's/^](//; s/)$//' || true
}

# A failed walk must fail the check, not look like "no pages".
pages=$(find . -name '*.md' | sed 's|^\./||' | sort)
bad=0
while IFS= read -r page; do
  dir=$(dirname "$page") name=$(basename "$page")
  if [[ $name == README.md ]]; then
    [[ $dir == . ]] && continue # the root index
    parent=$(dirname "$dir")
    want="$(basename "$dir")/README.md"
    index="$parent/README.md"
  else
    want=$name
    index="$dir/README.md"
  fi
  if [[ ! -f $index ]] || ! links "$index" | grep -qxF -- "$want"; then
    echo "docs-index: ${index#./} does not link $want" >&2
    bad=1
  fi
done <<<"$pages"
exit $bad
