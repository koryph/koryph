<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Troubleshooting

## Refusals

```text
koryph <command or hook>: refused <what>: <why>. Next: <one action> (owner|you)
```

`(you)` means the action is yours; `(owner)` means ask the owner, for example to approve a
plan. A refusal is the workflow working: do the `Next:` action, never bypass it.
The command then exits with status 3. When koryph itself fails, the command ends with
`Next: koryph doctor` and exits with status 4. `koryph enter` prints either as a warning,
adding `koryph enter: warning: ` and omitting a refusal's `refused <what>: `, and exits 0
([entering the dev shell](install.md#entering-the-dev-shell)). An unknown command prints the
command list and exits with status 2. Every command takes `-h`, which prints its help, as
`koryph help <command>` does: its operands, flags, environment variables and exit statuses. Any
other word that starts with `-` before the first operand and is no flag of the command prints the
command's usage and exits with status 2. `koryph doctor` exits
1 when it finds a problem ([koryph doctor](#koryph-doctor)). `koryph job` exits with its line's
exit status ([recorded jobs](jobs.md#running-one)), unless the job's record could not be written,
which is 4, or with 128 plus the signal's number when a
signal kills the line or `koryph job` receives SIGINT, SIGTERM or SIGHUP. When `koryph remote` runs its job, it ends
with the job's exit status, except as [compute hosts](../../assets/docs/compute.md#commands)
states.

## koryph doctor

`koryph doctor` prints one status line per check, then a verdict: exit 0 for
`installation OK: a refusal is policy, not breakage`, exit 1 for
`installation BROKEN: <n> findings`. Above the `harness:claude` line it lists the missing rules the
check still requires, one per line, as `ask <rule>` or `deny <rule>`.

| Line    | Meaning                                                                                                                       |
| ------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `ok`    | The check passed                                                                                                              |
| `FAIL`  | A failed or crashed check. A `Next:` action appears when the check supplies one                                               |
| `owner` | Needed by whoever approves, merges or releases (a signing key); never a failure                                               |
| `warn`  | Past a limit the check reports; never a failure                                                                               |
| `skip`  | Skipped by a `[[doctor.skip]]` entry with a reason ([configuration](config.md)), waiver, no known harness or Orca not `ready` |

| Check             | Passes when                                                                                                                                                                                                                                                                                                                                              |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `version`         | `.koryph/VERSION` matches this build's stamp and the other files there are exactly this build's embedded files, byte for byte                                                                                                                                                                                                                            |
| `hooks`           | Every expected hook has the exact generated contents and its owner execute bit set; `core.hooksPath` is unset, empty or the clone's hooks directory                                                                                                                                                                                                      |
| `main`            | Always; shows the main branch and where its name came from                                                                                                                                                                                                                                                                                               |
| `tool:git`        | `git` is on `PATH`                                                                                                                                                                                                                                                                                                                                       |
| `tool:gitleaks`   | `gitleaks` is on `PATH`                                                                                                                                                                                                                                                                                                                                  |
| `tool:ssh-keygen` | `ssh-keygen` is on `PATH`                                                                                                                                                                                                                                                                                                                                |
| `config`          | `koryph.toml` on `main` loads and has no unknown keys; shows the `[autonomy]` settings                                                                                                                                                                                                                                                                   |
| `size`            | `HEAD` is a commit; shows the product lines of the files in it; `warn` past a nonzero `refinement.ceiling`; `skip` when `koryph.toml` does not load                                                                                                                                                                                                      |
| `trust`           | `trust/approvers` and `trust/authors` are on `main`, each entry of those and `trust/delegates` reads as OpenSSH reads it, and your author email is listed                                                                                                                                                                                                |
| `plan`            | On `plan/<slug>`: the plan is on `main`, approved, and its approval is signed by a key that counts                                                                                                                                                                                                                                                       |
| `primary`         | The primary checkout is on `main` and has no uncommitted or untracked changes                                                                                                                                                                                                                                                                            |
| `skills`          | Every skill in `.agents/skills/` holds what [skills](skills.md#what-doctor-checks) allows; names them; `warn` past a limit                                                                                                                                                                                                                               |
| `plan-skills`     | Every plan on `main` has front matter that closes, if it opens one, and parses; each not `done` names at most three skills, each installed; `skip` when `koryph.toml` does not load                                                                                                                                                                      |
| `guides`          | Every name in `[guides] off` is an installed guide; shows them; warns, failing nothing, for each file tracked on `main` that declares a major no version page lists, naming the page that applies in its place or none, for each declared value it cannot read, and for each declaring file that does not parse; `skip` when `koryph.toml` does not load |
| `pointer`         | `AGENTS.md` contains the literal text `.koryph/AGENTS.md`                                                                                                                                                                                                                                                                                                |
| `steering`        | Always; `warn` names each of Objectives, Users and markets, Team and Constraints that `specs/project.md` on `main` lacks or leaves empty, and each line marked `(unconfirmed)`                                                                                                                                                                           |
| `harnesses`       | Your settings file reads; shows its harnesses and warnings, or `skip` when you list no known harness                                                                                                                                                                                                                                                     |
| `harness:claude`  | With `claude` listed: `.claude/settings.json` holds every baseline rule not waived, or lifted by `[autonomy]`; `skip` lists the waived ones                                                                                                                                                                                                              |
| `orca`            | With `orca.enabled`: `orca status --json` reads a runtime `ready` and a version at or above this koryph's minimum Orca; shows both                                                                                                                                                                                                                       |
| `orca:settings`   | With `orca.enabled`: Orca's settings read; their default, and each override for `claude`, `codex` or `grok`, is a permission koryph knows and not `full-access`; and "Let coordinators approve worker permission prompts" matches `orca.supervisor_approves`; shows six of their keys                                                                    |
| `orca:processes`  | With `orca.enabled`: no running `claude`, `codex` or `grok` carries a flag that lifts its prompts or its sandbox; names each that does                                                                                                                                                                                                                   |
| `orca:clone`      | With `orca.enabled`: Orca lists the primary checkout and shows the worktrees git made; `warn` names the command; `skip` unless the runtime is `ready`                                                                                                                                                                                                    |
| `review`          | Your settings reach `review.independence`; shows the level                                                                                                                                                                                                                                                                                               |
| `signing-key`     | Reads the file a nonempty `PLAN_SIGNING_KEY` or git's `user.signingkey` names, leading `~` replaced by `$HOME`; unreadable, it is `owner`, not a finding                                                                                                                                                                                                 |

Doctor only reads. It never fixes anything, fetches, changes git config, runs lint or tests, or
judges scope (the hooks and `koryph merge` do).

With `orca.enabled` on, doctor runs `orca`, `sqlite3` and `ps` on this machine, writes only its
own temporary directory, removed in every outcome, and leaves Orca's store, the harnesses' homes
and the clone unchanged. `orca:settings` reads a copy of Orca's profile database and warns for
another agent at `full-access` and for telemetry or artifact sharing on.

With `orca.enabled` and `orca.configure` on and Orca running at this koryph's minimum version or
later, `koryph setup` moves the full-access permissions `orca:settings` fails on to `own`. It
succeeds only when Orca's runtime and store agree before and after
([Orca spec](../../specs/orca.md) F21,
[setup](install.md#setup-owner-once-per-clone)); if setup refuses, and for the approvals switch,
set them in Orca's window.

## `koryph onboard` refuses

Its refusal names the next step, and running it again is safe. Four need more than their line says.

- **The project runs koryph already, and `origin`'s `main` lacks a file.** The files were not all needed
  before, for example without Claude. Keep the hooks. Add what the refusal names by a plan, each
  [as the command writes it](install.md#the-bootstrap-owner-once-per-project), then run
  `koryph role onboarder`.
- **Hooks of koryph's are installed, but the bootstrap is not on `origin`.** `trust/approvers` is not
  there either, so `koryph setup` ran too early, and its hooks would stop the bootstrap commit. Remove
  the files the refusal names from the clone's git directory, or only the `koryph hook` call from a hook
  that is yours.
- **`origin` did not take the push,** as one that protects its main branch does. The bootstrap
  commit stays on the local `main` and no hook is installed. Push it, by the id the refusal names, to
  a branch (`git push origin <id>:refs/heads/<branch>`) and bring it to the remote's `main` by the
  remote's rules. If they made another commit of it, the two branches have diverged. Then run
  `git fetch origin` and check three things: `git ls-tree -r --name-only origin/main` lists the seven
  files, `git log origin/main..main` lists the bootstrap commit alone, and `git status --short` prints
  nothing. Only then drop the local commit with `git reset --keep origin/main`.
- **A file of the project's own does not pass where the hooks already run.** Correct it through a
  plan ([what each must hold](install.md#the-bootstrap-owner-once-per-project)).

## `koryph.toml` on `main` does not load

The commit guard and `koryph approve` then refuse, so no plan can correct the file. The owner does:

- While the commit that broke it is not pushed, reset `main` to the commit before it.
- Once it is pushed, correct the file on `main` in a fresh clone where `koryph setup` has not run,
  push it, and run `git pull --ff-only` here.

For a key that a newer koryph no longer reads, see [configuration](config.md#koryphtoml).

## Known limits

- With `status.showUntrackedFiles=no`, an untracked file does not count against a clean checkout.
