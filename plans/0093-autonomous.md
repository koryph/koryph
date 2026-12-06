---
issue: none
spec: specs/engine.md
status: draft
size: 4
files:
  - koryph.toml
  - trust/delegates
  - .claude/settings.json
verify:
  - make lint
  - make test
  - make doctor
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0093: koryph runs autonomous

The owner approves, merges and pushes every plan by hand. The owner wants agents to do all
three and to keep only the release ([spec](../specs/engine.md), UC11, F14, F15;
[autonomy](../assets/docs/workflow.md#autonomy)). Each check reads `[autonomy]` and
`trust/delegates` from `main`, so the change takes effect only once this plan has merged.

```mermaid
flowchart LR
  K[owner makes the delegate key] --> A[owner approves 0093]
  A --> B[branch: koryph.toml, trust/delegates,<br/>.claude/settings.json]
  B --> M[owner merges 0093]
  M --> D[agents approve, merge and push<br/>signing with the delegate key]
```

## Steps

1. **The delegate key** (the owner, before approval): an SSH key with no passphrase that only
   agents sign with, kept outside the repository, for example
   `ssh-keygen -t ed25519 -N '' -C koryph-delegate -f ~/.config/koryph/delegate_ed25519`.
   Agents sign a delegated step with it through `PLAN_SIGNING_KEY`; the owner's key is never
   theirs to use.
2. **`trust/delegates`**: the SPDX header and one allowed-signers line, the owner's email
   followed by the delegate key's public half.
3. **`koryph.toml`**: `[autonomy]` with `approve`, `merge` and `push` each `"delegate"`.
4. **`.claude/settings.json`** (the owner edits it; agents never edit `.claude/`): the deny
   rules for `koryph approve`, `koryph merge` and `koryph push` and for the make targets
   `approve`, `merge` and `push` go, as `koryph doctor` no longer requires them once each step
   is `delegate`. The rules for `git push`, `git merge`, `git rebase`, signing and tags stay.

## Expected size

Four lines of product code, the `[autonomy]` table; `trust/` and `.claude/` are not counted.

## Risks

- **Protected paths stay the approver's**: this plan, and every later plan whose `files:`
  could reach `koryph.toml`, `trust/`, `.agents/skills/`, `.agents/skills.lock` or
  `.claude/skills`, and every merge with `OVERSIZE`, still need the owner's key.
- **The key has no passphrase**: anyone who can read it can approve, merge and push. It
  lives in the owner's home, which agents never read; removing its line from
  `trust/delegates` through a plan the owner approves revokes it.
- **A rebase the merge cannot do**: a branch that conflicts with `main` still needs a rebase,
  which the session's settings deny; the owner runs it or lifts that rule.
