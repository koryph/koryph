---
issue: none
spec: specs/review-flow.md
status: draft
size: 520
files:
  - assets/scripts/*
  - assets/workflow.mk
  - assets/editor/*
  - assets/rex/*
  - assets/harness/*
  - .claude/settings.json
  - tests/workflow/*
  - docs/user/*
  - docs/dev/security.md
  - upgrade/pending/*
verify:
  - make lint
  - make test-workflow
  - make remote T=test PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0018: Review and approve from VS Code, Cursor, Rex or the chat

**Shelved (owner, 2026-12-02).** Built on `plan/0018-review-bindings` at 815 lines against size
520 and not merged. The Orca spike (plan 0000) checks whether Orca already shows a plan branch's
diff; this plan is then cut to what Orca lacks, re-planned smaller, or dropped.

The second half of the [review flow](../specs/review-flow.md): open the review in an editor or
Rex, and approve with a key or a typed message. Covers AC7 to AC9. Follows
[0017](0017-review-card.md).

## Why koryph, not Orca

These bind koryph's own review and merge commands to keys the owner presses. They add no
diff viewer, editor extension or orchestration.

## Steps

1. **Spike first, recorded in the plan's notes.** Before writing code, check by hand in VS Code
   and in Cursor:

   - that `make review OPEN=worktree` followed by Git: Open Staged Changes shows every changed
     file in the multi-file diff;
   - that a keybinding to `workbench.action.tasks.runTask` runs a task in that window;
   - whether Claude Code's `UserPromptSubmit` hook input lets a hook tell a prompt the owner
     typed in this session from a message delivered by another session, a scheduled task or a
     subagent.

   Record the answers in the branch's review note. If the last answer is no, skip step 5.

2. **Editor.** `make review P=<slug> OPEN=code|cursor` creates the review worktree (0017) and
   opens it with that editor's command.

   - `assets/editor/tasks.json` goes into the review worktree's `.vscode/` (the worktree is
     throwaway, so no project file changes). It holds two tasks:
     - "koryph: review diff" runs Git: Open Staged Changes;
     - "koryph: merge this plan" runs `make -C <primary checkout> merge P=<slug>` in the
       integrated terminal, where the owner answers `y`.
   - Two user keybindings run the tasks: `cmd+alt+d` for the diff and `cmd+alt+m` for the
     merge by default. Keybindings are per user, so `make review-setup` (step 5) adds them.

3. **Rex.** `make review P=<slug> OPEN=rex` opens a Rex tab named after the plan, with the card
   in one pane, the `delta` diff in another and a shell below. Panes are created with `rex window new` and `rex split`.

   - `assets/rex/review.lua` holds a binding that runs `make merge` for the plan named in the
     tab. `make review-setup` (step 5) connects it to the owner's Rex config.
   - With `rex` absent, `OPEN=rex` refuses and names `OPEN=term`.

4. **Push.** Each surface gets the same form for `make push`: a task in the editor, a binding
   in Rex.

5. **Configurator.** `make review-setup EDITOR=code|cursor|rex` (`assets/scripts/review-setup.sh`)
   does each user's one-time setup.

   - **VS Code or Cursor:** it adds the koryph keybindings to that editor's user
     `keybindings.json` when they are missing (macOS: `~/Library/Application Support/Code/User/`
     or `.../Cursor/User/`; Linux: `~/.config/Code/User/` or `~/.config/Cursor/User/`). Each
     entry is marked as koryph's. Every other entry, comment and the file's formatting stay.
   - **Rex:** it copies `review.lua` to `~/.config/koryph/rex/` and adds one `dofile(...)` line
     to `~/.config/rex/init.lua`. Later runs replace only koryph's file.
   - **Before writing:** it prints the exact change, backs up the file, and writes only on `y`
     (or `--yes` after `--dry-run`).
   - **Refusals:** it refuses, changing nothing, when a suggested key is already bound to
     something else, and names the binding. `KEYS=` chooses other keys.
   - **Re-runs** change nothing.
   - **Preferred editor:** each developer's choice lives in their own
     `~/.config/koryph/user.toml` (`[review] open = "code" | "cursor" | "rex" | "term"`), never
     in a repository. `make review-setup EDITOR=…` offers to record it in the same
     confirmation, and plain `make review-setup` uses it.
   - **Which value wins:** `OPEN=` on the command line, then `KORYPH_OPEN` in the environment,
     then `user.toml`, then `term`. So `make review P=<slug>` opens the developer's own choice.
   - **Doctor** gains `info` lines: each editor configured or not, and the effective choice
     with where it came from. Never a failure.
   - **Later:** these are machine-level settings, so this moves into the CLI's machine assets
     once those exist (plan 0002).

6. **Chat approval, only if step 1 found a way to tell the owner's typing apart.**
   `assets/harness/claude/approve-hook.sh` is a `UserPromptSubmit` hook.

   - It acts only on a typed message of exactly `merge <slug> <short id>` or `push <short id>`,
     and only when the prompt is the owner's own typing.
   - It runs `make merge P=<slug> CONFIRM=<id>` (or `make push CONFIRM=<id>`), shows the output
     to the owner and blocks the message, so the model never sees it.
   - Any other message passes through untouched.
   - It is added to koryph's `.claude/settings.json` and to the harness baseline. Edits to it
     ask the owner, as for every file under `.claude/`.

7. **Tests.**

   - `make review OPEN=code` and `OPEN=cursor`, with stub editor commands, open the review
     worktree, and it contains the tasks file.
   - The merge task's command, run as written, merges a reviewed branch on `y` and does
     nothing on `n`.
   - `OPEN=rex`, with a stub `rex`, issues the expected window and split commands. Without
     `rex` it refuses.
   - `review-setup`, against throwaway config directories (never the user's), for each
     editor and for Rex:
     - it adds the entries and keeps existing ones and comments;
     - a second run changes nothing;
     - a conflicting key is refused with no change;
     - `--dry-run` writes nothing;
     - a backup exists after a write;
     - with `HOME` pointing at a throwaway directory, `OPEN=`, `KORYPH_OPEN` and `user.toml`
       win in that order, and with none set the review opens in the terminal.
   - Chat hook, if shipped, fed sample hook inputs:
     - it merges on a typed `merge <slug> <tip>`;
     - it refuses a stale id;
     - it refuses a message from another origin;
     - it passes every other message through.

8. **Docs.** `docs/user/review.md` gains a section for each surface: one-time setup, then the
   review loop, with `make review-setup` as the setup. `docs/dev/security.md` records that approval keys and the chat hook run only on
   the owner's action, and what the hook checks.

9. **Upgrade note.** Each user runs `make review-setup` once per editor.

## Expected size

About 420 lines added (scripts about 100, configurator and preference about 110, editor and Rex
files about 50, tests about 160) and 10 removed; about 100 more if the chat hook ships.

## Risks

- **It edits personal editor files.** Only after showing the change and a `y`, with a backup,
  and never a key already in use. The tests use throwaway directories, so they never touch the
  real files.
- **Editor behaviour is not testable in the suite.** The tests cover the commands koryph runs
  and the files it writes; the diff view and keybindings are checked by hand in the spike and
  in the owner's review.
- **Cursor diverges from VS Code.** Cursor's built-in git lacks the branch-compare commands,
  which is why the review worktree uses staged changes, a command both editors have.
- **The chat hook is a new route onto `main`.** It ships only with proof of the prompt's
  origin, merges only the id the owner typed, and is visible and owner-approved in
  `.claude/settings.json`.
