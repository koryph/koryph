---
issue: none
spec: specs/test-tiers.md
status: approved
size: 140
files:
  - nix/run.nix
  - nix/tests/run.nix
  - nix/tests/page.spec.js
  - nix/tests/playwright.config.js
  - nix/tests/page/index.html
  - flake.nix
  - Makefile
  - assets/docs/test-tiers.md
  - assets/docs/testing.md
  - assets/docs/compute.md
  - site/astro.config.mjs
  - docs/dev/architecture.md
  - docs/dev/testing.md
  - docs/user/install.md
  - specs/test-tiers.md
  - specs/containers.md
  - specs/project.md
skills: []
verify:
  - make lint
  - make site-build
  - go test -count=1 -run '^TestBudget$' ./internal/cli
  - |-
    log=$(go run ./cmd/koryph remote run-check auto x86_64-linux nix/tests/test-results 2>&1) || { echo "$log"; exit 1; }
    dir=$(echo "$log" | sed -n "s/^koryph remote: the job's files are in //p")
    failed=page-a-failure-leaves-its-files
    for file in web.log $failed-chromium/trace.zip $failed-chromium/video.webm $failed-firefox/trace.zip \
      $failed-firefox/video.webm $failed-webkit/trace.zip $failed-webkit/video.webm
    do test -s "$dir/$file" || { echo "did not come back: $file"; exit 1; }; done
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0215: test runs beside real services

`koryph.lib.testRun`: a command that starts a project's services in rootless Podman on a network with no way out, runs
the tests there, and removes everything. Spec: test tiers UC1, UC2, F1 to F3, AC1 to AC5; containers AC5. After 0213,
whose files and images it uses, and 0214, which brings the results back.

**Before approval:** every `x86_64-linux` host that is on in the pool can run rootless Podman, or the owner turns it off
with `koryph host NAME off`, since `auto` takes any of them. On each, the owner prepares it once; on Ubuntu 24.04:

```sh
sudo apt-get install --yes --no-install-recommends uidmap golang-github-containers-common
```

The second package brings `/etc/containers/policy.json`. It has one rule, `insecureAcceptAnything`, for everything: any
user's Podman, Buildah or Skopeo on the host accepts any image, unsigned, from a local archive or any registry. Its
dependency is a network helper, which Nix's Podman does not use. Then the prototype's `run-check`, which starts
containers from images pinned by koryph's lock, passes on each through `koryph remote`, as the user the jobs run as.

## Decided before this plan

- **By the owner, 2026-12-21,** relayed by the coordinating session: rootless Podman, set up once per host by the owner;
  60 seconds for each service to become ready; `aarch64-linux` marked planned; Docker proven by one check by hand;
  the isolation test's outside page is never on an address the internet can reach.
- **By the coordinating session, open to the owner's change:** one function for both tiers; readiness is a command run
  beside the tests, since the project's images hold no shell for a health check to use; Podman comes from nixpkgs, so a
  host needs only what must be root's.

## Evidence

On 2026-12-21, on an x86_64 Ubuntu 24.04 host of the pool:

- `make run-check`, as below, passed in a throwaway virtual machine that Nix built and ran there without root, with what
  the owner's command above brings: `newuidmap`, `newgidmap`, the two ranges and the files of the second package. It was
  emulated, so Playwright's timeout alone was raised, to 300 seconds.
- There too, a run whose service's `ready` command hung ended after 60 seconds, naming the service.
- There too, the image's user could write to its volume with a read-only root and no capabilities.
- There too, with an unrelated container running all the while, a container on an ordinary network reached the check's
  outside page and one on an `--internal` network did not. A copy of the run without `--internal` failed. The page is
  served inside the network namespace Podman keeps for its networks: the machine itself could not reach it. A container
  on a second network would prove nothing, since Podman keeps ordinary networks apart too.
- Podman without any `policy.json` refused to import an image, and Nix's Podman brings none: hence the host's.
- `browsers = true` sets a font (Chromium drew no text without one) and Mesa's software EGL driver (WebKit would not
  start).

**Not proven:** the same on a pool host itself: the one tried has no `newuidmap` yet. What the first run of `verify:`
shows wrong there is fixed within this plan's files.

## Steps

One commit for the code and its tests, one for the docs, one that ticks the specs.

1. **`nix/run.nix`,** as below. `--read-only-tmpfs=false`: Podman otherwise gives a read-only container a writable
   `/tmp`, and an image that needs one must declare it.

2. **`nix/tests/`,** as below: one service image and three runs of it, which pass, fail and are stopped. With them,
   `playwright.config.js` with the three projects, `baseURL` `http://web:8080` and `test-tiers.md`'s trace, video and
   screenshot settings, and `page/index.html` with the heading and the button.

3. **`flake.nix`:** `lib.testRun`, `checks.<system>.run`.

4. **`Makefile`:** `run-check`, which runs that check. It is not in `nix build`'s sandbox, which has no Podman.

5. **Docs:** `assets/docs/test-tiers.md`, as below, in the site's menu after `workflow/containers`; one link to it in
   `testing.md`, which every implementer and reviewer reads; the target's row in `docs/dev/testing.md`; one sentence on
   the flake's `lib` in `install.md`; edge E33 in `architecture.md`, as the amendments give it; and in `compute.md`'s
   host rules, with one sentence at The pool, "`auto` takes the first host in the file's order that is on, fits the platform and
   has a free slot.":

   ```markdown
   - Services a test starts bind to loopback on the host, or run in a [test run](test-tiers.md)'s own network.
   - A host for test runs needs what rootless Podman cannot bring itself, set up once by the owner: `newuidmap` and
     `newgidmap`, a range for the job's user in `/etc/subuid` and `/etc/subgid`, and `/etc/containers/policy.json`, which
     says what images Podman may load. On Ubuntu 24.04 the packages `uidmap` and `golang-github-containers-common` bring
     the commands and the policy, which accepts every image, unsigned ones and those from a registry included.
   ```

6. **Specs:** tick test tiers AC1 to AC5 and containers AC5; `project.md`'s component row loses its status.

### After the merge, before 1.2.0: Docker, by the owner

Containers AC6, once, on a Mac with OrbStack. The first command prints the directory that is `DIR` below:

```sh
go run ./cmd/koryph remote run-check auto x86_64-linux nix/tests/test-results
open -a OrbStack    # until docker info answers
docker load -i DIR/web.tar
docker run -d --name koryph-web --platform linux/amd64 --read-only --cap-drop=ALL \
  --security-opt=no-new-privileges -p 127.0.0.1:8080:8080 web:1
curl -fsS --retry 5 --retry-connrefused http://127.0.0.1:8080/ | grep 'It runs'
docker rm -f -v koryph-web && docker rmi web:1
```

It passes when `grep` prints the heading. Then a commit on `main` ticks AC6, naming the date and Docker's version.

### `nix/run.nix`

```nix
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# koryph.lib.testRun: a command that runs a project's tests beside its services, in rootless Podman, on a network
# with nothing else on it (assets/docs/test-tiers.md).
{
  pkgs,
  name,
  command,
  # By its host name: image, a Nix image; ready, a shell program that succeeds once it serves; env; and trusted, true
  # for an image that must write its own file system or change user, such as a database's.
  services ? { },
  packages ? [ ],
  browsers ? false,
}:
let
  inherit (pkgs) lib;
  path =
    packages
    ++ [
      pkgs.bash
      pkgs.coreutils
    ]
    ++ lib.optional browsers pkgs.playwright-test;
  # Chromium draws no text without a font, and WebKit does not start without an EGL driver.
  drawing = lib.optionalAttrs browsers {
    FONTCONFIG_FILE = pkgs.makeFontsConf { fontDirectories = [ pkgs.dejavu_fonts ]; };
    __EGL_VENDOR_LIBRARY_FILENAMES = "${pkgs.mesa}/share/glvnd/egl_vendor.d/50_mesa.json";
    LIBGL_DRIVERS_PATH = "${pkgs.mesa}/lib/dri";
    LIBGL_ALWAYS_SOFTWARE = "1";
  };
  variables =
    env: lib.escapeShellArgs (lib.mapAttrsToList (key: value: "--env=${key}=${toString value}") env);
  each = f: lib.concatStrings (lib.mapAttrsToList f services);
  confined = "--read-only --read-only-tmpfs=false --cap-drop=all --security-opt=no-new-privileges";
  # The store is mounted into it, so it holds only /bin/sh and the user list.
  runner = pkgs.dockerTools.streamLayeredImage {
    name = "koryph-test-runner";
    contents = [
      pkgs.dockerTools.binSh
      pkgs.dockerTools.fakeNss
    ];
    includeStorePaths = false;
  };
  tests = pkgs.writeShellScript "${name}-tests" ''
    ${each (
      service: s: ''
        timeout --signal=KILL 60 bash -c \
          'until ${pkgs.writeShellScript service s.ready} >/dev/null 2>&1; do sleep 0.2; done' || {
          echo "koryph test run: refused ${name}: ${service} is not ready after 60 seconds." \
            "Next: read test-results/${service}.log (you)" >&2
          exit 1
        }
      ''
    )}
    exec ${pkgs.writeShellScript "${name}-command" command}
  '';
in
assert lib.assertMsg
  (lib.all (n: builtins.match "[a-z0-9]([a-z0-9-]*[a-z0-9])?" n != null) (
    [ name ] ++ lib.attrNames services
  ))
  "koryph test run: refused ${name}: its name and its services' are host names. Next: use a to z, 0 to 9 and - (you)";
pkgs.writeShellApplication {
  inherit name;
  runtimeInputs = [
    pkgs.podman
    pkgs.gnused
    pkgs.gnutar
  ];
  text = ''
    id=${name}-$$-$RANDOM
    echo "koryph test run: $id" >&2
    archive=$(mktemp)
    clean() {
      status=$?
      trap "" HUP INT TERM PIPE
      set +e
      rm -f "$archive"
      if [ "$status" != 0 ]; then
        mkdir -p test-results
        ${each (
          service: _: ''
            podman logs "$id-${service}" >test-results/${service}.log 2>&1
          ''
        )}
      fi
      left=0
      podman rm --force --volumes --time 0 --filter "label=koryph.run=$id" >/dev/null || left=1
      podman network rm --ignore "$id" >/dev/null || left=1
      if [ "$left" = 1 ]; then
        echo "koryph test run: refused ${name}: Podman could not remove all of $id." \
          "Next: podman ps --all --filter label=koryph.run=$id (you)" >&2
        [ "$status" != 0 ] || status=1
      fi
      exit "$status"
    }
    trap clean EXIT
    trap "exit 129" HUP
    trap "exit 130" INT
    trap "exit 141" PIPE
    trap "exit 143" TERM
    # The image's own id, as another run may move its tag. An image is a script that streams it, or its archive.
    load() {
      if [ -x "$1" ]; then "$1" 2>/dev/null; else cat "$1"; fi >"$archive" &&
        podman load --quiet --input "$archive" >/dev/null &&
        tar -xOf "$archive" manifest.json | sed -nE 's/.*"Config": *"([0-9a-f]{64})\.json".*/\1/p'
    }
    with=(--pull=never --http-proxy=false --label "koryph.run=$id" --network "$id")
    podman network create --internal "$id" >/dev/null
    ${each (
      service: s: ''
        image=$(load ${s.image})
        podman run --detach --name "$id-${service}" --network-alias ${service} "''${with[@]}" \
          ${variables (s.env or { })} \
          ${lib.optionalString (!(s.trusted or false)) confined} \
          "$image" >/dev/null
      ''
    )}
    image=$(load ${runner})
    podman create --name "$id" --init --shm-size=1g "''${with[@]}" --tmpfs /tmp --env HOME=/tmp \
      --env PATH=${lib.makeBinPath path} ${variables drawing} \
      --volume /nix/store:/nix/store:ro --volume "$PWD:/work" --workdir /work "$image" ${tests} >/dev/null
    # In the background, so a signal is taken at once.
    podman start --attach "$id" &
    wait $!
  '';
}
```

### `nix/tests/run.nix`

```nix
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# Runs koryph.lib.testRun beside a page served from an image of koryph.lib.image (specs/test-tiers.md AC1 to AC5).
# It needs a Linux host with rootless Podman: make run-check.
{
  pkgs,
  image,
  testRun,
}:
let
  server = pkgs.lib.getExe pkgs.darkhttpd;
  web = {
    image = image {
      inherit pkgs;
      name = "web";
      version = "1";
      source = "https://example.org/project";
      revision = "0123abc";
      entrypoint = [
        server
        "${./page}"
        "--port"
        "8080"
      ];
      volumes = [ "/data" ];
      maxMiB = 100;
    };
    ready = "curl -fsS http://web:8080/";
  };
  run =
    name: command:
    pkgs.lib.getExe (testRun {
      inherit pkgs name command;
      services = { inherit web; };
      packages = [ pkgs.curl ];
      browsers = true;
    });
in
pkgs.writeShellApplication {
  name = "run-check";
  runtimeInputs = [
    pkgs.podman
    pkgs.jq
    pkgs.gnused
    pkgs.gnugrep
    pkgs.findutils
  ];
  text = ''
    fail() { echo "run-check: $1" >&2; exit 1; }
    # ended STATUS WANTED: how the run that wrote tmp/log ended. It left no container and no network.
    ended() {
      cat tmp/log >&2
      [ "$1" = "$2" ] || fail "a run exited $1, not $2"
      id=$(started)
      containers=$(podman ps --all --quiet --filter "label=koryph.run=$id")
      [ -z "$containers" ] || fail "$id left a container"
      absent network "$id"
    }
    # 1 is Podman's word for absent; any other status is a failure to look.
    absent() {
      found=0
      podman "$1" exists "$2" || found=$?
      [ "$found" = 1 ] || fail "$1 $2 is left, or Podman failed: $found"
    }
    started() { sed -n 's/^koryph test run: \([a-z0-9-]*\)$/\1/p' tmp/log | grep .; }
    cd nix/tests
    rm -rf tmp
    mkdir tmp

    # What a run must not reach: a page inside the network namespace Podman keeps for its networks, which each
    # ordinary network reaches. Nothing listens on the host.
    namespace=(podman unshare --rootless-netns)
    ip=$("''${namespace[@]}" ${pkgs.lib.getExe' pkgs.iproute2 "ip"} -4 -json route get 192.0.2.1 |
      jq -er '.[0].prefsrc')
    port=$((20000 + RANDOM % 20000))
    trap 'set +e; xargs -r kill <tmp/pid; jobs -p | xargs -r kill; rm -rf tmp' EXIT
    "''${namespace[@]}" ${server} "$PWD/page" --addr "$ip" --port "$port" --pidfile "$PWD/tmp/pid" >/dev/null &
    echo "http://$ip:$port/" >tmp/outside

    status=0
    ${run "passes" "OUTSIDE=$(cat tmp/outside) playwright test"} 2>tmp/log || status=$?
    ended "$status" 0
    podman run --rm --pull=never --network podman --volume /nix/store:/nix/store:ro \
      --entrypoint ${pkgs.lib.getExe pkgs.curl} web:1 -fsS "$(cat tmp/outside)" |
      grep 'It runs' || fail "no network reaches the page outside"

    status=0
    ${run "fails" "FAIL=1 playwright test"} 2>tmp/log || status=$?
    ended "$status" 1

    ${run "stopped" "touch tmp/ready; sleep 600"} 2>tmp/log &
    stopped=$!
    SECONDS=0
    until [ -e tmp/ready ]; do
      { [ "$SECONDS" -lt 120 ] && kill -0 "$stopped"; } || fail "the run to stop did not start: $(cat tmp/log)"
      sleep 0.2
    done
    web=$(podman inspect "$(started)-web")
    jq -e '.[0] | .HostConfig.ReadonlyRootfs and (.EffectiveCaps // []) == []' <<<"$web"
    volume=$(jq -er '.[0].Mounts[0].Name' <<<"$web")
    kill -TERM "$stopped"
    status=0
    wait "$stopped" || status=$?
    ended "$status" 143
    absent volume "$volume"
    # For the check under Docker (specs/containers.md AC6).
    ${web.image} >test-results/web.tar
  '';
}
```

### `nix/tests/page.spec.js`

```js
// SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
// SPDX-License-Identifier: Apache-2.0

const { test, expect } = require('@playwright/test');
test('a page is driven', async ({ page }) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'It runs' })).toBeVisible();
  await page.getByRole('button', { name: 'Press' }).click();
  await expect(page.getByRole('button', { name: 'Pressed' })).toBeVisible();
});
test('nothing outside is reached', async ({ page }) => {
  test.skip(!process.env.OUTSIDE);
  await expect(page.goto(process.env.OUTSIDE, { timeout: 5000 })).rejects.toThrow();
});
test('a failure leaves its files', async ({ page }) => {
  test.skip(!process.env.FAIL);
  await page.goto('/');
  expect(await page.title()).toBe('another');
});
```

### `assets/docs/test-tiers.md`

````markdown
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
packages.x86_64-linux.e2e = koryph.lib.testRun {
  pkgs = nixpkgs.legacyPackages.x86_64-linux;
  name = "e2e";
  services.api = {
    image = self.packages.x86_64-linux.api;
    env.DATABASE_URL = "postgres://postgres@db/postgres";
    ready = "curl -fsS http://api:8080/ready";
  };
  services.db = {
    image = pkgs.dockerTools.pullImage { … };   # pinned by digest and hash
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

- **Services** start together, so one that needs another waits for it. `ready` is a shell program run beside the tests,
  since the project's own images hold no shell. Each runs with a read-only root and no
  capabilities; `trusted = true` lifts that for an image that is not the project's own.
- **The command** runs in the project's directory and reaches the services by name and nothing else. To keep its files,
  it writes them there.
- **Browsers:** `browsers = true` adds Playwright's runner with Chromium, Firefox and WebKit from nixpkgs. Do not
  install Playwright from npm: its version must match the browsers'.

On a compute host, `test-results` comes back whether the tests passed or not:

```sh
koryph remote test-e2e auto x86_64-linux test-results   # the target: nix run .#e2e
```

`aarch64-linux` is declared the same way. **Status:** planned: proof there.

## Browser tests

- Find elements by role and label. Wait on what Playwright checks, never on time. `retries` stays 0.
- Set `trace` and `video` to `retain-on-failure` and `screenshot` to `only-on-failure`. Open a trace with
  `playwright show-trace`.

## Known limits

- `kill -9` of a run, or the host going down, leaves its containers:
  `podman ps --all --filter label=koryph.run` lists them.
- Loaded images stay in the Podman storage of the job's user; `podman image prune --all` clears them.
- Stopping `koryph remote` does not stop the job on the host; the run ends there and cleans up.
````

## Why koryph, not Orca

Orca runs sessions, not services. Podman starts containers; what it lacks is one command that isolates, waits, keeps the
logs and always cleans up, which every project would write again.

## What the tests do not show

A `trusted` service such as a database, a service that never gets ready, a clean-up that Podman refuses, and
`aarch64-linux`.

## Expected size

`size: 140`, measured on the prototype: `Makefile` 5, `flake.nix` 6, `nix/run.nix` 128, `site/astro.config.mjs` 1. Tests
about 149 lines, the page 3.7 KB, other docs about 0.8 KB.

## Known limits

- The browsers are about 2.4 GB in a host's Nix store, once per nixpkgs.

## Risks

- **A host's own Podman settings differ from the next one's.** On 2026-12-22, once prepared, all three `x86_64-linux`
  hosts of the pool passed the prototype's `run-check` and sent its files back. `verify:` runs it again on one.
