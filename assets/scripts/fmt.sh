#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Format or check files with the pinned formatters. Files under .koryph/ are skipped.
#   fmt.sh check|write [--root DIR] [FILE...]   (no files: every tracked or new, non-ignored file)
# --root names the directory the files belong to when it is not the enclosing repository's root.
set -euo pipefail
LIB_PREFIX=fmt
# Parameter expansion, not dirname: lib.sh must load before any tool is known to exist.
here=.
[[ $0 != */* ]] || here=${0%/*}
# shellcheck source=assets/scripts/lib.sh
. "$here/lib.sh"

require git realpath xargs head tr
usage="usage: fmt.sh check|write [--root DIR] [FILE...]"
mode=${1:?$usage}
shift
root=""
if [[ ${1:-} == --root ]]; then
  root=${2:?$usage}
  shift 2
fi
if (($# == 0)); then
  read_paths git ls-files -z --cached --others --exclude-standard
  files=("${PATHS[@]}")
else
  files=("$@")
fi

# Each path gets two names relative to the root: as spelled, links kept, and as resolved. The
# spelled name is relative to the root as the caller reached it, since $PWD keeps the links that
# git's root has resolved.
if [[ -n $root ]]; then
  [[ $root == /* ]] || root=$PWD/$root
  spelled_root=$root
else
  root=$(git rev-parse --show-toplevel)
  prefix=$(git rev-parse --show-prefix)
  prefix=${prefix%/}
  spelled_root=$root
  if [[ -z $prefix ]]; then
    spelled_root=$PWD
  elif [[ $PWD == */"$prefix" ]]; then
    spelled_root=${PWD%/"$prefix"}
  fi
fi
abs=() spelled=() resolved=()
for f in "${files[@]}"; do
  if [[ $f == /* ]]; then abs+=("$f"); else abs+=("$PWD/$f"); fi
done
if ((${#abs[@]})); then
  # Through xargs: the list may be longer than one command line holds.
  read_paths xargs -0 -r realpath -m -s -z --relative-to="$spelled_root" -- < <(printf '%s\0' "${abs[@]}")
  spelled=("${PATHS[@]}")
  read_paths xargs -0 -r realpath -m -z --relative-to="$root" -- < <(printf '%s\0' "${abs[@]}")
  resolved=("${PATHS[@]}")
fi

# Hooks have no extension; a shell shebang marks them. Only a complete first line within 128
# bytes counts; NUL bytes become \001, so they count toward the bound and never vanish.
shell_shebang() {
  local line
  head -c 128 -- "$1" | tr '\0' '\1' | {
    IFS= read -r line && [[ $line =~ ^\#!.*[/\ ](ba)?sh$ ]]
  }
}

sh_files=() nix_files=() md_files=()
for i in "${!files[@]}"; do
  f=${files[i]}
  [[ -f $f ]] || continue
  # Installed files, by name or through a link: the project's formatter versions may differ
  # from the release's.
  if [[ ${spelled[i]} == .koryph/* || ${resolved[i]} == .koryph/* ]]; then continue; fi
  case $f in
    *.sh) sh_files+=("$f") ;;
    *.nix) nix_files+=("$f") ;;
    *.md) md_files+=("$f") ;;
    *) if [[ ${f##*/} != *.* ]] && shell_shebang "$f"; then sh_files+=("$f"); fi ;;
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
((status == 0)) || echo "fmt: run 'make fmt' to fix" >&2
exit $status
