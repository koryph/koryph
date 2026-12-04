<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Troubleshooting

## Refusals

```text
koryph <command or hook>: refused <what>: <why>. Next: <one action> (owner|you)
```

`(you)` means the action is yours; `(owner)` means ask the owner, for example to approve a
plan. A refusal is the workflow working (exit status 3): do the `Next:` action, never bypass it.
Any other stop ends with `Next: koryph doctor` (exit status 4). When
`koryph remote` runs its job, it ends with the job's exit status, except as
[compute hosts](../../assets/docs/compute.md#commands) states.

## koryph doctor

`koryph doctor` prints one line per check, then a verdict: exit 0 for
`installation OK: a refusal is policy, not breakage`, exit 1 for
`installation BROKEN: <n> findings`.

| Line    | Meaning                                                                                                     |
| ------- | ----------------------------------------------------------------------------------------------------------- |
| `ok`    | The check passed                                                                                            |
| `FAIL`  | A failed or crashed check. A `Next:` action appears when the check supplies one                             |
| `owner` | Needed by whoever approves, merges or releases (a signing key); never a failure                             |
| `warn`  | Past a limit the check reports; never a failure                                                             |
| `skip`  | Skipped by a `[[doctor.skip]]` entry with a reason ([configuration](config.md)), waiver or no known harness |

| Check             | Passes when                                                                                                                                               |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `version`         | `.koryph/VERSION` matches this build's stamp and the other files there are exactly this build's embedded files, byte for byte                             |
| `hooks`           | Every expected hook has the exact generated contents and its owner execute bit set; `core.hooksPath` is unset, empty or the clone's hooks directory       |
| `main`            | Always; shows the main branch and where its name came from                                                                                                |
| `tool:git`        | `git` is on `PATH`                                                                                                                                        |
| `tool:gitleaks`   | `gitleaks` is on `PATH`                                                                                                                                   |
| `tool:ssh-keygen` | `ssh-keygen` is on `PATH`                                                                                                                                 |
| `config`          | `koryph.toml` on `main` loads and has no unknown keys; shows the `[autonomy]` settings                                                                    |
| `size`            | `HEAD` is a commit; shows the product lines of the files in it; `warn` past a nonzero `refinement.ceiling`; `skip` when `koryph.toml` does not load       |
| `trust`           | `trust/approvers` and `trust/authors` are on `main`, each entry of those and `trust/delegates` reads as OpenSSH reads it, and your author email is listed |
| `plan`            | On `plan/<slug>`: the plan is on `main`, approved, and its approval is signed by a key that counts                                                        |
| `primary`         | The primary checkout is on `main` and has no uncommitted or untracked changes                                                                             |
| `pointer`         | `AGENTS.md` contains the literal text `.koryph/AGENTS.md`                                                                                                 |
| `harnesses`       | Your settings file reads; shows its harnesses and warnings, or `skip` when you list no known harness                                                      |
| `roles:claude`    | With `claude` listed: every `.claude/agents/koryph-<role>.md` is as `koryph enter` writes it                                                              |
| `harness:claude`  | With `claude` listed: `.claude/settings.json` holds every baseline rule not waived, or lifted by `[autonomy]`; `skip` lists the waived ones               |
| `review`          | Your settings reach `review.independence`; shows the level                                                                                                |
| `signing-key`     | Reads the file a nonempty `PLAN_SIGNING_KEY` or git's `user.signingkey` names, leading `~` replaced by `$HOME`; unreadable, it is `owner`, not a finding  |

Doctor only reads. It never fixes anything, fetches, changes git config, runs lint or tests, or
judges scope (the hooks and `koryph merge` do).

## Known limits

- With `status.showUntrackedFiles=no`, an untracked file does not count against a clean checkout.
