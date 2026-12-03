<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Secrets and permissions

## Vault

Secrets live in Proton Pass. They reach a process only through `pass-cli run`, with a
`pass://<vault>/<item>/<field>` reference the owner gives:

```sh
TOKEN=pass://<vault>/<item>/<field> pass-cli run -- <command>
```

- Agents never run `pass-cli`: the Claude baseline denies it, and AGENTS.md forbids it to
  every harness. These are tool permissions, not an OS sandbox; the
  owner runs commands that need secrets.
- Never print, copy or store a secret value: no `.env` files, no config files, no logs, no
  transcripts.
- A command that needs a secret takes it from its environment or stdin, never from an argument.

**Status:** planned. Access will later be limited to a named set of vaults.

## Hosts

Compute hosts hold no keys or credentials, run no agents, and receive code only as git bundles over
SSH ([compute hosts](../../assets/docs/compute.md)). Agent tools are denied reading `~/.ssh`.

## Agent permissions

Each harness is restricted by its own mechanism; the git hooks are the backstop for every
harness and person.

- **Claude Code:** the project's `.claude/settings.json` holds the baseline
  `.koryph/harness/claude/settings.json`, which `koryph doctor` checks. It denies
  `koryph approve`, `merge`, `push`, `release` and `setup`, raw git pushes, merges, rebases,
  tags and config, hook bypasses, `pass-cli` and reading `~/.ssh` and `~/.config/koryph/`, and
  asks before editing `AGENTS.md` or harness settings. A project may drop the rules of a step
  `[autonomy]` delegates, or waive a rule with a reason in `koryph.toml`.
- **Roles:** `koryph enter` writes a sub-agent per role in `.claude/agents/`; the reviewer and
  auditor get no editing tools. In Codex and Grok, the command `koryph role` prints gives them
  a `read-only` sandbox ([configuration](../user/config.md#the-users-settings)).

Releasing, enabling hooks, changing git config, changing the host pool and running `pass-cli`
are the owner's; approving, merging and pushing too, unless
[autonomy](../../assets/docs/workflow.md#autonomy) delegates them.

## Trust lists

Each project commits these lists in git's allowed-signers format (ssh-keygen(1) ALLOWED SIGNERS),
read from its own `main`. Trust in one project grants nothing in another.

| File              | Lists                                                                                   |
| ----------------- | --------------------------------------------------------------------------------------- |
| `trust/approvers` | keys whose SSH signature approves a plan                                                |
| `trust/authors`   | identities that may author commits (approvers may as well)                              |
| `trust/delegates` | keys whose signature approves or merges where `[autonomy]` delegates the step; optional |

- **Add a contributor:** a plan that adds their line to `trust/authors` (or `trust/approvers`),
  approved by the owner. It takes effect once merged.
- **Remove one:** a plan that deletes their line. It takes effect once merged.

## Signing

An approval, a done commit and a release tag must carry an SSH signature from a key in
`trust/approvers` on `main` (or in `trust/delegates`, where a
[delegated](../../assets/docs/workflow.md#autonomy) step allows), so an OpenPGP signature
trusted by the local keyring does not count. Without `trust/approvers` on `main`, nothing is
approved and no plan's work is accepted. `koryph approve`, `merge` and `release` sign with git's
`user.signingkey` for this repository, unless `PLAN_SIGNING_KEY` names another key for one run.
The key stays on disk for now, so a signature shows the owner's deliberate act, not proof
against a rogue local process.

## Commit identity

Every commit's author email must be a principal in `trust/authors` or `trust/approvers` on
`main`; the pre-commit hook refuses any other, `git am` runs the same checks through
pre-applypatch and applypatch-msg, and `koryph merge` rechecks every commit. Set it per clone
with `git config user.email`.
Agents commit with the clone's identity and are credited in `Co-Authored-By` trailers.

## Secret scanning

`gitleaks` scans staged changes on every commit and, on every push, what the ref's old tip
lacks: a new ref's whole history. A finding
blocks the commit. Never bypass it. Remove the secret and rotate it.

## Known limits

The owner's review, at each merge or push the owner keeps and at each release, is the backstop
for all of these.

- **Hooks run the `koryph` on `PATH`.** A local user who puts another `koryph` first runs
  theirs; `git am` applies a patch before its hooks run. `koryph merge` re-checks every
  commit's files, author and `Plan:` trailer against the plan on `main`.
- **gitleaks does not scan merge commits' diffs.** `main` has none, and `koryph merge` refuses
  a branch that contains one.
- **Harness deny rules match command text.** They cannot list every spelling of a hook bypass or
  a piped shell; a bypassed commit is still checked at `koryph merge` and push. The rules guide
  agents; they are not a boundary.
- **The trailer hook rewrites messages with `git interpret-trailers`.** A clone's `trailer.*`
  settings may change them; `koryph merge` then refuses a commit without its `Plan:` trailer.
