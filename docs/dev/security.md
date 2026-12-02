<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Secrets and permissions

## Vault

Secrets live in Proton Pass. They reach a process only through `pass-cli run`, with a
`pass://<vault>/<item>/<field>` reference the owner gives:

```sh
TOKEN=pass://<vault>/<item>/<field> pass-cli run -- <command>
```

- Agents never run `pass-cli`: `.claude/settings.json` denies it to Claude and Grok, and
  AGENTS.md forbids it to every harness. These are tool permissions, not an OS sandbox; the
  owner runs commands that need secrets.
- Never print, copy or store a secret value: no `.env` files, no config files, no logs, no
  transcripts.
- A command that needs a secret takes it from its environment or stdin, never from an argument.

**Status:** planned. Access will later be limited to a named set of vaults.

## Hosts

Compute hosts hold no keys and no credentials, and run no agents; they receive code only as
git bundles over SSH. The laptop's SSH keys stay on the laptop; agent tools are denied reading `~/.ssh`.

## Agent permissions

Each harness is restricted in its own configuration (`.claude/settings.json`, which Claude and
Grok both read, and the Codex profiles). The git hooks are
the backstop that applies to every harness and every person:

| Action                                                       | Who may                                         |
| ------------------------------------------------------------ | ----------------------------------------------- |
| Commit on `plan/<slug>` within the plan's files              | implementers, owner                             |
| Commit `specs/`, `plans/`, `docs/` on `main`                 | owner (and planning sessions the owner runs)    |
| Approve a plan (`make approve`, signed)                      | owner only                                      |
| Merge, change git config, enable hooks, change the host pool | owner only                                      |
| Push (`make push`)                                           | agents may start it; the owner approves it      |
| Edit `AGENTS.md`, hooks, harness settings                    | through an approved plan; agents must ask first |
| Run `pass-cli`                                               | owner only                                      |

## Trust lists

Each project commits two lists in git's allowed-signers format (ssh-keygen(1) ALLOWED SIGNERS),
read from its own `main`. Trust in one project grants nothing in another.

| File              | Lists                                                      |
| ----------------- | ---------------------------------------------------------- |
| `trust/approvers` | keys whose SSH signature approves a plan                   |
| `trust/authors`   | identities that may author commits (approvers may as well) |

Until `trust/` exists on `main`, `allowed_signers` serves both roles, for one release. Once it
does, every existing clone reruns `make setup` so git shows signatures against `trust/approvers`.

- **Add a contributor:** a plan that adds their line to `trust/authors` (or `trust/approvers`),
  approved by the owner. It takes effect once merged.
- **Remove one:** a plan that adds `valid-before="YYYYMMDD"` to their line. Signatures made
  before that date still verify; from that date they approve and author nothing. Validity options
  follow OpenSSH (local time unless the time ends in `Z`).

## Signing

An approval must be an SSH signature from a key in `trust/approvers` on `main`, so an OpenPGP
signature trusted by the local keyring does not count. Without `trust/approvers` on `main`,
nothing is approved and no plan's work is accepted. `make approve` signs with git's
`user.signingkey` for this repository, unless `PLAN_SIGNING_KEY` names another key for one run.
The key stays on disk for now, so a signature shows the owner's deliberate act, not proof
against a rogue local process.

## Commit identity

Every commit's author email must be a principal in `trust/authors` or `trust/approvers` on
`main` at the commit's date; the pre-commit hook refuses any other, `git am` runs the same
checks through pre-applypatch and applypatch-msg, and `make merge` rechecks every commit. koryph's own checkout
gets pre-applypatch when it self-hosts. Set it per clone with `git config user.email`.
Agents commit with the clone's identity and are credited in `Co-Authored-By` trailers.

## Secret scanning

`gitleaks` scans staged changes on every commit and the pushed range on every push. A finding
blocks the commit. Never bypass it. Remove the secret and rotate it.

## Known limits

- **Hooks run from the worktree they check.** git loads `.githooks/` (the forwarders) and the
  `assets/hooks/` and `assets/scripts/` they call from the working tree, so an edit to any of
  them, staged or not, takes effect at the next hook run. With `git am` the patch is applied
  before its hooks run, so a patch that changes the checks is checked by its own version. `make merge` re-checks every commit's files against the plan on `main`, from `main`'s
  scripts.

- **Patch imports and approvals, edge cases.** Each refuses rather than admits:
  `git rebase --apply` on a plan branch is refused (the scope guard sees a detached `HEAD`;
  `make merge` uses the default backend); `git am --committer-date-is-author-date` checks an
  author's validity at the current time; a key comment that starts with `valid-before=` is read
  as an expiry; restoring an untracked draft plan after a refused approval stops with an error.

- **gitleaks does not scan merge commits' diffs.** `main` has none, and `make merge` refuses a
  branch that contains one.

- **Harness deny rules match command text.** They cannot list every spelling of skipping hooks
  (for example `-n` grouped with other short options). A commit made that way is still checked
  at `make merge` (every commit's files against the plan) and at push (secrets).

- **A new branch's secret scan can be wider than needed.** The pre-push hook skips only commits
  the destination's branch and tag tips reach, if this clone has those tips. History reachable
  only through an annotated tag the clone lacks is scanned again. If the destination
  advertises more branch and tag tips that this clone has as commits than the system's argument
  limit allows, a new ref's push fails. Both err toward
  refusing, never toward skipping a secret.

- **The trailer hook rewrites messages with `git interpret-trailers`.** Adding a trailer to a
  `git commit -F` message may drop a `#` line that sits between existing trailers. Clones with
  their own trailer configuration (`trailer.*`, including `trailer.separators`) or a
  non-default comment character are unsupported; in such a clone a disagreeing `Plan:` mixed
  into a footer may be kept as text instead of refused. The trailers label commits; no guard
  depends on them.

- **The format check assumes ordinary paths.** `fmt.sh` skips installed files by their path
  relative to the repository root. A symbolic link into or out of `.koryph/`, a checkout
  reached through a symlinked directory, or a relative `TMPDIR` may put a file on the wrong
  side of that rule. The result is a file formatted or checked when it should not be, never a
  guard skipped.

- **The bash version guard is tested by simulation.** The suite runs scripts with
  `BASH_VERSION` set to 3.2 under the dev shell's bash; it does not prove the scripts parse
  under a real bash 3.

The owner's review of each merge and push is the backstop for all of these.
