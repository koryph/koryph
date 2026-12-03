<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Containers: build rules for OCI images

## Problem

Projects that ship services need images that are secure, observable, small and portable. Without
shared rules each project picks its own base images, users, logging and tags, and the images
share no layers. The owner chose (2026-12-02) Nix-built OCI images, with the defaults supplied by koryph's flake
([decision 0004](../docs/decisions/0004-engine.md)).

## Behaviour

```mermaid
flowchart LR
  F[project flake<br/>package + entrypoint] --> O[koryph flake output<br/>image defaults]
  O --> I1[OCI image<br/>x86_64-linux]
  O --> I2[OCI image<br/>aarch64-linux]
  I1 & I2 --> C[image check<br/>user, size, SBOM, scan]
  C --> T[e2e tests run<br/>the same images]
  C --> R[owner release<br/>signed, pushed by digest]
```

koryph's flake exports the image function, and the rules page comes with the shared docs. The
two targets below are revised to `koryph` commands when this spec is planned. A project declares each image in its own flake with one call.

- **Build.** Images are built by Nix from the project's flake, layered by store path so images
  that share dependencies share layers. Each platform builds natively on a compute host of that
  platform (`make remote`); no emulation. Builds are reproducible: the same commit gives the
  same image digest.
- **Security defaults** (overridable only with a reason in the call):
  - a non-root numeric user;
  - no shell, package manager or other tool the entrypoint does not need;
  - a root filesystem the service never writes; writable paths are declared volumes;
  - no secret, key or `.env` in any layer; configuration arrives as environment at run time;
  - an SBOM generated from the Nix closure, and a vulnerability scan whose findings above a
    severity the project sets in `koryph.toml` fail the check.
- **Observability.** A service logs structured JSON to stdout and stderr, exports traces and
  metrics over OTLP to an endpoint given by the standard `OTEL_*` environment variables, and
  serves a liveness and a readiness endpoint. The image records them in OCI labels.
- **Size.** Each image declares a size budget; the check fails above it and prints the largest
  store paths.
- **Portability.** Plain OCI image and runtime spec: the image runs under Docker, Podman and
  containerd. Standard `org.opencontainers.image.*` labels carry source, revision and version.
- **Release.** The owner pushes images by digest and signs them; tags are names, never the
  identity of an image.

| Target                          | Does                                  |
| ------------------------------- | ------------------------------------- |
| `make image NAME=<image>`       | builds the image for this platform    |
| `make image-check NAME=<image>` | user, size budget, labels, SBOM, scan |

## Acceptance criteria

- [ ] AC1: an image built twice from one commit has the same digest.
- [ ] AC2: two images sharing a dependency share its layer.
- [ ] AC3: `make image-check` fails on an image that runs as root, contains a shell the entrypoint
  does not use, exceeds its size budget, or has a scan finding above the threshold, and names
  the cause in the refusal form.
- [ ] AC4: the same image definition builds on `x86_64-linux` and `aarch64-linux` hosts.
- [ ] AC5: an image runs under Podman and Docker with the same result.
- [ ] AC6: an image's labels name its source repository, commit and version.

## Out of scope

- Orchestration (Kubernetes manifests, Compose files), registries and deployment.
- Windows and macOS images.
- Dockerfile builds.
- Runtime policy enforcement (admission controllers, seccomp profiles beyond the runtime default).
