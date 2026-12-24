---
issue: none
spec: specs/credentials.md
status: approved
size: 1
files:
  - assets/docs/credentials.md
  - assets/AGENTS.md
  - site/astro.config.mjs
  - docs/dev/security.md
  - docs/user/config.md
  - internal/cli/use_test.go
  - specs/credentials.md
skills: []
verify:
  - make lint
  - go test -count=1 -run 'TestUse|TestBudget|TestRole|TestSetup|TestGuideLoading|TestNoSkillShipped' ./internal/cli
  - make site-build
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0222: the credentials page

One installed page says how a project defines and uses credentials, and the shared rules lead to it. Spec: credentials
UC4, F5, AC11. No product code.

## Steps

1. **`assets/docs/credentials.md`**, at most 120 lines, in this order:
   - What an action is, with a link to the settings in `docs/user/config.md`, which the page does not repeat.
   - Rules for agents: run an action by its name; never run a vault's tool, print a credential or ask for one to be
     pasted; another command is another action, by a plan; when the exit status is not enough, ask the owner.
   - Writing an action: `files` names every helper; a credential goes on by the environment, standard input or a file in
     `$KORYPH_RUN_DIR`, never as an argument and never printed; a script takes it out of its environment first, so that only the
     tool that needs it gets it; the target is fixed in the script.
   - Connecting a vault: a table with the `credentials.toml` line and the form of a reference for Proton Pass, 1Password,
     AWS Secrets Manager and OpenBao; then the limit the vault itself must set: read access to one vault, with an end date.
   - The four examples of UC4, each a complete script in an `sh` block:
     - Host: `tofu apply`, its token from the environment. A non-sensitive output of the configuration names the host, and seeing it
       takes `show` and a vault with `run`.
     - Image: `skopeo login` by standard input and `skopeo copy`, both with `--authfile` in `$KORYPH_RUN_DIR`. The
       image is the project's own build, so the copy takes `--insecure-policy`; without it skopeo wants a policy file.
     - Deploy: `curl --config -`, the header and the commit on standard input, the address fixed.
     - Database: `ssh -N` in the background forwards a socket in `$KORYPH_RUN_DIR` to the host's database; the script
       waits for the socket, stops when `ssh` has ended, and starts `psql`. Not `ssh -f`: it leaves the action's process
       group, so koryph would not end it.
   - Keys for `ssh`: a vault's own agent, named by `IdentityAgent` for the compute hosts only.
2. **`assets/AGENTS.md`**: the rule that names `pass-cli` becomes one for any vault, and no longer than it was, as
   `TestBudget` leaves the supervisor's start six bytes: never run a vault's tool, read `~/.ssh` or create `.env`
   files; use a credential only through `koryph use NAME`, with a link to the page.
3. **`docs/dev/security.md`**: "Vault" says the same by a link to the page, keeps the line on Orca's runtime token, and
   drops the hand-written `pass-cli run` and the planned status. The Claude baseline keeps denying `pass-cli`; no other
   tool is added, as a project may use `aws` or `bao` for other work.
4. **`docs/user/config.md`** links to the page where it describes `credentials.toml`. **`site/astro.config.mjs`** lists
   the page after compute.
5. **`internal/cli/use_test.go`**: `TestUseExamples` takes the four scripts out of the page and runs each as an action
   through `koryph use` with stand-in tools, so that the page cannot go stale. The stand-ins succeed only with the
   credential's value, given as the page says, and no stand-in finds it in its arguments, nor in its environment but
   `tofu` and `psql`. The test checks AC11: the host's name is shown; the image is
   pushed with the login file in the run's directory, which is gone afterwards; the deploy sends the pushed commit to
   the fixed address; `psql` connects through the socket `ssh` made, and no `ssh` is left.
6. **`specs/credentials.md`**: AC11 checked, and the status line says that everything is built.

## Expected size

No product lines. The page about 110 lines, the test about 90.

## Risks

- Stand-ins do not prove the real tools' options. The three scripts that push, deploy and open a database were run by
  hand on macOS against a real local registry, web server, `ssh` server and PostgreSQL; `tofu` was not.
- A socket's path may hold about 100 bytes. The run's directory on macOS leaves room for the database's.
