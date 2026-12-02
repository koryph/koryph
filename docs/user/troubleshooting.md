<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Troubleshooting

A hook or script that stops you either refused on policy or found the installation broken.
The message says which.

## Refusals

```text
koryph <where>: refused <what>: <why>. Next: <one action> (owner|you)
```

`(you)` means the next action is yours; `(owner)` means ask the owner, for example to amend
or approve a plan. A refusal is the workflow working: do the `Next:` action and never bypass
it.

Any other stop ends with `Next: make doctor`: an unexpected failure, or a hook that stopped
without refusing.

## make doctor

`make doctor` prints one line per check, then a verdict. The exit status is 0 for
`installation OK: a refusal is policy, not breakage` and 1 for
`installation BROKEN: <n> findings`.

| Line    | Meaning                                                                         |
| ------- | ------------------------------------------------------------------------------- |
| `ok`    | The check passed                                                                |
| `FAIL`  | Broken, with its `Next:` action; a check that crashes is also a `FAIL`          |
| `owner` | Only the owner needs this (a signing key); never a failure                      |
| `skip`  | Skipped by a `[[doctor.skip]]` entry with a reason ([configuration](config.md)) |

| Check         | Passes when                                                                                          |
| ------------- | ---------------------------------------------------------------------------------------------------- |
| `hooks`       | Every installed hook is executable                                                                   |
| `hooks-path`  | `core.hooksPath` is the hooks directory `make setup` enables                                         |
| `tool:<name>` | The tool is on `PATH`: the dev shell is active                                                       |
| `config`      | `koryph.toml` on `main` parses and has no unknown keys                                               |
| `main`        | The `main` branch exists                                                                             |
| `trust`       | Every trust list is on `main`, each entry reads as OpenSSH reads it, and your author email is listed |
| `plan`        | On `plan/<slug>`: the plan is on `main`, approved, and its approval is signed                        |
| `primary`     | The primary checkout is on `main`, has no uncommitted or untracked changes and no rebase             |
| `signing-key` | `user.signingkey` is set and readable (`owner`)                                                      |

Doctor only reads. It never fixes anything, fetches, changes git config, reads key contents,
runs lint or tests, or judges scope (`make plan-check` does).

Entering the dev shell prints one line when the hooks are not enabled in this clone.

## Known limits

- Doctor reads git's own settings, so with `status.showUntrackedFiles=no` an untracked file
  does not count against a clean checkout.
- A check whose temporary file cannot be read mid-check may leave that file behind in the
  system's temporary directory.
