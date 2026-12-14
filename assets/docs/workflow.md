<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Development workflow

Every change, by a person or an agent, goes through this loop, so the owner knows before any code
is written which files change and how the result is proven.

```mermaid
flowchart LR
  P[owner and planning session<br/>write spec, then plan] -->|koryph approve, signed| A[owner or delegate approves]
  A --> W[supervisor assigns worktree<br/>plan/slug]
  W --> I[implementer<br/>hooks guard commits, local verify]
  I --> V[supervisor runs verify]
  V --> R[independent reviewer]
  R -->|gating findings: fix cycle, as refinement allows| I
  R --> M[owner or delegate: koryph review, koryph merge<br/>fast-forward, re-verifies if main moved,<br/>plan marked done]
  M -->|batched: next plan| A
  M -->|koryph push, owner or delegate| O[origin/main]
  O -->|autonomous: next plan| A
```

1. **Spec.** The owner and a planning session write `specs/<slug>.md`: its actors, use cases,
   requirements and acceptance criteria ([format](specs.md)).
2. **Plan.** The same session writes `plans/<slug>.md`: the files that may change, the order of
   work and the `verify:` commands ([format](plans.md)); see
   [sizing plans](plans.md#sizing-plans-for-parallel-work). It commits each on `main` as `draft`.
   The approver reads it and runs `koryph approve <slug>`, which commits `status: approved` signed
   with their key; the scope guard accepts no other approval. When the project has a tracker, an
   issue points at the plan.
3. **Implement.** The supervisor claims the issue and assigns an implementer in a fresh worktree on
   branch `plan/<slug>`, started from `main`; no stacking. Whoever makes the worktree runs
   `koryph enter` in it before the implementer starts, which writes `.koryph/` there. The
   implementer changes only the plan's files and runs the local verify commands.
4. **Verify.** The supervisor runs every `verify:` command in the plan's worktree, clean at the
   branch's tip (`git status` shows nothing), as a recorded job, `koryph job "$name" "$line"`,
   each with its own name and `line` holding the entry's YAML value. For a compute host the job's
   line is the `koryph remote` command that runs it ([compute](compute.md)). It gives the
   reviewer each line's job name.
5. **Review.** A reviewer as [independent](review.md#independence) as the project requires
   applies [review.md](review.md).
   The [refinement rules](review.md#refinement) limit review and fix cycles.
6. **Merge.** `koryph review <slug> [<note>]` prints the review card; `koryph merge <slug> <note>`
   merges, `<note>` being the reviewer's note as a Markdown file. It checks the scope, the signed
   approval, the author and `Plan:` trailer of every commit, not only the net diff, and the
   review's independence. If `main` has moved, it rebases a detached copy in a temporary
   worktree, writes `.koryph/` there as entry does, re-runs `verify:` there without the
   merge's own variables or make's, and checks the rewritten commits again; a failing
   command or conflict stops it with `main` unchanged. It
   prints the card, asks for confirmation when the merge is the owner's, fast-forwards `main` to exactly
   the confirmed commit (never a merge commit) and commits the plan `done`, signed, with the
   note and the `Product:`, `Tests:`, `Docs:`, `Size:`, `Total:` (the product total of the
   confirmed commit, by the settings on `main` when the merge starts), `Base:` and
   `Independence:` trailers.
   It deletes `plan/<slug>` unless a worktree has it checked out or it has moved since. The note
   needs exactly one line `Fix cycles: <n>`, the fix cycles the plan used; over
   `refinement.fix_cycles` also a line `Past the cycles: <reason>`
   ([refinement](review.md#refinement)). A branch over its
   `size:` in product lines needs a line `Over target: <reason>` in the note; one over the
   [merge size cap](review.md#refinement) also needs `OVERSIZE=<reason>`, which goes into the
   done commit.
7. **Push.** `koryph push` lists the commits that would reach `origin/main` with their
   signatures, asks for confirmation when the push is the owner's, and pushes exactly the
   commit it listed.

Only the owner (and planning sessions the owner runs) commits `specs/`, `plans/` and `docs/`
directly on `main`.

An owner-mode merge or push and every release require confirmation. Answer `y` on a terminal or set
`CONFIRM` to a prefix of at least 12 characters of the plan tip being merged or the `main` commit
being pushed or tagged.

## Autonomy

`[autonomy]` in `koryph.toml` on `main` sets `approve`, `merge` and `push` each to `owner` (the
default) or `delegate`. Three combinations have names:

| Step    | guided | batched  | autonomous |
| ------- | ------ | -------- | ---------- |
| approve | owner  | delegate | delegate   |
| merge   | owner  | delegate | delegate   |
| push    | owner  | owner    | delegate   |
| release | owner  | owner    | owner      |

A release is the owner's in every mode: `koryph release <version>` signs a tag that must verify
against `trust/approvers` alone, and `[autonomy]` has no key for it.

**Guided** (`approve`, `merge` and `push` all `"owner"`, the default): the owner approves each
plan, reviews each change before its merge, and pushes.

**Batched** (`approve = "delegate"`, `merge = "delegate"`, `push = "owner"`): agents approve and
merge plan after plan; the owner reviews the accumulated changes at the push and at every
release.

**Autonomous** (`approve`, `merge` and `push` all `"delegate"`): agents approve, merge and push;
the owner releases.

```mermaid
flowchart LR
  A[approve] --> I[implement, verify, review<br/>agents] --> M[merge<br/>guided: the owner reviews each change]
  M --> P[push<br/>batched: the owner reviews the batch] --> R[release<br/>the owner, in every mode]
  M -->|batched: next plan| A
  P -->|autonomous: next plan| A
```

A delegated step changes three things:

- **Signatures.** An approval or a done commit signed by a key in `trust/delegates` on `main`
  counts, and the commit gets a `Delegated: <step>` trailer. A key in `trust/approvers` counts in
  every mode. An approver's key is still required for a plan whose `files:` could match
  `koryph.toml`, `.agents/skills` itself, `.agents/skills.lock`, `.claude/skills`, `.gitattributes`,
  `.agents/.gitattributes` or a path under `trust/` or `.agents/skills/`, and for a merge with
  `OVERSIZE`. Push signs nothing.
- **Confirmation.** A delegated merge or push asks for none.
- **Harness rules.** `koryph doctor` stops requiring the deny rules for that step's `koryph`
  command and make target ([guard rails](#guard-rails)).

Each check reads `[autonomy]` and the trust lists as `main` has them when it runs,
`autonomy.push` included. Only the push's check of a done commit's signature reads them, and the
commit's plan, as `main` had them at its `Base:`, where its merge read them: removing a key or a
delegated step later leaves the records before it pushable, and the owner resets `main` before
pushing to drop them.

## Guard rails

Each hook is a one-line call, `koryph hook <name>`, that `koryph setup` writes into the clone's
git directory once per clone, so every worktree runs it.

| Guard                  | Hook or command                                | What it stops                                                                                                                                                                                                                                                                                                                            |
| ---------------------- | ---------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Scope guard            | `pre-commit`, `pre-applypatch`; `koryph merge` | Both commit hooks reject changes under `.koryph/` except deletions and, when paths are staged, out-of-scope changes (both paths of a rename) and staged changes on other branches. `koryph merge` checks every plan commit against `files:`                                                                                              |
| Secret scan            | `pre-commit`, `pre-applypatch`, `pre-push`     | `pre-commit` and `pre-applypatch` scan staged content. `pre-push` scans the outgoing range                                                                                                                                                                                                                                               |
| Format and tool checks | `pre-commit`, `pre-applypatch`; `koryph lint`  | `pre-commit` and `pre-applypatch` check staged content with the built-in formatters and each `[[tool]]` set to `commit = true`. `koryph lint` checks working-tree files with the built-in formatters and every `[[tool]]`, and the documentation indexes                                                                                 |
| Width                  | `koryph lint`                                  | A line of more than `lint.width` characters, each Unicode code point (a tab too) counting as one, in a UTF-8 text file, not Markdown (`.md`), outside `plans/` that no `refinement.docs` or `refinement.uncounted` glob matches                                                                                                          |
| Commit messages        | `commit-msg`, `applypatch-msg`                 | Subjects that are not Conventional Commits (`type(scope)!: subject`, 72 characters by default); adds `Plan:` and `Issue:` (when set) on plan branches                                                                                                                                                                                    |
| Author identity        | `pre-commit`, `pre-applypatch`; `koryph merge` | Commits whose author email is not in `trust/authors` or `trust/approvers` (for example a global work address)                                                                                                                                                                                                                            |
| Signed approval        | `pre-commit`, `pre-applypatch`; `koryph merge` | On a plan branch with staged changes, both hooks require the plan's current approval to bear a signature that counts ([autonomy](#autonomy)). `koryph merge` also requires that signed approval                                                                                                                                          |
| Size gate              | `koryph merge`                                 | Product lines over `size:` without the note's `Over target:` line, or over the [merge size cap](review.md#refinement) without `OVERSIZE`                                                                                                                                                                                                 |
| Fix cycles             | `koryph merge`                                 | A note without exactly one `Fix cycles: <n>` line with a whole number, or over `refinement.fix_cycles` without a `Past the cycles:` reason other than the placeholder `<reason>`                                                                                                                                                         |
| Independence           | `koryph merge`                                 | A review below `review.independence` ([review](review.md#independence))                                                                                                                                                                                                                                                                  |
| Linear history         | `pre-push`; `koryph merge`                     | `koryph merge` rejects plan ranges containing merge commits. `pre-push` rejects, for the remote's `main`, merge commits, non-fast-forwards and deletion                                                                                                                                                                                  |
| Merge record           | `pre-push`                                     | On pushes to existing remote main, each run of a plan's `Plan:` commits ends directly in its done commit, signed by a key that counts, changing only the plan file. `Base:` is the parent of the first commit in the run or of the done commit when empty. Outside runs and done records, only paths allowed directly on main may change |
| Harness permissions    | `.claude/settings.json`; `koryph doctor`       | Approve, merge, push, release, setup, raw push, git config, hook bypass, vault access                                                                                                                                                                                                                                                    |

What may change directly on `main`, the commit rules and the project's tools are project settings
in `koryph.toml`, read from `main`.
Hooks run no tests of their own; a project's `commit = true` tools run there. Tests run where the
plan's `verify:` says, so a commit stays fast. Every refusal names its next step. Where the
platform cannot protect branches, these local checks are the enforcement.

## Adding a check

- Add a check only to prevent a failure that has happened or would be costly or irreversible,
  and only when the cause cannot be removed instead (delete the duplicate, change the design).
- A check runs where its trigger is: in the `verify:` of plans whose `files:` touch what it
  guards. Only checks that any commit can trip (secrets, scope, identity) run in hooks.
- The plan is the selector: the planner lists the relevant checks, the owner reviews them when
  signing. No automatic selection layer.
- A check names the paths it guards in a comment, so planners know when to list it.

## Changing the rules

A project's `AGENTS.md`, `koryph.toml`, `trust/` and harness settings change through the same
loop, in a plan that lists them; the guard rails and the shared rules change with the koryph
version the project takes. Agent permissions ask the owner before editing them.
