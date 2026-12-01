#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Format or check files with the pinned formatters and the project's [[format]] entries in
# koryph.toml. Files under .koryph/ are skipped.
#   fmt.sh check|write [FILE...]   (no files: every tracked or new, non-ignored file)
set -euo pipefail
LIB_PREFIX=fmt
# shellcheck source=assets/scripts/lib.sh
. "$(dirname "$0")/lib.sh"

require git realpath
mode=${1:?usage: fmt.sh check|write [FILE...]}
shift
if (($# == 0)); then
  read_paths git ls-files -z --cached --others --exclude-standard
  files=("${PATHS[@]}")
else
  files=("$@")
fi
# Paths relative to the repository root, however they were spelled. The pre-commit hook checks
# a scratch copy of the index, outside any repository: its root is the current directory.
root=$(git rev-parse --show-toplevel 2>/dev/null) || root=$PWD
rel=()
if ((${#files[@]})); then
  read_paths realpath -m -z --relative-to="$root" -- "${files[@]}"
  rel=("${PATHS[@]}")
fi

# Hooks have no extension; a shell shebang marks them.
shell_shebang() {
  local line=""
  IFS= read -r -n 128 line <"$1" || true
  [[ $line =~ ^\#!.*[/\ ](ba)?sh([[:space:]]|$) ]]
}

# The project's own formatters: [[format]] entries on main, tried in order after the built-ins.
# check and write are an executable and its arguments, run directly: no shell parses them.
config_load
globs=() checks=() writes=()
[[ $(config_query '.format | tag') == @('!!null'|'!!seq') ]] ||
  die "format in koryph.toml on main must be [[format]] entries. Next: make doctor"
n=$(config_query '.format | length')
for ((j = 0; j < n; j++)); do
  glob=$(config "format[$j].glob" str)
  check=$(config "format[$j].check" list)
  write=$(config "format[$j].write" list)
  [[ -n $glob && -n $check && -n $write ]] ||
    die "every [[format]] entry in koryph.toml on main needs glob, check and write. Next: make doctor"
  globs+=("$glob") checks+=("$check") writes+=("$write")
done

sh_files=() nix_files=() md_files=() entry_of=()
for i in "${!files[@]}"; do
  f=${files[i]}
  [[ -f $f ]] || continue
  case ${rel[i]} in
    .koryph/*) ;; # installed files: the project's formatter versions may differ from the release's
    *.sh) sh_files+=("$f") ;;
    *.nix) nix_files+=("$f") ;;
    *.md) md_files+=("$f") ;;
    *)
      if [[ ${f##*/} != *.* ]] && shell_shebang "$f"; then
        sh_files+=("$f")
        continue
      fi
      for j in "${!globs[@]}"; do
        # shellcheck disable=SC2053 # glob match is intended; * matches across directories
        if [[ ${rel[i]} == ${globs[j]} ]]; then
          entry_of[i]=$j
          break
        fi
      done
      ;;
  esac
done

status=0
if ((${#sh_files[@]})); then
  require shfmt
  if [[ $mode == write ]]; then shfmt -i 2 -ci -w "${sh_files[@]}"; else shfmt -i 2 -ci -d "${sh_files[@]}" || status=1; fi
fi
if ((${#nix_files[@]})); then
  require nixfmt
  if [[ $mode == write ]]; then nixfmt "${nix_files[@]}"; else nixfmt --check "${nix_files[@]}" || status=1; fi
fi
if ((${#md_files[@]})); then
  require mdformat
  if [[ $mode == write ]]; then mdformat --wrap keep --number "${md_files[@]}"; else mdformat --wrap keep --number --check "${md_files[@]}" || status=1; fi
fi
for j in "${!globs[@]}"; do
  list=()
  for i in "${!entry_of[@]}"; do ((entry_of[i] != j)) || list+=("${files[i]}"); done
  ((${#list[@]})) || continue
  if [[ $mode == write ]]; then mapfile -t cmd <<<"${writes[j]}"; else mapfile -t cmd <<<"${checks[j]}"; fi
  if ! "${cmd[@]}" "${list[@]}"; then
    [[ $mode == check ]] || die "failed: ${cmd[*]}"
    status=1
  fi
done
((status == 0)) || echo "fmt: run 'make fmt' to fix" >&2
exit $status
