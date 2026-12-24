<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Install koryph in a project

koryph is one Go binary, `koryph`, that a project takes as a flake input and puts in its dev
shell. Nothing of koryph's is committed in the project.

```mermaid
flowchart LR
  T[koryph release tag] -->|flake input,<br/>pinned by flake.lock| D[project dev shell]
  D -->|shell hook: koryph enter| K[.koryph/<br/>generated, untracked]
  D -->|owner, once per clone:<br/>koryph setup| H[hook calls in<br/>the clone's git directory]
```

## The bootstrap (owner, once per project)

In a clone with a remote `origin`, with the main branch checked out, a signing key in git's
`user.signingkey` and a `user.email`:

```sh
nix run github:koryph/koryph/<tag>#koryph -- onboard
```

```mermaid
flowchart LR
  C{present files pass?} -- no --> X[refused, nothing written]
  C -- yes --> W[write the absent files,<br/>lock, commit]
  W --> K[check, show and scan<br/>the commit]
  K -->|owner confirms| P[push it]
  P --> S[koryph setup<br/>in the dev shell]
  S --> O[koryph role onboarder]
```

If your settings run the onboarder in Grok, first run `grok --trust` in the clone once and leave it with
`/exit` ([why](config.md#starting-a-role)). If Grok has already ended after its trust question, do the same,
then run `koryph role onboarder` in the dev shell.

It writes each of these files that is absent, and never changes one that is there:

| File                      | Written as                                           | A present one must                                                                                                               |
| ------------------------- | ---------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `flake.nix`, `flake.lock` | [the flake](#the-flake) at this release              | match each other, and give a default dev shell with a `shellHook` line that starts with `koryph enter` and koryph 1.1.0 or later |
| `AGENTS.md`               | a pointer to the shared agent rules                  | contain `.koryph/AGENTS.md`                                                                                                      |
| `CLAUDE.md`               | `@AGENTS.md`                                         | have that line                                                                                                                   |
| `.claude/settings.json`   | the [baseline](../dev/security.md#agent-permissions) | hold every baseline rule not waived, or lifted by `[autonomy]`                                                                   |
| `trust/approvers`         | your `user.email` and signing key                    | list that email with that key                                                                                                    |
| `trust/authors`           | the same                                             | need not name you: an approver may author too                                                                                    |

A present file must also be committed, unless it is what the command writes. Otherwise it prints
what each file lacks and stops, having written nothing.

It asks before its one push, which is of the commit it shows and nothing else. `CONFIRM` answers
without a terminal. Stopped anywhere, it goes on from there when you run it again. Once the files are
on the remote's `main`, a run writes, commits and pushes none of them: it runs setup and starts the
onboarder again. What its refusals need: [troubleshooting](troubleshooting.md#koryph-onboard-refuses).

The sections below are what the command does, for who cannot run it.

## The flake

```nix
{
  inputs.koryph.url = "github:koryph/koryph/<tag>";
  outputs = { nixpkgs, koryph, ... }: {
    # one entry per system the project supports
    devShells.<system>.default = nixpkgs.legacyPackages.<system>.mkShell {
      packages = [ koryph.packages.<system>.koryph ];
      shellHook = "koryph enter";
    };
  };
}
```

The flake's `lib` also builds the project's [container images](../../assets/docs/containers.md) and runs its
[integration and end-to-end tests](../../assets/docs/test-tiers.md).

The package carries the tools its commands run: `git`, `gitleaks`, `ssh`, `delta` and the
built-in formatters.

The project commits only what it owns, and `koryph doctor` checks each:

- `AGENTS.md`, pointing at `.koryph/AGENTS.md`, the shared agent rules;
- `trust/approvers` and `trust/authors` ([trust lists](../dev/security.md#trust-lists));
- the project's [Claude permissions](../dev/security.md#agent-permissions), for users with Claude;
- optionally `koryph.toml` ([configuration](config.md)).

Codex and Grok load `AGENTS.md` themselves. For users with Claude the project also commits a
`CLAUDE.md` that imports it:

```markdown
@AGENTS.md
```

By default, Claude Code 2.1.277 or later reads `AGENTS.md` by itself only when no `CLAUDE.md`,
`.claude/CLAUDE.md` or `CLAUDE.local.md` exists in the working directory or above; its
**Project instructions** setting changes that, and some sessions cannot load `AGENTS.md` directly
([Claude Code memory](https://code.claude.com/docs/en/memory#agents-md)).

## Entering the dev shell

`koryph enter`, from the shell hook, writes `.koryph/` from the files the binary embeds
(`AGENTS.md`, `docs/`, `roles/`, `harness/`, `koryph.mk`) and `.koryph/VERSION`, which names the
build. It replaces `.koryph/` when that stamp is missing, unreadable or differs from this build's,
or when a file there was changed, removed or added since it was written, and refuses the
replacement if git tracks files there. It then ensures the clone's
`info/exclude` contains `/.koryph/`. It writes no file for a harness
([starting a role](config.md#starting-a-role)).

`koryph completion bash` or `koryph completion zsh` prints a completion script; load it with
`source <(koryph completion zsh)`, in zsh after `compinit`.
The command exits 0. A refusal is printed as a warning and ends entry. If entry reaches the final hook check and
that check fails, it prints
`koryph: the hooks are not enabled in this clone. Next: koryph setup (owner)`.

## Setup (owner, once per clone)

To bootstrap a project, the owner commits its own files on `main` before the first
`koryph setup` and pushes them before it too: setup installs the hooks without checking trust, and
once they run, a push to an existing remote `main` refuses a commit outside
`workflow.direct_on_main` that no merged plan carries. Once the hooks run, `main` takes
directly only what `workflow.direct_on_main` lists (`specs/*`, `plans/*` and `docs/*` by
default), never `koryph.toml` or `trust/`; every commit needs its author in `trust/approvers` or
`trust/authors` on `main`, and an approval needs `trust/approvers` there.

```mermaid
flowchart LR
  O["owned files<br/>committed and pushed on main"] --> S[koryph setup]
  S --> L["later changes:<br/>direct_on_main or an approved plan"]
```

After committing those files, and before pushing them or running `koryph setup`, the owner runs
`koryph doctor`, which reads `koryph.toml` and `trust/` from `main`: `config` and `trust` must be
`ok`, and `hooks` fails until setup. Where its `main` line names the wrong branch, set
`git config --local koryph.main <branch>` and run it again. A
`koryph.toml` that does not load is harder to correct once the hooks run
([the way out](troubleshooting.md#koryphtoml-on-main-does-not-load)).

`koryph setup` (`koryph help setup`) writes a hook calling `koryph hook <name>` for `pre-commit`,
`commit-msg`, `pre-push`, `pre-applypatch` and `applypatch-msg` into the clone's git directory,
where every worktree runs them. Given a branch, it stores its name as the clone's
[main branch](config.md#the-main-branch) before checking the hooks. Setup refuses a nonempty
`core.hooksPath` that differs from the clone's hooks directory, or a foreign hook. It repairs a
missing owner execute bit on its own hooks.

Setup can run again in a clone already set up, for example after turning Orca on: run without a
branch while the hooks are intact, only Orca's step acts. With `orca.enabled` and
`orca.configure` on, setup:

- asks the running Orca for its agent permissions;
- moves the default and the `claude`, `codex` and `grok` overrides from `full-access` to `own`,
  as Orca's window does, one line each;
- names the value to set in Orca's window for "Let coordinators approve worker permission
  prompts" when it differs from `orca.supervisor_approves`, since no runtime call sets it;
- with the runtime unreachable or not ready, refuses: start Orca and run `koryph setup` again;
- on an Orca below the minimum version, or one whose stored permissions do not match what it
  answers ([Orca spec](../../specs/orca.md) F21), refuses too, and names the next step;
- writes none of Orca's files.

## Update

A new version is a changed flake input. On a plan's branch, `koryph upgrade`
(`koryph help upgrade`) moves koryph's input in `flake.nix` to the newest release, or the one
named, locks it again and commits `flake.nix` and `flake.lock` alone; the plan merges like any
change. The next shell entry rewrites `.koryph/`, and `koryph doctor` shows the new version.

A release may add rules to the Claude baseline. `koryph doctor` then fails for users with Claude,
naming each rule the project's `.claude/settings.json` lacks, but for the rules of a step
`[autonomy]` delegates and those `koryph.toml` waives with a reason. The upgrade's plan lists that
file and adds them.

From 1.1.0, koryph 1.2.0 adds four for `koryph rebase`, entries of `permissions.deny`:
`Bash(koryph rebase)`, `Bash(koryph rebase *)`, `Bash(make rebase)` and `Bash(make rebase *)`.
Doctor requires them while `[autonomy]` leaves `merge` to the owner, and none of them where it
delegates the merge, as `koryph rebase` follows the merge.

It adds four more for the host pool, which is the owner's to change: `Bash(koryph host)`,
`Bash(koryph host *)`, `Bash(make host)` and `Bash(make host *)`. Doctor requires them in every mode.

From 1.3.0 the shared rules send agents to `koryph use` for every credential
([credentials](../../assets/docs/credentials.md)). Where agents were given one in another way, define an action and allow it
in `credentials.toml` first.

In a release build, `koryph outdated` asks koryph's repository for its release tags and prints the
running version, the newest release and whether a newer one exists.

`koryph version` says where the binary came from. A release's package prints:

```text
koryph <version>
commit   <commit>
date     <commit date, UTC>
source   <piece of the source's hash>
go       <go version>
system   <os>/<arch>
nixpkgs  <nixpkgs revision>
```

A development build from koryph's tree, linked with only the version and the source hash, prints:

```text
koryph 1.3.0
commit   development build
source   6jcma7p402rw
go       go1.27.4
system   darwin/arm64
```

## The make include

A project that uses make may add one line to its `Makefile`:

```make
include .koryph/koryph.mk
```

| Target        | Runs                                                    |
| ------------- | ------------------------------------------------------- |
| `approve`     | `koryph approve $(P)`                                   |
| `merge`       | `koryph merge "$(P)" "$(FILE)"`                         |
| `rebase`      | `koryph rebase $(A) $(P)`                               |
| `push`        | `koryph push`                                           |
| `review`      | `koryph review "$(P)" "$(FILE)"`                        |
| `diff`        | `koryph diff $(P)`                                      |
| `plan-status` | `koryph status`                                         |
| `stats`       | `koryph stats`                                          |
| `doctor`      | `koryph doctor`                                         |
| `outdated`    | `koryph outdated`                                       |
| `upgrade`     | `koryph upgrade $(V)`                                   |
| `skill`       | `koryph skill $(A)`                                     |
| `setup`       | `koryph setup`                                          |
| `fmt`         | `koryph fmt`                                            |
| `lint`        | `koryph lint`                                           |
| `remote`      | `koryph remote "$(T)" "$(HOST)" "$(PLATFORM)" "$(DIR)"` |
| `hosts`       | `koryph hosts`                                          |
| `host`        | `koryph host "$(HOST)" "$(STATE)"`                      |
| `release`     | `koryph release $(V)`                                   |

make exports variables given on its command line, so `CONFIRM` and `OVERSIZE` reach koryph
(`make merge P=<slug> FILE=<note> CONFIRM=<id>`). The include leaves the project's default goal
as it was. `fmt` and `lint` are double-colon rules: the project adds its own steps with its own
`fmt::` and `lint::` rules, run in the order make reads them. For a target the project also defines
with single-colon rules, make combines prerequisites; if both rules supply recipes, make warns and
uses the last recipe it reads. Mixing `:` and `::` for the same target is an error.

## Release (owner)

After the plan that sets `VERSION` is merged and pushed:

```sh
koryph release <version>
```

It refuses unless `main` is checked out with no staged or unstaged change to tracked files
(untracked files do not count) and equal to `origin`'s, `<version>` matches the
`VERSION` file when there is one, and the tag `v<version>` does not exist. It signs the tag on
`main`, verifies it by the [release signing rules](../../assets/docs/workflow.md#autonomy), shows
the tag, asks for confirmation and pushes it; whatever stops it removes the tag here. Protect
`main` and `v*` tags on the platform, so only the users it allows write them.

Before the plan that sets `VERSION`, `koryph release next [<version>]` prints the next version and
the notes, and changes nothing. In koryph's own repository the pushed tag starts the release
workflow ([verify](verify.md#the-source-archive)).
