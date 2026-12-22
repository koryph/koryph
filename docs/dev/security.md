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
- Orca's runtime token is Orca's, not the project's: `koryph setup` reads it from Orca's runtime
  file, sends it only to that runtime's socket and never prints or stores it
  ([Orca spec](../../specs/orca.md) F21).

**Status:** planned. Access will later be limited to a named set of vaults.

## Hosts

[Compute host rules](../../assets/docs/compute.md#host-rules). Agent tools are denied reading
`~/.ssh`.

## Agent permissions

Each harness is restricted by its own mechanism; the git hooks are the backstop for every
harness and person.

- **Claude Code:** the project's `.claude/settings.json` holds the baseline
  `.koryph/harness/claude/settings.json`, which `koryph doctor` checks. It denies
  `koryph approve`, `merge`, `rebase`, `push`, `release`, `setup` and `host`, as commands and as the make include's
  targets, `koryph onboard`, also through `nix run` and `nix develop`, raw git pushes, merges, rebases,
  tags and config, hook bypasses, `pass-cli` and reading `~/.ssh` and `~/.config/koryph/`. Shell commands that name
  `~/.config/koryph/` are denied too. It also denies
  `git reset --hard`, `npx`, `sudo`, a bare `sh`, `bash` or `zsh` and each with `-`, `-s`, `-e` or `-eu`, reading `.env` files, editing `.koryph/`,
  `git update-ref` and signing or skipping hooks in `git commit`. It asks before editing
  `AGENTS.md` or harness settings, and asks before `curl` and `wget`. A project may drop the rules of a step
  `[autonomy]` delegates, or waive a rule with a reason in `koryph.toml`.
- **Roles:** `koryph role` sets each harness's read-only sandbox for the reviewer and auditor
  when it starts them ([starting a role](../user/config.md#starting-a-role)).

Enabling hooks, changing git config, changing the host pool and running `pass-cli` are the owner's.
[Workflow authority](../../assets/docs/workflow.md#autonomy).

## Trust lists

Each project commits these lists in git's allowed-signers format (ssh-keygen(1) ALLOWED SIGNERS),
read from its own `main`. Trust in one project grants nothing in another.

| File              | Lists                                                                                   |
| ----------------- | --------------------------------------------------------------------------------------- |
| `trust/approvers` | keys whose SSH signature approves a plan                                                |
| `trust/authors`   | identities that may author commits (approvers may as well)                              |
| `trust/delegates` | Optional keys allowed to sign [delegated steps](../../assets/docs/workflow.md#autonomy) |

Contributor changes: [development workflow](../../assets/docs/workflow.md).

## Signing

Approval and done commits require `trust/approvers` on `main` and an SSH signature accepted by the
[autonomy rules](../../assets/docs/workflow.md#autonomy). Release tags:
[release signing](../../assets/docs/workflow.md#autonomy). `koryph approve`, `merge` and
`release` take the key path from a nonempty `PLAN_SIGNING_KEY` or fall back to git's effective
`user.signingkey`. They expand a leading `~` to `$HOME` and refuse if the resulting file cannot
be read. A valid signature identifies the signing key; any local process with access to that key
can sign.

## Commit identity

[Author identity guard](../../assets/docs/workflow.md#guard-rails). Set the clone's author email
with `git config user.email`.
Agents commit with the clone's identity and are credited in `Co-Authored-By` trailers.

## Secret scanning

[Secret scan scope](../../assets/docs/workflow.md#guard-rails). A finding
blocks the commit. Never bypass it. Remove the secret and rotate it.

## Known limits

[Owner review](../../assets/docs/workflow.md#autonomy) is the backstop for these limits.

- **Hooks run the `koryph` on `PATH`.** A local user who puts another `koryph` first runs
  theirs; `git am` applies a patch before its hooks run. `koryph merge` re-checks every
  commit's files, author and `Plan:` trailer against the plan on `main`.
- **The hooks' gitleaks scan skips merge commits' diffs.** `main` has none, and `koryph merge`
  refuses a branch that contains one. The scan before a remote job reads them.
- **Harness deny rules match command text.** They cannot list every spelling of a hook bypass or
  a piped shell; a bypassed commit is still checked at `koryph merge` and push. The rules guide
  agents; they are not a boundary. `make -s approve` or a make variable assignment after `make`
  is not matched either; the recipes still run each command's normal checks.
- **The trailer hook rewrites messages with `git interpret-trailers`.** A clone's `trailer.*`
  settings may change them; `koryph merge` then refuses a commit without its `Plan:` trailer.
- **A link inside an HTML comment** counts as a `docs/` index entry for `koryph lint`.
- **`koryph diff` returns the pager's status**, so a `git diff` that fails (a shallow clone
  without the merge base) reports success whenever the pager exits 0.
- **An empty `core.hooksPath` reads as unset**: setup, enter, doctor and push see the hooks as
  installed while git runs none. The remedy is to remove the setting where it is set.
- **A first push of `main` to an empty remote is not checked for merge records**; its secrets are.
- **Grok may run a read-only role without its sandbox.** koryph asks Grok for the read-only
  sandbox for the reviewer and auditor; Grok goes on with a warning when it cannot apply it, so
  read-only is requested there, not guaranteed.
- **A read-only role's Claude sandbox is in the `--settings` that `koryph role` starts Claude
  Code with.** As a sub-agent of another session it runs under that session's settings, still
  without Edit and Write. The sandbox's temporary directory stays writable; a command that writes
  to a denied path fails.
- **A read-only role's sandbox may not keep it from a cockpit host's socket.** Codex's read-only
  sandbox let a reviewer list and capture Rex panes. The reviewer role's rule never to run a
  cockpit host's command ([reviewer](../../assets/roles/reviewer.md)) guides it; nothing enforces
  it.
