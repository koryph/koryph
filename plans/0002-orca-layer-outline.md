---
status: draft
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0002: Orca layer outline (after the spike passes)

An outline only; it becomes a full plan once spike 0000 has a result.

## Components

| Where                                            | Purpose                                                                                                                                                                                                                                                        |
| ------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| this repository                                  | the `koryph` CLI and the assets it installs ([decision 0003](../docs/decisions/0003-project-assets.md)), including the compute runner                                                                                                                          |
| `koryph/koryph-plugin` (created after the spike) | the Orca plugin (TypeScript worker): policy guards, per-project account pinning, panels for what Orca's own views lack. Its own repository because Orca requires `orca-plugin.json` at the root. It installs its workflow with `koryph init`, like any project |

Settings that belong to a person or machine (pinned accounts, hosts, paths) live in
`~/.config/koryph/` or in Orca's own plugin settings; facts a project owns (its `koryph.toml`,
trust lists) stay in its repository.

## Two roles

koryph **extends Orca** (the plugin) and **sets up and upgrades project assets** (the CLI). The
CLI is a facade, never a wrapper:

- **Facade:** it may call the Orca CLI as one step of a setup or upgrade it owns.
- **Wrapper, refused:** anything that maps one-to-one to an Orca command (registering a
  repository, adding an account, installing a plugin). The user runs Orca's command.

## What Orca already does (do not rebuild)

Read from Orca's repository on 2026-12-01; re-verify each during the spike.

| Need                         | Orca provides                                                                                                      | So koryph                                                               |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------- |
| Version compatibility        | the plugin manifest's `engines.orca` is a minimum; an older Orca refuses to load the plugin                        | records only that minimum (`ORCA_MIN`, copied into each project's lock) |
| Plugin settings and storage  | `contributes.settings`, read with `settings.get`; plugin storage and secrets                                       | keeps account pins and plugin options there, not in a koryph-owned file |
| Plugin install and update    | `orca plugin install owner/repo[@ref]`, `orca plugin update`; a worker plugin needs the user's approval on install | documents the command; never approves on the user's behalf              |
| Guards before an agent acts  | hooks `agent.launch.before`, `agent.tool.before`, `workspace.create.before`, with `onError: deny`                  | writes guards as hooks in the plugin                                    |
| Health                       | `orca status --json`, `orca plugin list`, `orca plugin validate`                                                   | has doctor read these; adds no health system                            |
| Hosts and task orchestration | `orca host`, environments, `orca orchestration`                                                                    | adds no host registry or tracker sync to the CLI                        |
| Per-project account pinning  | nothing: `orca account select` is host-wide                                                                        | builds this in the plugin                                               |

Orca's CLI has no settings command, so koryph does not write Orca's settings files. Doctor
reports a risky setting (bypass permissions, telemetry) and the user changes it in Orca.

The plugin runs each agent inside its project's dev shell by rewriting the launch command to
`direnv exec <worktree> <command>`, so projects need no `orca.yaml`.

## Contributor onboarding

A project never requires koryph or Orca: a fresh clone builds and tests with `nix develop` and
`make`. koryph is how a contributor works with agents in parallel.

| Step                  | Command                                                                                 | Notes                                                                 |
| --------------------- | --------------------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| 1. Orca               | install the desktop app from its GitHub release                                         | `koryph doctor` reports an Orca older than the minimum                |
| 2. koryph CLI         | `nix profile install git+ssh://git@github.com/koryph/koryph?ref=refs/tags/<tag>#koryph` | needed to install or upgrade assets, not to work in a project         |
| 3. Plugin             | `orca plugin install koryph/koryph-plugin@<tag>`, then approve it in Orca               | Orca's own command                                                    |
| 4. Accounts           | `orca account add` per subscription                                                     | Orca's own command; each contributor's own subscriptions              |
| 5. Project            | `orca repo add --path <path>`, then pin its accounts in the plugin's settings           | Orca's own command                                                    |
| 6. Compute (optional) | edit `~/.config/koryph/hosts`                                                           | the installed compute runner reads it ([0006](0006-compute-asset.md)) |

The `koryph host`, `koryph trust` and `koryph tracker` commands sketched below are not CLI
commands ([decision 0003](../docs/decisions/0003-project-assets.md)). When this outline becomes
a plan, each becomes plugin behaviour, an installed script or a documented manual step.

### Each contributor's own compute farm

Hosts belong to the person, not the project: `~/.config/koryph/hosts` on each dev machine.

- `koryph host add <alias> --platform x86_64-linux` registers a machine the contributor can
  reach over SSH; `koryph host bootstrap <alias>` prepares it (Nix, a job account, slot locks,
  cache directories) from koryph's provisioning recipe, never by hand;
  `koryph host check <alias>` verifies it; `koryph host on|off` as today.
- Hosts stay keyless and run no agents; the contributor's own SSH key and network (tailnet or
  otherwise) reach them.
- A project may name hosts it is allowed to use (for example a private project limiting where
  its code is sent); koryph refuses others for that project.

## Signing and trust

### Two roles, two lists (in each project, read from `main`)

| File              | Grants                                      | Checked by                  |
| ----------------- | ------------------------------------------- | --------------------------- |
| `trust/approvers` | approving plans (signed approval commit)    | scope guard, `make merge`   |
| `trust/authors`   | committing to the project (author identity) | pre-commit author check, CI |

An approver is also an author. A project's existing `allowed_signers` becomes
`trust/approvers` plus `trust/authors` when it adopts this.

### Granting and revoking (the process)

1. The contributor creates a signing identity (below) and opens a pull request that adds it to
   `trust/authors` (and, when proposed, `trust/approvers`), with a short justification.
2. An existing approver reviews it and approves the change as a signed plan; the list changes
   only through that plan, never directly on `main`.
3. Revocation removes the identity in the same way. With SSH keys, the entry is kept with a
   `valid-before` date instead of being deleted, so signatures made before revocation still
   verify.
4. `koryph trust grant|revoke|list` drafts these changes; it never signs or merges on anyone's
   behalf.

### Signing method per project

|                             | Private project                        | Public project                               |
| --------------------------- | -------------------------------------- | -------------------------------------------- |
| Method                      | SSH signing keys (`gpg.format ssh`)    | Sigstore keyless signing (`gitsign`)         |
| Identity in the trust lists | public key per person                  | OIDC identity (email + issuer) per person    |
| Record                      | signature in the commit only           | also a public transparency-log entry (Rekor) |
| Why                         | nothing about the project is published | anyone can verify without exchanging keys    |

The method is set once per project (`trust.method` in `koryph.toml`). Sigstore would publish identities and
commit metadata to a public log, which is wrong for a private project. GitHub shows SSH-signed
commits as Verified when the key is uploaded; it does not show Sigstore signatures as Verified,
so a public project verifies them in CI instead.

The shared workflow's signature check (today `git_with_main_signers` in `scripts/plan.sh`)
becomes method-aware: SSH verification against `trust/approvers`, or `gitsign verify` against the
listed identities.

## Private and public projects

| Concern               | Private                                       | Public                                 |
| --------------------- | --------------------------------------------- | -------------------------------------- |
| Signing               | SSH keys                                      | Sigstore                               |
| Compute               | only hosts the project allows                 | contributors' own hosts                |
| Tracker               | shared server on the owner's network, or none | public issues or a public tracker repo |
| Orca relay, telemetry | off                                           | contributor's choice                   |

## Trackers

Intent (specs, plans) lives in the repository; coordination (status, claims, dependencies) in
a tracker. Each project declares its tracker in the repository, because which tracker it uses is
project-specific:

```toml
# in koryph.toml (no secrets)
[tracker]
kind = "beads"                       # beads | github | linear | none
remote = "git@github.com:<owner>/<project>-beads.git"
server = "ssh://<compute-host>"      # optional shared Dolt server, reached through an SSH tunnel
prefix = "<prefix>"
access = "docs/dev/tracking.md#access"   # how a contributor gets access
```

Connecting a contributor to the tracker (owner to be decided, not the asset CLI): for Beads it clones the tracker
repository beside the project, points `BEADS_DIR` at it through the dev shell, and uses the
shared server when one is declared and reachable; for GitHub Issues it needs nothing beyond
repository access; for Linear it asks for the contributor's own token through their vault. If
access is missing, it prints the project's `access` page instead of failing silently.

### A shared tracker server on a compute host

A project may run its Dolt server on one of the owner's always-online compute hosts. koryph keeps
the host rules:

- the server listens on `127.0.0.1` only; `koryph` opens `ssh -N -L <port>:127.0.0.1:<port> <host>`
  and points `bd` at the local end;
- it runs under its own account with a password from the vault, and its data directory is
  unreadable by compute job accounts;
- backups are started from the user's machine: koryph pulls through the tunnel and pushes to the
  tracker repository, so the host never holds a forge credential; a rebuilt host is restored
  from that repository;
- it is set up by koryph's provisioning recipe, never by hand;
- contributors get an SSH key on the host restricted to forwarding that port
  (`restrict,port-forwarding,permitopen="127.0.0.1:<port>"`), no shell.

Claims are atomic only on a shared server or a hosted tracker. A tracker synchronised by
`bd dolt pull/push` alone cannot stop two contributors claiming the same issue, so such a
project assigns work through the owner or pull requests instead.

### Keeping issues and plans in step

The links stay one-way, as today: a plan's `issue:` names its issue; commits carry `Issue:`
trailers; docs and code never cite ids. koryph keeps the two sides consistent without new hooks:

| Event                        | Tracker update                                                                             |
| ---------------------------- | ------------------------------------------------------------------------------------------ |
| plan drafted                 | an issue exists, linked from the plan's `issue:` (koryph creates it if asked)              |
| plan approved (signed)       | the issue becomes ready                                                                    |
| `plan/<slug>` branch created | the issue is claimed by that worker's actor                                                |
| merged                       | the issue is closed with the merged commits listed; GitHub Issues close through `Fixes #n` |

`koryph tracker sync` reconciles both sides and reports drift (a done plan with an open issue,
an issue pointing at a missing plan); it changes the tracker only, never the repository. The
Orca plugin can call the same adapter when it sees a branch created or merged. Adapters
(`beads`, `github`, `linear`) implement one small interface: ready, claim, note, close, link.

Open question (to decide before this becomes a plan): **repository access.** Contributors push
branches and open pull requests; the owner merges. Forks for those without push rights.

Each project documents only what is specific to it (how to join its `trust/authors`, which
hosts it allows) and points to koryph's docs for the rest.

## Adoption by a project

Each project adopts koryph through its own signed plan: `koryph init`, then the upgrade notes
of that release ([project-assets](../specs/project-assets.md)). A fresh clone of the project
still works with no koryph installed.

## Later, each by its own plan

Concurrency caps and cordoning; fair sharing across projects; tracker access over MCP; compute
runner resilience; utilisation panels.
