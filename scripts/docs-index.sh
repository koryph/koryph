#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Every page must be reachable from its directory's README.md index, and every directory
# index from docs/README.md. Agents load indexes, not directories, so an unlisted page is
# invisible to them. See docs/dev/context.md.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)/docs"
bad=0
for dir in */; do
  dir=${dir%/}
  grep -q "]($dir/README.md)" README.md || {
    echo "docs-index: docs/README.md does not link $dir/README.md" >&2
    bad=1
  }
  for page in "$dir"/*.md; do
    name=${page#"$dir"/}
    [[ $name == README.md ]] && continue
    grep -q "]($name)" "$dir/README.md" || {
      echo "docs-index: docs/$dir/README.md does not list $name" >&2
      bad=1
    }
  done
done
exit $bad
