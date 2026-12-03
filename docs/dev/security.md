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

Compute hosts hold no keys or credentials, run no agents, and receive code only as git bundles over
SSH ([compute hosts](../../assets/docs/compute.md)). Agent tools are denied reading `~/.ssh`.

## Agent permissions

Each harness is restricted in its own configuration (`.claude/settings.json`, which Claude and
Grok both read, and the Codex profiles); the git hooks are the backstop for every harness and
person. Approving a plan, merging, changing git config, enabling hooks, changing the host pool and
running `pass-cli` are owner only; agents may start `make push`, and ask first before editing
`AGENTS.md`, hooks or harness settings ([workflow](../../assets/docs/workflow.md)).

## Trust lists

Each project commits two lists in git's allowed-signers format (ssh-keygen(1) ALLOWED SIGNERS),
read from its own `main`. Trust in one project grants nothing in another.

| File              | Lists                                                      |
| ----------------- | ---------------------------------------------------------- |
| `trust/approvers` | keys whose SSH signature approves a plan                   |
| `trust/authors`   | identities that may author commits (approvers may as well) |

- **Add a contributor:** a plan that adds their line to `trust/authors` (or `trust/approvers`),
  approved by the owner. It takes effect once merged.
- **Remove one:** a plan that deletes their line. It takes effect once merged.

## Signing

An approval must be an SSH signature from a key in `trust/approvers` on `main`, so an OpenPGP
signature trusted by the local keyring does not count. Without `trust/approvers` on `main`,
nothing is approved and no plan's work is accepted. `make approve` signs with git's
`user.signingkey` for this repository, unless `PLAN_SIGNING_KEY` names another key for one run.
The key stays on disk for now, so a signature shows the owner's deliberate act, not proof
against a rogue local process.

## Commit identity

Every commit's author email must be a principal in `trust/authors` or `trust/approvers` on
`main`; the pre-commit hook refuses any other, `git am` runs the same
checks through pre-applypatch and applypatch-msg, and `make merge` rechecks every commit. Set it per clone with `git config user.email`.
Agents commit with the clone's identity and are credited in `Co-Authored-By` trailers.

## Secret scanning

`gitleaks` scans staged changes on every commit and, on every push, what the ref's old tip
lacks: a new ref's whole history. A finding
blocks the commit. Never bypass it. Remove the secret and rotate it.

## Known limits

The owner's review of each merge and push is the backstop for all of these.

- **Hooks run from the worktree they check.** An edit under `.koryph/` (refused unless a plan
  names it) takes effect at the next hook run, and `git am` applies a patch before its hooks run;
  `make merge` re-checks every commit against the plan from `main`'s scripts.
- **gitleaks does not scan merge commits' diffs.** `main` has none, and `make merge` refuses a
  branch that contains one.
- **Harness deny rules match command text.** They cannot list every spelling of a hook bypass or
  a piped shell; a bypassed commit is still checked at `make merge` and push. The rules guide
  agents; they are not a boundary.
- **The trailer hook rewrites messages with `git interpret-trailers`.** A `git commit -F`
  message may lose a `#` line between trailers, and a clone's `trailer.*` settings may change
  them. No guard depends on trailers.
- **The format check assumes ordinary paths.** Symlinks into or out of `.koryph/` or a relative
  `TMPDIR` can format or check a file that should not be, never skip a guard.
