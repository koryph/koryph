---
issue: none
spec: specs/engine.md
status: approved
size: 4
files:
  - koryph.toml
  - trust/delegates
  - .claude/settings.json
verify:
  - make lint
  - make test
  - h=$(git rev-parse HEAD) m=$(git rev-parse main) s=$PWD t=$(mktemp -d) && trap 'rm -rf "$t"' EXIT && git init -q "$t/r" && cd "$t/r" && git fetch -q "$s" "$h" "$m" && git checkout -q --detach "$h" && git branch main "$m" && mkdir "$t/koryph" && echo 'harnesses = ["claude"]' > "$t/koryph/tiers.toml" && XDG_CONFIG_HOME=$t koryph doctor | grep '^FAIL  harness:claude' && git branch -f main "$h" && XDG_CONFIG_HOME=$t koryph doctor | grep -x 'ok    harness:claude'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0093: koryph runs autonomous

The owner approves, merges and pushes every plan by hand. The owner wants agents to do all
three and to keep only the release ([spec](../specs/engine.md), UC11, F14, F15, AC14, AC20;
[autonomy](../assets/docs/workflow.md#autonomy)). Each check reads `[autonomy]` and
`trust/delegates` from `main`, so the change takes effect only once this plan has merged.

```mermaid
flowchart LR
  K[owner: delegate key,<br/>then approves 0093] --> B[implementer: trust/delegates,<br/>koryph.toml]
  B --> S[owner: edits and commits .claude/settings.json<br/>in the plan's worktree]
  S --> V[verify]
  V --> M[owner merges and pushes 0093]
  M --> D[agents approve and merge with the delegate key,<br/>push with origin's credentials]
```

## Steps

1. **The delegate key and the approval** (the owner, in the primary checkout on `main`, one
   line): an SSH key with no passphrase that only agents sign with, kept at
   `~/.local/share/koryph/delegate_ed25519`, outside the repository and outside `~/.config` and
   `~/.ssh`, which agents never read.

   ```sh
   mkdir -p ~/.local/share/koryph && ssh-keygen -q -t ed25519 -N '' -C koryph-delegate -f ~/.local/share/koryph/delegate_ed25519 && nix develop --command make approve P=0093-autonomous
   ```

2. **`trust/delegates`** (the implementer): the two SPDX lines of `trust/approvers`, a comment line
   `# Keys that sign a step [autonomy] delegates.`, then one allowed-signers line: the email of
   the key line in `trust/approvers` followed by the first two fields of
   `~/.local/share/koryph/delegate_ed25519.pub`.

   ```sh
   printf '%s %s\n' "$(awk '!/^#/{print $1; exit}' trust/approvers)" "$(cut -d' ' -f1,2 ~/.local/share/koryph/delegate_ed25519.pub)"
   ```

3. **`koryph.toml`** (the implementer): an `[autonomy]` table at the end with `approve`, `merge` and `push` each
   `"delegate"`.

4. **`.claude/settings.json`** (the owner, after steps 2 and 3 and before verify; agents never
   edit or commit `.claude/`): in the plan's worktree, remove exactly these entries, keep every
   other rule and `disableSkillShellExecution: true`, and commit the file there.

   - From `deny`, the baseline rules `koryph doctor` stops requiring once each step is
     `delegate`: `Bash(koryph approve)`, `Bash(koryph approve *)`, `Bash(koryph merge)`,
     `Bash(koryph merge *)`, `Bash(koryph push)`, `Bash(koryph push *)`, `Bash(make approve)`,
     `Bash(make approve *)`, `Bash(make merge)`, `Bash(make merge *)`, `Bash(make push)`,
     `Bash(make push *)`.
   - From `deny`, the project's multi-target rules: `Bash(make * approve)`,
     `Bash(make * approve *)`, `Bash(make * merge)`, `Bash(make * merge *)`.
   - From `ask`, the push rules: `Bash(make push)`, `Bash(make push *)`, `Bash(make * push)`,
     `Bash(make * push *)`.

   One line, from the primary checkout:

   ```sh
   w=$(git worktree list --porcelain | awk '/^worktree /{w=substr($0,10)} $0=="branch refs/heads/plan/0093-autonomous"{print w; f=1} END{exit !f}') && cd "$w" && jq --indent 2 '.permissions.deny -= ["Bash(koryph approve)","Bash(koryph approve *)","Bash(koryph merge)","Bash(koryph merge *)","Bash(koryph push)","Bash(koryph push *)","Bash(make approve)","Bash(make approve *)","Bash(make merge)","Bash(make merge *)","Bash(make push)","Bash(make push *)","Bash(make * approve)","Bash(make * approve *)","Bash(make * merge)","Bash(make * merge *)"] | .permissions.ask -= ["Bash(make push)","Bash(make push *)","Bash(make * push)","Bash(make * push *)"]' .claude/settings.json > .claude/settings.json.new && mv .claude/settings.json.new .claude/settings.json && nix develop --command git commit -q -m "build(claude): delegate approve, merge and push" -- .claude/settings.json
   ```

   The rules for `git push`, `git merge`, `git rebase`, `git -c`, signing, tags, `release` and
   `setup` stay. Sessions in the primary checkout keep the old rules until the merge lands.

5. **Verify** (the implementer): the last `verify:` line clones the branch into a temporary repository and runs
   `koryph doctor` there with a user setting that lists Claude. Against the current `main` the
   `harness:claude` check fails, naming the twelve baseline denies; with `main` moved to the
   branch's tip, it passes.

After the merge, agents sign an approval and a merge with
`PLAN_SIGNING_KEY=~/.local/share/koryph/delegate_ed25519`, as in
`PLAN_SIGNING_KEY=~/.local/share/koryph/delegate_ed25519 koryph merge <slug> <NOTE>`.
`koryph push` signs nothing and pushes with `origin`'s existing credentials. The release stays
the owner's.

## Expected size

Four lines of product code, the `[autonomy]` table; `trust/` and `.claude/` are not counted.

## Risks

- **Protected paths stay the approver's**: a plan whose `files:` could match `koryph.toml`,
  `.agents/skills` itself, a path under `.agents/skills/` or `trust/`, `.agents/skills.lock`,
  `.claude/skills`, `.gitattributes` or `.agents/.gitattributes` takes a key in
  `trust/approvers` to approve and to merge, this plan included.
- **Oversize**: a branch adding more than eight lines of product code (twice `size:`) is
  refused at the merge. A planning-tier scope review reads every product line first; only if
  it is still over does a merge go ahead with `OVERSIZE=<reason>`, signed by an approver's key.
- **The key has no passphrase**: every process running as the owner, agents included, can sign
  with it, and so approve, merge and push any plan outside the protected paths. Removing its
  line from `trust/delegates`, through a plan an approver approves and merges, revokes it.
- **A conflicting branch**: `koryph merge` rebases the branch onto `main` itself, in a detached
  temporary worktree, and runs `verify:` there, so agents need no `git rebase` or `git merge`;
  those denies stay. On a conflict the merge refuses; the owner resolves it on the plan branch
  and the merge is retried.
- **The clone check holds only before the merge**: once `main` has the `[autonomy]` table its
  first half no longer fails.
