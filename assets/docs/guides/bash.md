---
covers: ['*.sh']
description: How to write Bash's files, errors, expressions, names, comments and output where shfmt and ShellCheck say nothing.
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Bash

## Authority

This page states its [sources](#sources) in koryph's own words and copies none of their text.
Where they differ, the one listed first wins; the project's own page wins over all of them.

## Version

Written for Bash 5.3. Check the Bash the project pins, if any, and the one the script's intended
invocation runs: `#!/usr/bin/env bash` takes the first on the caller's `PATH`, which outside the dev
shell may be older, such as macOS's `/bin/bash`. Write only what that Bash allows.

## Packages

Bash has no packages; its unit is the file.

| Pattern                                                                                                                                   | Before                                         | After                                                              |
| ----------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------- | ------------------------------------------------------------------ |
| An executable ends in `.sh` or has none, preferring none when it goes straight onto `PATH`; a library ends in `.sh` and is not executable | `lib/strings.bash`, executable                 | `lib/strings.sh`, not executable                                   |
| Constants first, then every function; only `source`, `set` and constants come before the functions                                        | a command between two functions                | every function above the first command                             |
| A script with any function besides `main` puts its commands in `main`, the last function, called by its last non-comment line             | commands after the functions                   | `main "$@"` as the last non-comment line                           |
| A library may namespace its functions; each then carries the library's name and `::`                                                      | `strings::pad() { :; }` beside `trim() { :; }` | `strings::pad() { :; }` beside `strings::trim() { :; }`            |
| A script that passes about 100 lines or branches in complex ways is rewritten in a structured language                                    | a 300-line script that parses JSON             | the logic in the project's main language, called by a short script |

## Errors

| Pattern                                                                                                                                  | Before                           | After                                                                   |
| ---------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------- | ----------------------------------------------------------------------- |
| A command's status is checked where it runs, and a failure returns a status that tells what went wrong                                   | `mv "${src}" "${dest}"`          | `if ! mv "${src}" "${dest}"; then err "cannot move ${src}"; exit 1; fi` |
| A pipeline is checked through `PIPESTATUS` on the next line; when its parts call for different handling, the array is copied there first | `sort "${log}" \| uniq -c` alone | `codes=("${PIPESTATUS[@]}")` on the next line, then each code tested    |

## Expressions

| Pattern                                                                                                                                                                                                      | Before                                                  | After                                                                                                         |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| A test prefers `[[ … ]]`, which neither splits words nor expands globs, with `==`; a test for an empty or a nonempty string prefers `-z` or `-n`                                                             | `if [ "${name}" = "" ]; then exit 1; fi`                | `if [[ -z "${name}" ]]; then exit 1; fi`                                                                      |
| Numbers compare best in `(( … ))`, or with `-lt` and `-gt`; in `[[ … ]]`, `<` and `>` compare text                                                                                                           | `if [[ "${count}" > "${#hosts[@]}" ]]; then exit 1; fi` | `if (( count > ${#hosts[@]} )); then exit 1; fi` or `if [[ "${count}" -gt "${#hosts[@]}" ]]; then exit 1; fi` |
| A list of words, a command's flags above all, is an array, never a string run through `eval`                                                                                                                 | `eval "rsync ${flags} src/ dest/"`                      | `flags=(--archive --delete)`, then `rsync "${flags[@]}" src/ dest/`                                           |
| Lines collected into an array are read with `readarray -t` (Bash 4) from `< <(…)`, not from a pipe; `for` over `$(…)` splits on whitespace, not on lines; the command's exit status is lost through `< <(…)` | `for host in $(list_hosts); do probe "${host}"; done`   | `readarray -t hosts < <(list_hosts)`, then `for host in "${hosts[@]}"; do probe "${host}"; done`              |

## Names

| Pattern                                                                                                                                                                          | Before                                        | After                                        |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------- | -------------------------------------------- |
| Functions and variables are lower case, words joined by `_`                                                                                                                      | `parseArgs() { :; }`                          | `parse_args() { :; }`                        |
| A constant or an exported variable is upper case and declared at the top of the file; a constant may be set at run time or under a condition, and is made `readonly` right after | `cache_dir=/var/cache/app` used as a constant | `readonly CACHE_DIR=/var/cache/app`          |
| A variable used only inside a function is `local`                                                                                                                                | `greet() { name=$1; echo "${name}"; }`        | `greet() { local name=$1; echo "${name}"; }` |
| A file's name is lower case, words joined by `_` or by nothing                                                                                                                   | `prune-cache.sh`                              | `prune_cache.sh`                             |
| A function is declared `name()`, and `function` is used in every file of a project or in none                                                                                    | `function prune { :; }`                       | `prune() { :; }`                             |

## Comments

| Pattern                                                                                                                                       | Before                           | After                                                                    |
| --------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------- | ------------------------------------------------------------------------ |
| A file opens with a comment that says what it holds                                                                                           | code on the line after `#!`      | `# Prunes the cache in CACHE_DIR.` after `#!`                            |
| A library function, and any function not short and obvious, has a header: what it does, then its globals, arguments, output and return values | `prune() { :; }` with no comment | `# Deletes entries older than $1 days.`, `# Globals: CACHE_DIR` above it |
| A comment marks what is tricky, surprising, interesting or important, never every line                                                        | `# loop over the files`          | `# Parents first: rsync needs them before children.`                     |
| A `TODO` names who knows the problem best                                                                                                     | `# fix later`                    | `# TODO(ops): handle a full disk.`                                       |

## Output

| Pattern                                                                                         | Before                      | After                                                       |
| ----------------------------------------------------------------------------------------------- | --------------------------- | ----------------------------------------------------------- |
| Error messages go to standard error, best through one function; results stay on standard output | `echo "cannot move ${src}"` | `err() { echo "$*" >&2; }`, then `err "cannot move ${src}"` |

## Tests

Neither source says how to name or write Bash tests.

## Checks

`koryph fmt` formats Bash itself with shfmt, as `shfmt -i 2 -ci`, on `*.sh` and on a file with
no extension whose `#!` line names `bash` or `sh`; it needs no entry. Its layout wins where the
style guide's differs: where a pipeline is split, shfmt puts its `|` or `|&` at the end of the line
before the break. ShellCheck is a `[[tool]]` entry, copied into `koryph.toml` by an approved plan:
koryph reads that file as committed on the main branch, so the entry runs once the plan has merged,
with `shellcheck` on `PATH` from the project's dev shell. Its check exits 1 on a finding of any
severity, and `--source-path=SCRIPTDIR` lets it follow a `source` relative to the script's own
folder. A library with no `#!` line opens with `# shellcheck shell=bash`, or ShellCheck reports
SC2148. The glob reaches only `*.sh`: a script with no extension is formatted but not checked.

```toml
[[tool]]
name = "shellcheck"
glob = "*.sh"
check = ["shellcheck", "--source-path=SCRIPTDIR"]
```

## For reviewers

No tool above sees the patterns on this page, or a habit brought over from another language: a
reviewer records a departure as a finding that does not gate ([verdict](../review.md#verdict)).

## Sources

1. [shfmt](https://github.com/mvdan/sh): its output, as `koryph fmt` runs it.
2. [Google's Shell Style Guide](https://google.github.io/styleguide/shellguide.html).

Run, never copied: [ShellCheck](https://www.shellcheck.net/)'s findings.
