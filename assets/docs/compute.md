<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Compute hosts

`koryph remote` runs one of the project's `make` targets on a build host from a pool kept
outside the repository, so tests run on every supported platform.

## Commands

```mermaid
flowchart LR
  M[koryph remote<br/>TARGET HOST PLATFORM DIR] --> S[free slot on a matching host<br/>wait only if all are busy]
  S -->|git bundle over ssh stdin| J[job script on host]
  S -->|local: bundle piped in| J
  J --> C[clone into ~/koryph-jobs<br/>nix develop --command make -- TARGET]
  C --> O[output streamed, status returned,<br/>directory removed]
```

```sh
koryph remote test auto x86_64-linux   # any enabled host of that platform
koryph remote lint build1              # one named host
koryph remote lint                     # any enabled host
koryph remote e2e auto any results     # and bring the directory results back
koryph hosts                           # owner: show the pool
koryph host local off                  # owner: take a host out of the pool
```

`HOST` defaults to `auto` (any) and `PLATFORM` to `any`. `koryph remote` bundles the **committed**
`HEAD` with `main`, sends it to the host over ssh stdin, clones it into a fresh directory under
`~/koryph-jobs`, runs `nix develop --command make -- <target>`, streams the output, returns the
job's exit status and removes the directory. When `ssh` itself fails (its exit status 255, as for a
host it cannot reach), `koryph remote` refuses, naming the host (exit status 3 like any refusal),
and changes nothing in the clone it was run from; when the files of `DIR`, below, had already failed to unpack, as over
the limit, it fails instead (exit status 4). Uncommitted changes are never tested.

`DIR`, a directory below the project's that the target writes, comes back whether the target passed or failed: its files
are then in `koryph/remote/TARGET/HOST/` of the worktree's own git directory, where git tracks none and removing the
worktree removes them. koryph prints the place. They replace the last such job's only once all have arrived; until then,
and when more than 1 GiB or a cut connection stops them, the last ones stay and the command fails. All the target prints
goes to standard error. Links are left out.

Before a job goes to a host other than `local`, `koryph remote` scans the history it sends, `HEAD`
and `main`, for secrets; a finding is refused and nothing is sent. A false positive the owner has
judged goes into gitleaks' own `.gitleaksignore`.

Each numbered slot has its own `flock` lock under `~/.cache/koryph/slots`
(`$XDG_CACHE_HOME/koryph/slots` when that is set); the slots limit concurrent jobs started from
this workstation; when every matching slot is busy, the job waits on a lock.

## The pool

`~/.config/koryph/hosts` (`$XDG_CONFIG_HOME/koryph/hosts` when that is set), one host per line;
`#` starts a comment; slots default to 1:

```text
# ssh-alias  platform        state  slots
local        aarch64-darwin  on     2
build1       x86_64-linux    on     3
```

`local` is this workstation. Platforms are named in full (`x86_64-linux`, `aarch64-darwin`,
`aarch64-linux`). The file is personal: koryph reads it and only `koryph host` writes it.
`auto` takes the first host in the file's order that is on, fits the platform and has a free slot.

## Host rules

- Hosts run build and test jobs only: never a harness or a model call.
- Hosts hold no keys and no credentials. Code arrives as a git bundle.
- Each host needs a POSIX shell, `nix`, `git`, `mkdir`, `mktemp`, `cat` and `rm` before the dev
  shell starts. SSH hosts also need `base64`; `DIR` needs `tar`, on `local` too. The dev shell must
  provide `make` and the target's tools.
- Services a test starts bind to loopback on the host, or run in a [test run](test-tiers.md)'s own network.
- A host for test runs needs what rootless Podman cannot bring itself, set up once by the owner: `newuidmap` and
  `newgidmap` (Ubuntu's `uidmap`), a range for the job's user in `/etc/subuid` and `/etc/subgid`, and a policy that lets
  Podman load a local archive. Best is the job user's own, `$HOME/.config/containers/policy.json`, which Podman reads
  instead of the host's. This one refuses all but archives:
  `{"default":[{"type":"reject"}],"transports":{"docker-archive":{"":[{"type":"insecureAcceptAnything"}]}}}`.
  Easier is Ubuntu 24.04's package `golang-github-containers-common`: its `/etc/containers/policy.json` lets every
  account on the host use any image, unsigned and from any registry.

## Known limits

- Jobs use the owner's `ssh` configuration as it is. Set `ForwardAgent no` for compute hosts.
- A local process that inherits the slot's descriptor keeps its slot until it closes the descriptor
  or exits.
- Two `koryph host` runs with different `XDG_CACHE_HOME` values can overwrite each other's
  change.
- A slot count with a leading zero (`02`) is refused.
- A job on a host reached over `ssh` that itself exits 255 is refused as an `ssh` failure,
  because 255 is also `ssh`'s own exit status.
- Ctrl-C can leave files that had arrived in `koryph/remote-*` beside `koryph/remote/`, until the worktree is removed.
