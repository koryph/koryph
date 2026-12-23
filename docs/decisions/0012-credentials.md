<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0012: Agents use credentials through named actions and the vault's own tool

**Date:** 2026-12-22 · **Status:** accepted (owner, 2026-12-22). Behaviour is in [credentials](../../specs/credentials.md).

## Context

Only the owner ran commands that need secrets, by hand through one vault's tool, and no secret went to a host. Agents that
create hosts, push images and deploy need credentials unattended, and users keep them in different vaults.

## Decided by the owner

| Choice                                                            | Instead of                                     | Why                                                           |
| ----------------------------------------------------------------- | ---------------------------------------------- | ------------------------------------------------------------- |
| Agents may run actions the owner has defined                      | the owner runs every command with a secret     | the work is unattended                                        |
| The vault's tool gives the value to the command                   | koryph reads the value and passes it on        | koryph cannot show or keep a value it does not get            |
| An approver signs changes of an action, its scripts and its tools | the delegated merge covers them                | an agent could otherwise change what a credential is given to |
| Output is hidden unless the user allows it                        | masked output always                           | masking misses a value that is encoded or changed             |
| A vault sign-in limited to one vault                              | the user's full sign-in; an account for agents | agents run as the user, so the vault sets the limit           |
| Forwarding to a host when first needed, and only by name          | now, or never                                  | a local client reaches a database on a host through a tunnel  |
| One standard for every project                                    | each project's own practice                    | a safe way is worked out once                                 |

## Proposed by the planner, accepted with this record

- **In koryph, with no new module.** SecretSpec 0.21 and fnox 1.42 were tried on 2026-12-22: neither could supply an SSH key
  held in Proton Pass in a form `ssh` takes, and one person makes most commits of each. A user may still name one as their
  vault's tool.
- **Against [0001](0001-reboot.md):** koryph adds what an approver signs, a named action, and leaves the credential to the
  vault's tool. One command and two settings; no daemon, cache or vault client. Orca can give secrets
  from its own store, 1Password or AWS to a project's terminals, where agents work and can read them.

## Consequences

- The shared rule that only the owner runs `pass-cli` changes to: agents run credentials' actions through `koryph use` only.
- The rule against writing a secret to a file gets one exception: an action's private directory, removed after the run.
- In a project with an action, an update of `flake.lock` needs an approver's key.
- The rule that hosts hold no credentials stands.

## Revisit when

- A project needs a credential on a host that a tunnel cannot serve.
- A vault lets agents use a credential without seeing it, for the commands projects run.
- Agents run under an account of their own.
