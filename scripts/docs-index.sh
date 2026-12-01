#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Every page under docs/ must be reachable from an index: each page from the README.md in its
# own directory, each directory's README.md from its parent's. Agents load indexes, not
# directories, so an unlisted page is invisible to them. See docs/dev/context.md.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/docs"

# The links in an index, ignoring fenced code blocks, where a link-shaped line is only an example.
links() { awk '/^```/ { fenced = !fenced; next } !fenced' "$1" | grep -o '](\([^)]*\))' | sed 's/^](//; s/)$//' || true; }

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
done < <(find . -name '*.md' | sed 's|^\./||' | sort)
exit $bad
