<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Compute hosts

The optional `compute` group runs a `make` target on a build host from a pool kept outside the
repository, so tests run on every supported platform.

## Targets

```mermaid
flowchart LR
  M[make remote<br/>T, HOST, PLATFORM] --> S[free slot on a matching host<br/>wait only if all are busy]
  S -->|git bundle over ssh stdin| J[job script on host]
  S -->|local: bundle piped in| J
  J --> C[clone into ~/koryph-jobs<br/>nix develop --command make T]
  C --> O[output streamed, status returned,<br/>directory removed]
```

```sh
make remote T=test PLATFORM=x86_64-linux   # any enabled host of that platform
make remote T=lint HOST=build1             # one named host
make remote T=lint                         # any enabled host
make hosts                                 # owner: show the pool
make host HOST=local STATE=off             # owner: take a host out of the pool
```

`make remote` bundles the **committed** `HEAD`, sends it to the host over ssh stdin, clones it
into a fresh directory under `~/koryph-jobs`, runs `nix develop --command make <target>`,
streams the output, returns the exit status and removes the directory. Uncommitted changes are
never tested. A `flock` slot lock per host, under `~/.cache/koryph/slots`, limits concurrent
jobs started from this workstation; when every matching slot is busy, the job waits on a lock.

## The pool

`~/.config/koryph/hosts` (or `$KORYPH_HOSTS`), one host per line; `#` starts a comment:

```text
# ssh-alias  platform        state  slots
local        aarch64-darwin  on     2
build1       x86_64-linux    on     3
```

`local` is this workstation. Platforms are named in full (`x86_64-linux`, `aarch64-darwin`,
`aarch64-linux`). The file is personal: koryph reads it and only `make host` writes it.

## Host rules

- Hosts run build and test jobs only: never a harness or a model call.
- Hosts hold no keys and no credentials. Code arrives as a git bundle.
- Each host needs `nix`, `git` and `bash`; anything else comes from the project's dev shell.
- Services a test starts bind to loopback on the host.

## Known limits

- Jobs use the owner's `ssh` configuration as it is. Set `ForwardAgent no` for compute hosts.
- A process a job leaves running keeps its slot lock until it ends.
- Two `make host` runs with different `XDG_CACHE_HOME` values can overwrite each other's change.
- A slot count with a leading zero (`02`) is refused, and `make host` cannot change a read-only
  pool file.
