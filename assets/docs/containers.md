<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Container images

Read this when a plan builds, scans or releases an image. A project declares each image in its own flake with
`koryph.lib.image`; there is no Dockerfile.

## Declare an image

```nix
outputs = { self, nixpkgs, koryph, ... }: let
  pkgs = nixpkgs.legacyPackages.x86_64-linux;
  api = pkgs.callPackage ./api.nix { }; # the project's own package
in {
  packages.x86_64-linux.api = koryph.lib.image {
    inherit pkgs;
    name = "api"; version = "1.4.0";
    source = "https://example.org/project";
    revision = self.rev or "dirty";
    entrypoint = [ "${api}/bin/api" "--port" "8080" ];
    maxMiB = 120;
    volumes = [ "/data" ];
    config.Env = [ "SSL_CERT_FILE=${pkgs.cacert}/etc/ssl/certs/ca-bundle.crt" ];
  };
};
```

- `maxMiB` is a budget for the store paths the image holds, as Nix measures them (NAR size). `user` is a number, 65532
  unless given. `config` takes the other
  [OCI configuration](https://github.com/opencontainers/image-spec/blob/main/config.md) fields; what koryph sets wins.
- `waive.shell` or `waive.root`, each a reason, lifts that refusal; root also takes `user = 0`. An entrypoint that
  is a shell script needs a shell. Shells are found by name (`sh`, `bash`, `busybox` and such) in each package's `bin/`.
- An image is built on Linux of its own platform, so build it with `koryph remote`
  ([compute hosts](compute.md)). `aarch64-linux` is declared the same way. **Status:** planned: proof there.
- `nix build .#api` gives a script that streams the image: `./result | podman load`, or `docker load`.
- Each store path is a layer, up to the builder's limit, so images built from one nixpkgs share layers.

## Scan it

`nix run .#api.scan` writes the SBOM, CycloneDX and SPDX, into `sbom/` and fails on a high or critical finding. It
downloads the vulnerability database, so a plan's `verify:` or a release runs it, never a hook. An accepted finding goes
into the project's `.grype.yaml`, always with its reason; the reviewer reads each:

```yaml
ignore:
  - { vulnerability: CVE-2019-1010022, package: { name: glibc }, reason: disputed by glibc's maintainers }
```

## What the reviewer checks, not koryph

- **Contents:** no package manager and no tool the service does not run; no secret in any layer: every path of
  the Nix store can be read, so never give a build one.
- **Files:** it writes only under its `volumes`, so it runs with a read-only root.
- **Configuration,** secrets included: from the environment or a mounted file, at run time.
- **Logs:** JSON lines on standard output and standard error.
- **Traces and metrics:** OTLP, to the endpoint the standard `OTEL_*` variables name.
- **Health:** a liveness and a readiness endpoint, named in the project's own docs.

## Release it

The owner's step: `skopeo copy --digestfile FILE` to the registry, then `cosign sign` on the digest in `FILE`. A tag is
a name, never an image's identity.
