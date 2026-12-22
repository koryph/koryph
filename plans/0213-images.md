---
issue: none
spec: specs/containers.md
status: approved
size: 111
files:
  - nix/image.nix
  - nix/tests/image.nix
  - flake.nix
  - Makefile
  - assets/docs/containers.md
  - site/astro.config.mjs
  - docs/dev/testing.md
  - specs/containers.md
skills: []
verify:
  - make lint
  - make site-build
  - make remote T=image-check PLATFORM=x86_64-linux
---

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0213: container images from koryph's flake

`koryph.lib.image`: one Nix call that builds an OCI image, refuses to build one that breaks a rule, and scans it.
Spec: containers F1 to F4, AC1 to AC4 and AC7. AC5 is 0215's; AC6 is the owner's check, written in 0215.

**After 0210,** which sets the 15,000-line ceiling and counts `nix/tests/*` as tests, and the specs' amendments.

## Decided before this plan

- **By the owner, 2026-12-21,** relayed by the coordinating session: the scan fails on high and critical findings, and
  accepted ones stand with reasons in `.grype.yaml`; there is no `aarch64-linux` host, so that platform is declared
  alike and marked planned; health endpoints are not recorded in image labels, and a service still offers both.
- **By the coordinating session, open to the owner's change:** nixpkgs' `dockerTools`, not nix2container, which adds a
  flake input and a patched skopeo for faster pushes; sbomnix, not syft (Evidence); no `koryph` command, `koryph.toml`
  key or make target for a project, since `nix build` and `nix run` are enough; the shell rule goes by the names AC3
  lists, not by what a file does.

## Evidence

A prototype of these files, run on 2026-12-21 on an x86_64 Ubuntu 24.04 host of the pool:

- `koryph remote image-check` passed: both builds, the second with `--rebuild`.
- Step 6 as written: 26 high and critical findings, exit 2; with them accepted, exit 0; both SBOMs each time.
- On one curl closure, grype found 27 glibc CVEs through sbomnix's SBOM and none through syft's of the image.

## Steps

One commit for the code and its test, one for the docs, one that ticks the spec.

1. **`nix/image.nix`,** as below. `root` is the configuration as a store file: the image holds that file's closure, so
   the checks see what `Env` and the arguments bring in too. They run in the image's own build.

2. **`nix/tests/image.nix`,** as below. Each refusal is shown by the public image failing to build. The archives are
   this check's output, so `--rebuild` generates them again and compares them (AC1).

3. **`flake.nix`:** `lib.image`, and `checks.<system>.image` for the two Linux systems only.

4. **`Makefile`:** `image-check`, which builds that check, then builds it again with `--rebuild`.

5. **Docs:** `assets/docs/containers.md`, as below, after `workflow/testing` in `site/astro.config.mjs`; the target's
   row in `docs/dev/testing.md`. No role page links it: a plan that needs it names it.

6. **AC7, once, by hand,** since its database changes daily. In a new git repository outside this one, commit a copy of
   `nix/image.nix`, this `Makefile` and this `flake.nix` (`REV` is the nixpkgs revision in koryph's `flake.lock`), with
   the `flake.lock` that `nix flake lock` writes:

   ```make
   scan:
   	nix run .#curl.scan; status=$$?; wc -c sbom/curl.cdx.json sbom/curl.spdx.json; exit $$status
   ```

   ```nix
   {
     inputs.nixpkgs.url = "github:NixOS/nixpkgs/REV";
     outputs =
       { nixpkgs, ... }:
       let
         pkgs = nixpkgs.legacyPackages.x86_64-linux;
       in
       {
         packages.x86_64-linux.curl = import ./image.nix {
           inherit pkgs;
           name = "curl";
           version = pkgs.curl.version;
           source = "https://example.org/project";
           revision = "0123abc";
           entrypoint = [ (pkgs.lib.getExe pkgs.curl) ];
           maxMiB = 150;
         };
         devShells.aarch64-darwin.default = nixpkgs.legacyPackages.aarch64-darwin.mkShellNoCC { packages = [ nixpkgs.legacyPackages.aarch64-darwin.gnumake ]; };
         devShells.x86_64-linux.default = pkgs.mkShellNoCC { packages = [ pkgs.gnumake ]; };
       };
   }
   ```

   There, `koryph remote scan auto x86_64-linux` must exit 2, listing high or critical findings and two SBOMs that are
   not empty. Commit a `.grype.yaml` with one line for each of those findings, and it must exit 0, both SBOMs again:

   ```yaml
   ignore:
     - { vulnerability: CVE-2019-1010022, reason: a trial of the scan }
   ```

   The merge note holds both exit statuses, the number of findings, the SBOMs' sizes and grype's database date
   (`nix run nixpkgs#grype -- db status`).

7. **Spec:** tick AC1, AC2, AC3, AC4 and AC7.

### `nix/image.nix`

```nix
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# koryph.lib.image: nixpkgs' layered image, refused when it breaks a rule of assets/docs/containers.md.
{
  pkgs,
  name,
  version,
  source,
  revision,
  entrypoint,
  # The most the store paths it holds may take, as Nix measures them (NAR size).
  maxMiB,
  user ? 65532,
  # Paths the service writes; the rest of its file system is read-only.
  volumes ? [ ],
  config ? { },
  # The rules this image does not keep, each with its reason: { shell = "the entrypoint is a script"; }
  waive ? { },
}:
let
  inherit (pkgs) lib;
  reasoned =
    rule:
    lib.elem rule [
      "root"
      "shell"
    ]
    && builtins.isString waive.${rule}
    && lib.trim waive.${rule} != "";
  refused = why: next: "koryph image: refused ${name}: ${why}. Next: ${next} (you)";
  full = config // {
    Entrypoint = map toString entrypoint;
    User = "${toString user}:${toString user}";
    Volumes = lib.genAttrs volumes (_: { });
    Labels = (config.Labels or { }) // {
      "org.opencontainers.image.source" = source;
      "org.opencontainers.image.revision" = revision;
      "org.opencontainers.image.version" = version;
    };
  };
  # Every store path the configuration names is in the image, so this file's closure is the image's.
  root = pkgs.writeText "${name}-config.json" (builtins.toJSON full);
  closure = pkgs.closureInfo { rootPaths = [ root ]; };
  shells = lib.optionalString (!waive ? shell) "sh bash dash ash zsh ksh fish busybox";
  hasShell = refused "it holds a shell, $path/bin/$shell" "drop what brings it in, or waive shell with the reason";
  tooBig = refused "$size bytes are over its budget of ${toString maxMiB} MiB" "make it smaller, or raise maxMiB";
  # Runs in the image's own build, so there is no image that has not passed it.
  check = ''
    refuse() { echo "$1" >&2; exit 1; }
    while read -r path; do
      for shell in ${shells}; do
        [ ! -e "$path/bin/$shell" ] || refuse "${hasShell}"
      done
    done <${closure}/store-paths
    size=$(cat ${closure}/total-nar-size)
    if [ "$size" -gt ${toString (maxMiB * 1048576)} ]; then
      refuse "${tooBig}"
    fi
  '';
  scan = pkgs.writeShellApplication {
    name = "${name}-scan";
    runtimeInputs = [
      pkgs.sbomnix
      pkgs.grype
    ];
    text = ''
      out=''${1:-sbom}
      mkdir -p "$out"
      sbomnix ${root} --cdx "$out/${name}.cdx.json" --spdx "$out/${name}.spdx.json" --csv /dev/null
      grype "sbom:$out/${name}.cdx.json" --fail-on high
    '';
  };
in
assert lib.assertMsg pkgs.stdenv.hostPlatform.isLinux (
  refused "it is for ${pkgs.stdenv.hostPlatform.system}" "pass the pkgs of a Linux system"
);
assert lib.assertMsg (lib.all reasoned (lib.attrNames waive)) (
  refused "waive takes root and shell, each with a reason" "correct waive"
);
assert lib.assertMsg (builtins.isInt user && (user > 0 || user == 0 && waive ? root)) (
  refused "its user is not a number above 0" "set user, or for 0 waive root with the reason"
);
(pkgs.dockerTools.streamLayeredImage {
  inherit name;
  tag = version;
  config = full;
}).overrideAttrs
  (old: {
    buildCommand = check + old.buildCommand;
    passthru = (old.passthru or { }) // {
      inherit scan;
    };
  })
```

### `nix/tests/image.nix`

```nix
# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0

# What koryph.lib.image builds and refuses (specs/containers.md AC1 to AC4).
{ pkgs, image }:
let
  inherit (pkgs) lib;
  of =
    package: args:
    image (
      {
        inherit pkgs;
        name = package.pname;
        version = "1.2.3";
        source = "https://example.org/project";
        revision = "0123abc";
        entrypoint = [ (lib.getExe package) ];
        maxMiB = 100;
      }
      // args
    );
  shell = {
    config.Env = [ "SHELL=${lib.getExe pkgs.bash}" ];
  };
  hello = of pkgs.hello { volumes = [ "/data" ]; };
  second = of pkgs.which { };
  waived = of pkgs.hello (
    shell
    // {
      user = 0;
      waive.root = "a test";
      waive.shell = "a test";
    }
  );
  # Refused while it is evaluated, and refused by the image's own build.
  throws = args: !(builtins.tryEval (of pkgs.hello args).drvPath).success;
  log = args: "${pkgs.testers.testBuildFailure (of pkgs.hello args)}/testBuildFailure.log";
in
assert lib.all throws [
  { user = 0; }
  { user = "0"; }
  { waive.root = " "; }
  { waive.shell = true; }
  { waive.size = "no such rule"; }
];
pkgs.runCommand "image" { nativeBuildInputs = [ pkgs.jq ]; } ''
  grep -E 'refused hello: [0-9]+ bytes are over its budget of 1 MiB\. Next: .* \(you\)$' ${log { maxMiB = 1; }}
  # A shell only the environment names is in the image too, so the check covers more than the entrypoint.
  grep -E 'refused hello: it holds a shell, .*bash.*/bin/(ba)?sh\. Next: .* \(you\)$' ${log shell}
  mkdir a b c $out
  ${hello} | tee $out/hello.tar | tar -xC a
  ${second} | tar -xC b
  ${waived} | tar -xC c
  config() { cat "$1/$(jq -r '.[0].Config' "$1/manifest.json")"; }
  config a | jq -e '.config
    | .User == "65532:65532" and .Volumes == {"/data": {}}
      and .Labels["org.opencontainers.image.source"] == "https://example.org/project"
      and .Labels["org.opencontainers.image.revision"] == "0123abc"
      and .Labels["org.opencontainers.image.version"] == "1.2.3"'
  config c | jq -e '.config.User == "0:0"'
  # Layers are named by their content: both images hold glibc in the same one.
  glibc() {
    for layer in "$1"/*/layer.tar; do
      if tar -tf "$layer" | grep -x '/\?${lib.removePrefix "/" pkgs.glibc.outPath}/lib/libc\.so\.6' >/dev/null; then
        basename "$(dirname "$layer")"
      fi
    done
  }
  [ -n "$(glibc a)" ] && [ "$(glibc a)" = "$(glibc b)" ]
''
```

### `assets/docs/containers.md`

````markdown
<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Container images

Read this when a plan builds, scans or releases an image. A project declares each image in its own flake with
`koryph.lib.image`; there is no Dockerfile.

## Declare an image

```nix
packages.x86_64-linux.api = koryph.lib.image {
  pkgs = nixpkgs.legacyPackages.x86_64-linux;
  name = "api";
  version = "1.4.0";
  source = "https://example.org/project";
  revision = self.rev or "dirty";
  entrypoint = [ "${api}/bin/api" "--port" "8080" ];
  maxMiB = 120;
  volumes = [ "/data" ];
  config.Env = [ "SSL_CERT_FILE=${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt" ];
};
```

- `maxMiB` is a budget for the store paths the image holds, as Nix measures them (NAR size). `user` is a number, 65532
  unless given. `config` takes the other
  [OCI configuration](https://github.com/opencontainers/image-spec/blob/main/config.md) fields; what koryph sets wins.
- `waive.shell` or `waive.root`, each a reason, lifts that refusal; root also takes `user = 0`. An entrypoint that
  is a script needs a shell. Shells are found by name (`sh`, `bash`, `busybox` and such) in each package's `bin/`.
- An image is built on Linux of its own platform, so build it with `koryph remote`
  ([compute hosts](compute.md)). `aarch64-linux` is declared the same way. **Status:** planned: proof there.
- `nix build .#api` gives a script that streams the image: `./result | podman load`, or `docker load`.
- Store paths are layers, so images built from one nixpkgs share them.

## Scan it

`nix run .#api.scan` writes the SBOM, CycloneDX and SPDX, into `sbom/` and fails on a high or critical finding. It
downloads the vulnerability database, so a plan's `verify:` or a release runs it, never a hook. An accepted finding goes
into the project's `.grype.yaml`, always with its reason; the reviewer reads each:

```yaml
ignore:
  - vulnerability: CVE-2019-1010022
    package: { name: glibc }
    reason: disputed by glibc's maintainers
```

## What koryph does not check

The reviewer does:

- **Contents:** no package manager and no tool the service does not run; no secret in any layer: every path of
  the Nix store can be read, so never give a build one.
- **Files:** it writes only under its `volumes`, so it runs with a read-only root.
- **Configuration,** secrets included: from the environment or a mounted file, at run time.
- **Logs:** JSON lines on standard output and standard error.
- **Traces and metrics:** OTLP, to the endpoint the standard `OTEL_*` variables name.
- **Health:** a liveness and a readiness endpoint, named in the project's own docs.

## Release it

The owner's step: `skopeo copy` to the registry, then `cosign sign` on the digest it prints. A tag is a name, never an
image's identity.
````

## Why koryph, not Orca

Orca builds nothing. nixpkgs builds the image; what it lacks is the refusals, which every project would write again.

## What the tests do not show

- The image running: 0215. `aarch64-linux`: no host.
- The refusal's text for a bad user or waiver: `tryEval` shows only that the evaluation stops.

## Expected size

`size: 111`, measured on the prototype: `Makefile` 6, `flake.nix` 10, `nix/image.nix` 94, `site/astro.config.mjs` 1.
Tests 70 lines, the page 2.8 KB.

## Known limits

- A shell under another name, or outside a package's `bin/`, is not seen.
- A build's inputs are what the project's packages give: an unreproducible package gives a differing image.
- A registry's digest depends on the pusher's compression, so the archive is what is compared.

## Risks

- **Waivers become routine.** Many packages bring bash in. Each waiver is a reason in the call, for the reviewer.
