---
issue: none
spec: specs/site.md
status: approved
size: 1
files:
  - docs/user/install.md
  - docs/user/config.md
  - docs/user/troubleshooting.md
  - docs/user/verify.md
  - docs/user/README.md
  - specs/site.md
verify:
  - make lint
  - grep -qxF '@AGENTS.md' docs/user/install.md && grep -qF '](install.md#the-flake)' docs/user/config.md && ! grep -qF 'harness files' docs/user/install.md && ! tr '\n' ' ' <docs/user/config.md | grep -qF 'every harness loads by itself'
  - tr '\n' ' ' <docs/user/troubleshooting.md | grep -qF '`koryph enter` prints either and exits 0' && tr '\n' ' ' <docs/user/troubleshooting.md | grep -qF 'A command that fails ends with' && ! tr '\n' ' ' <docs/user/troubleshooting.md | grep -qE 'exit status 3\)|Any other stop'
  - test -f docs/user/verify.md && grep -qF '[Verify a release](verify.md)' docs/user/README.md && grep -qF 'ssh-keygen -Y verify -f' docs/user/verify.md && grep -qF 'nix flake prefetch' docs/user/verify.md && grep -qF '**Status:** planned' docs/user/verify.md && ! grep -qE 'git -c|--rebuild' docs/user/verify.md
  - grep -qE '^- \[x\] AC2:' specs/site.md && ! grep -qF 'the verification page, which comes with' specs/site.md
  - make site-build && sed -n 's/.*User guides<\/span>//p' site/dist/user/install/index.html | sed 's/<\/details>.*//' | grep -qF 'href="/user/verify/"'
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0118: the user docs say what adoption needs

Three statements in the user guides are false or missing for a project adopting koryph today:

- The configuration guide says every harness loads the project's `AGENTS.md` by itself. Claude
  Code loads `CLAUDE.md`, not `AGENTS.md`; koryph's own checkout imports it with `@AGENTS.md`.
  The install guide omits that file, and its diagram says entry generates harness files, which
  it does not ([engine](../specs/engine.md) F12): `koryph enter` writes `.koryph/` and the
  clone's `info/exclude` alone, and setup writes hook calls.
- Troubleshooting promises exit status 3 for every refusal and exit status 4 for any other
  stop. `koryph enter` prints a refusal or a failure and exits 0, and `koryph doctor` with
  findings exits 1. Enter's 0 is the interface ([decision 0004](../docs/decisions/0004-engine.md)
  fixes exit statuses), recorded as "`enter` always 0" in
  [go structure](../specs/go-structure.md) F16 and AC19 and stated by the install guide's
  "The command exits 0"; the engine spec states no status for entry. Only the troubleshooting
  page is wrong, and no code changes.
- Site AC2 lacks the verification page ([site](../specs/site.md) F4,
  [releases](../specs/releases.md) F9, UC2). What a consumer can check today is the signed tag
  and the source the flake lock pins. The signed source archive and the history command
  (releases AC4, AC6, AC7) are not built.

```mermaid
flowchart LR
  C[config.md: AGENTS.md for every harness] -->|Claude Code: CLAUDE.md| I[install.md, The flake]
  T[troubleshooting.md: exit statuses] -->|enter exits 0| E[install.md, Entering the dev shell]
  R[docs/user/README.md] --> V[verify.md: tag, pinned source;<br/>archive planned]
  V --> S[site sidebar, User guides: site AC2]
```

## Steps

Every edit is to Markdown; after the edits run `koryph fmt`, which may realign the index table.

1. **Install guide** (`docs/user/install.md`).

   - In the diagram, the node `K[.koryph/ and harness files<br/>generated, untracked]` becomes
     `K[.koryph/<br/>generated, untracked]`.

   - After the list that `The project commits only what it owns, and koryph doctor checks each:`
     introduces, add a paragraph and a block, outside the list because doctor does not check
     the file:

     ````markdown
     Codex and Grok load `AGENTS.md` themselves. Claude Code loads `CLAUDE.md` instead, so for users
     with Claude the project also commits a `CLAUDE.md` that imports it:

     ```markdown
     @AGENTS.md
     ```
     ````

2. **Configuration guide** (`docs/user/config.md`). The paragraph after the `[instructions]`
   rules becomes:

   ```markdown
   The project's `AGENTS.md` remains the place for rules every harness loads, also in a session
   koryph did not start; Claude Code loads it through the project's `CLAUDE.md`
   ([install](install.md#the-flake)). `[instructions]` reaches only the roles koryph composes.
   ```

3. **Troubleshooting** (`docs/user/troubleshooting.md`). Under `## Refusals`, the two sentences
   from `A refusal is the workflow working (exit status 3)` to `(exit status 4).` become:

   ```markdown
   A refusal is the workflow working: do the `Next:` action, never bypass it. The command then
   exits with status 3. A command that fails ends with `Next: koryph doctor` (exit status 4).
   `koryph enter` prints either and exits 0
   ([entering the dev shell](install.md#entering-the-dev-shell)).
   ```

   The `koryph remote` sentence that follows stays; doctor's exit 1 stays where the page's
   `koryph doctor` section states it.

4. **The verification page** (`docs/user/verify.md`, new). The site's `User guides` group lists
   every page of `docs/user/` by itself, so the site's code does not change (site N1). The tag
   check runs `ssh-keygen` directly on temporary files, which is the check `git verify-tag`
   makes, without changing git's configuration. The page, with the SPDX header of the other
   user pages:

   ````markdown
   # Verify a release

   A koryph release is a tag, `v<version>`, signed by the owner. A project takes it as a flake
   input that `flake.lock` pins. Two checks show that the project's lock pins the signed tag's
   source.

   ```mermaid
   flowchart LR
     T[the signed tag] -->|ssh-keygen -Y verify<br/>against trust/approvers| C[the tagged commit]
     C -->|nix flake prefetch:<br/>rev and NAR hash| L[the project's flake.lock]
   ```

   `<tag>` below is the release's tag, as the project's flake input names it.

   ## The tag

   In a clone of koryph's repository, with the tag's signature and the rest of the tag object in
   temporary files:

   ```sh
   t=$(mktemp -d)
   git show <tag>:trust/approvers >"$t/signers"
   git cat-file tag <tag> >"$t/tag"
   sed '/^-----BEGIN SSH SIGNATURE-----$/,$d' "$t/tag" >"$t/payload"
   sed -n '/^-----BEGIN SSH SIGNATURE-----$/,$p' "$t/tag" >"$t/signature"
   signer=$(ssh-keygen -Y find-principals -f "$t/signers" -s "$t/signature")
   ssh-keygen -Y verify -f "$t/signers" -I "$signer" -n git -s "$t/signature" <"$t/payload"
   ```

   The last command exits 0 and prints
   `Good "git" signature for <email> with <type> key SHA256:<fingerprint>` when a key the tag's
   [trust list](../dev/security.md#trust-lists) names signed the tag as it is; any other outcome is a
   failure. It shows which key signed, not whose key it is: compare the fingerprint with one you
   trust from outside the repository.

   ## The pinned source

   In the same clone:

   ```sh
   nix flake prefetch --json "git+file://$PWD?ref=refs/tags/<tag>"
   ```

   Compare its `locked.rev` and `hash` with the `rev` and `narHash` of koryph's input in your
   project's `flake.lock`. The check passes when both are equal; a difference in either is a
   failure. Nix checks the `narHash` each time it fetches the input.

   ## The source archive

   **Status:** planned. Each release publishes a source archive signed keylessly in a public
   transparency log, with one command that checks the archive's signature and one that checks the
   signatures of every plan's approval and done commit up to the tag
   ([releases](../../specs/releases.md)).
   ````

5. **The index** (`docs/user/README.md`). Add the last row:

   ```markdown
   | [Verify a release](verify.md) | Checking where a koryph release came from |
   ```

6. **Site spec** (`specs/site.md`). AC2 is met in full once the page is in the built site among
   the user pages: tick it and delete its line
   `Missing: the verification page, which comes with the release workflow.`

7. **The page's commands, run.** In the worktree, the implementer runs the page's two blocks
   for the newest release tag and reports the output:

   - the tag block, `<tag>` replaced, exits 0 with a `Good "git" signature` line;
   - after `printf x >>"$t/payload"`, its last command run again exits nonzero with
     `Signature verification failed`;
   - the prefetch's `locked.rev` and `hash` equal `.nodes.release.locked.rev` and `.narHash` of
     this repository's `flake.lock`, whose koryph input is named `release`.

## How it is verified

| Command                | Asserts                                                                               | Clean clone of `main` | With the steps |
| ---------------------- | ------------------------------------------------------------------------------------- | --------------------- | -------------- |
| `make lint`            | regression: Markdown formatted, every page indexed                                    | exit 0                | exit 0         |
| install and config     | the `CLAUDE.md` import is documented and linked, the false claims are gone            | exit 1                | exit 0         |
| troubleshooting        | exit 3 for a refusal, exit 4 for a failure only, enter's exception stated             | exit 1                | exit 0         |
| the page and its index | the page holds both checks, marks the archive planned, and has no `git -c` or rebuild | exit 1                | exit 0         |
| site AC2               | AC2 ticked, its `Missing:` line gone                                                  | exit 1                | exit 0         |
| the site build         | the worktree's site builds and the User guides sidebar group links `/user/verify/`    | exit 1                | exit 0         |

The greps join lines first, so a formatter's rewrap does not break them. The site check builds
the worktree as it stands and reads the links between the `User guides` label and the end of
its group, in the rendered sidebar of `/user/install/`.

The planner's trial, in throwaway clones of `b4c6a8b`: on the clean clone, the five greps exited
1 and the site check built and exited 1; with these edits, `koryph fmt` and `make lint`
passed, the five greps exited 0, the site built with every internal link valid and the check
exited 0, the group listing `/user/config/` to `/user/verify/`. For `v0.3.0`, the tag block
printed `Good "git" signature for mccodeman@proton.me with ED25519 key SHA256:6uNoj… (the approver key)`
and exited 0; with one byte appended to the payload it printed
`Signature verification failed: incorrect signature` and exited 255. The prefetch gave
`sha256-nQJg31VivRjyZPRN3cS4w2tdDmDGw5O0tQI1UFBGo+E=` at
`50eb5fe6cd9c601a5a57e932c5358b2cfdb34f9e`, the lock's `release` node exactly.

## Expected size

No product line: every file is Markdown, counted as docs, about 74 lines added and 7 removed,
57 of them the new page. `size: 1` because approval refuses 0, as for
[0104](0104-workflow-loop.md), whose Markdown-only change measured no product line.

## Risks

- **The trust anchor is outside the repository.** The tag check proves which key in the tag's
  own `trust/approvers` signed; the page says so and leaves the fingerprint's comparison to the
  reader.
- **The prefetched hash may differ from the lock's** for a release whose tree a GitHub tarball
  renders differently from git, as an `export-ignore` attribute would. The page then reports a
  failure rather than a pass, and the release needs a look.
- **The site check runs `make site-build`**, which fetches the site's npm packages.
- **Left for later plans:** doctor does not check `CLAUDE.md` (a product change of engine
  UC1 and doctor); the landing page does not yet say how releases are verified, and the page on
  how koryph is built is missing ([site](../specs/site.md) F3, F4; [releases](../specs/releases.md)
  F10); a second build of a release (engine N7) stays in the release records; whether
  `koryph enter` should exit nonzero after a refusal is the owner's question for the spec, not
  this plan's.
