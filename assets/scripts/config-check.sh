#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Print every key in koryph.toml on main that is not a known key; fail when there is one.
set -euo pipefail
LIB_PREFIX=config-check
# shellcheck source=assets/scripts/lib.sh
. "$(dirname "$0")/lib.sh"

# Every table and key path, array indexes dropped: [[format]] glob is format.glob.
found=$(config_query '[.. | path | map(select(tag != "!!int")) | join(".")] | unique | .[]')
unknown=0
while IFS= read -r key; do
  [[ -n $key ]] || continue
  for known in "${CONFIG_KEYS[@]}"; do
    # A table such as commit is known when it holds a known key.
    [[ $known == "$key" || $known == "$key".* ]] && continue 2
  done
  echo "koryph.toml: unknown key $key"
  unknown=1
done <<<"$found"
exit $unknown
