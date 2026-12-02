<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Project configuration: `koryph.toml`

A project changes workflow behaviour only here, never by editing installed files. The guards
read the file as committed on `main`: an uncommitted edit or one on a plan branch changes
nothing, and changing a setting takes an approved plan, whatever `workflow.direct_on_main`
says. A missing file or key means the default; a missing `main` branch or a value of the wrong
type stops the guard. `.koryph/scripts/config-check.sh` lists every unknown key on `main` and fails when
there is one; an unparseable file stops every guard that reads it.

## Keys

| Key                                                  | Default                                                        | Effect                                                                                                             |
| ---------------------------------------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `workflow.direct_on_main`                            | `["specs/*", "plans/*", "docs/*"]`                             | Globs that may be committed directly on `main`; `*` matches across directories                                     |
| `commit.types`                                       | `feat fix docs style refactor perf test build ci chore revert` | Allowed Conventional Commits types (lowercase words)                                                               |
| `commit.scopes`                                      | `[]`                                                           | Allowed scopes; empty allows any. A scope stays optional                                                           |
| `commit.subject_max`                                 | `72`                                                           | Longest subject, in characters                                                                                     |
| `[[format]]` `glob`, `check`, `write`                | none                                                           | A formatter for the project's own files; see below                                                                 |
| `koryph.groups`, `koryph.harnesses`, `koryph.pin`    | (CLI)                                                          | Installed groups, enabled harnesses, version pin; read by the `koryph` CLI ([spec](../../specs/project-assets.md)) |
| `lint.max_file_lines`, `lint.max_file_lines_exclude` | (planned)                                                      | Reserved for the file-size check                                                                                   |
| `[[harness.waive]]` `harness`, `rule`, `reason`      | none                                                           | A baseline permission rule the project does not apply; read by doctor                                              |
| `[[doctor.skip]]` `check`, `reason`                  | none                                                           | A doctor check the project skips                                                                                   |

Tables that repeat use TOML arrays of tables (`[[format]]`); the pinned `yq` reads them.

## Formatters

`sh`, `nix` and `md` files are built in. Each `[[format]]` entry covers project files matching
`glob` that no built-in covers; the first matching entry wins. `check` and `write` are lists:
an executable and its arguments, run directly without a shell, with the files appended. `make fmt` runs `write`; `make lint` and the
pre-commit hook run `check`, which must fail on an unformatted file. The hook runs it in a
scratch copy of the staged files, so pass settings as flags: repository files such as
`.editorconfig` are not there.

## Example

```toml
[workflow]
direct_on_main = ["specs/*", "plans/*", "docs/*"]

[commit]
scopes = ["api", "web"]
subject_max = 60

[[format]]
glob = "*.rs"
check = ["rustfmt", "--edition", "2021", "--check"]
write = ["rustfmt", "--edition", "2021"]
```

## Known limits

- A list item that is only a NUL byte reads as empty, so `commit.scopes = ["\u0000"]` acts like
  no scope restriction.
- The guards trust their own process environment: a local user who exports the loader's cache
  variables can supply other settings. Settings in `koryph.toml` on `main` are what a plan
  reviews; the environment is the user's own.
- A formatter's `check` list may start with a shell builtin such as `exec`, which can end the
  lint run early. Name a program, as in the example above.
