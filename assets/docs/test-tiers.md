<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Test tiers

Read this when a plan adds or runs integration or end-to-end tests. The [testing rules](testing.md) hold in every tier.

| Tier        | Tests                                                                                 | Runs on                     | Usual target       |
| ----------- | ------------------------------------------------------------------------------------- | --------------------------- | ------------------ |
| unit        | one module, without network or disk                                                   | the workstation             | `test-unit`        |
| integration | one service with its real dependencies                                                | [compute hosts](compute.md) | `test-integration` |
| end-to-end  | the system from the [images](containers.md) that ship, through its interface and APIs | compute hosts               | `test-e2e`         |

The project writes the targets it needs, and none for a tier without tests. A plan's `verify:` names the tiers its
files touch; no hook runs tests.

## A test run

`koryph.lib.testRun` gives both upper tiers their services, on a network of their own:

```nix
packages.x86_64-linux.e2e =
  let
    pkgs = nixpkgs.legacyPackages.x86_64-linux;
  in
  koryph.lib.testRun {
    inherit pkgs;
    name = "e2e";
    services.api = {
      image = self.packages.x86_64-linux.api;
      env.DATABASE_URL = "postgres://postgres@db/postgres";
      ready = "curl -fsS http://api:8080/ready";
    };
    services.db = {
      # From nix run nixpkgs#nix-prefetch-docker -- --image-name postgres --image-tag 18 --arch amd64 --os linux
      image = pkgs.dockerTools.pullImage {
        imageName = "postgres";
        imageDigest = "sha256:5bf055c7e002b432aea71501b03b09c53097f68e4456a87529efb48637fae579";
        hash = "sha256-ju9/U7cwi+IkS4eoTerPEMzgVXGZu50QLcm3AKjMm4c=";
        finalImageTag = "18";
      };
      env.POSTGRES_HOST_AUTH_METHOD = "trust";
      ready = "pg_isready -h db";
      trusted = true;
    };
    packages = [ pkgs.curl pkgs.postgresql ];
    browsers = true;
    command = "playwright test";
  };
```

```mermaid
flowchart LR
  N[network with no way out] --> S[services started,<br/>under their names]
  S --> R{each ready within<br/>60 seconds?}
  R -- yes --> C[command, in a container<br/>with the store and<br/>the project mounted]
  C & R -->|passed, failed<br/>or stopped| D[containers, volumes and<br/>network removed]
  C & R -->|not passed| L[services' logs in test-results/]
```

- **Services** start one after another, by name, and none waits for another to be ready: one that needs another waits
  for it itself. Nix fetches their images before the run. `ready` is a shell program run beside the tests, since the
  project's own images hold no shell. Each runs with a read-only root and no capabilities; `trusted = true` lifts that
  for an image that is not the project's own.
- **The command** runs in the project's directory and reaches the services by name and nothing else. To keep its files,
  it writes them there.
- **Browsers:** `browsers = true` adds Playwright's runner with Chromium, Firefox and WebKit from nixpkgs. Do not
  install Playwright from npm: its version must match the browsers'.

On a compute host, name `test-results` to have it [come back](compute.md):

```sh
koryph remote test-e2e auto x86_64-linux test-results   # the target: nix run .#e2e
```

`aarch64-linux` is declared the same way. **Status:** planned: proof there.

## Browser tests

- Find elements by role and label. Wait on what Playwright checks, never on time. `retries` stays 0.
- Set `trace` and `video` to `retain-on-failure` and `screenshot` to `only-on-failure`. Open a trace with
  `playwright show-trace`.

## Known limits

- `kill -9` of a run, or the host going down, can leave its containers, their volumes, its network and an image archive
  in the temporary directory. `podman ps --all`, `podman network ls` and `podman volume ls` list what is left.
- Loaded images stay in the Podman storage of the job's user. `podman image prune --all` clears every unused one, those
  of other jobs too: the owner runs it while no job runs.
- Stopping `koryph remote` does not stop the job on the host; the run ends there and cleans up.
