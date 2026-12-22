<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Container images

Inherits: the Owner, Agent and Project actors, P1 to P3 and N1 to N5 of [project](project.md).

## Problem

Projects that ship services need images that are secure, small, observable and portable. Without shared rules each
picks its own base image, user, labels and logging, and the images share no layers. The owner chose images built by Nix
through koryph's flake (2026-12-02).

## Actors

| Actor | What they want from this feature                                   |
| ----- | ------------------------------------------------------------------ |
| Agent | To declare an image in one call and be told which rule it breaks   |
| Owner | To know what an image holds and which known vulnerabilities it has |

```mermaid
flowchart LR
  F[project flake<br/>koryph.lib.image] --> B{breaks a rule?}
  B -- yes --> X[not built, naming the cause]
  B -- no --> I[image, one platform]
  I --> S[SBOM and scan]
  I --> T[test tiers run it]
  S & T --> R[owner pushes by digest, signs]
```

## Use cases

### UC1 Build an image

- **Actor:** agent.
- **Goal:** an image of the service that keeps F2 exists for the host's platform.
- **Preconditions:** the project's flake takes koryph ([engine](engine.md) UC1); the host runs Linux.
- **Criteria:** AC1 to AC6.
- **Main flow:**
  1. The project declares the image in its flake with one call (F1).
  2. The agent builds it on a host of the platform ([engine](engine.md) UC13).
- **Extensions:**
  - 1a. A rule does not fit the service: the call waives it with a reason, which the reviewer reads.
  - 2a. The image breaks a rule: not built; the refusal names the cause and the way out (N5).
  - 2b. The system is not Linux: refused.

### UC2 Scan an image

- **Actor:** agent, for a plan's `verify:`; owner, before a release.
- **Goal:** the image's SBOM is written and its known vulnerabilities are judged.
- **Preconditions:** UC1; the network, for the vulnerability database.
- **Criteria:** AC7.
- **Main flow:**
  1. The scan writes the SBOM of everything in the image and matches it against the database.
  2. It passes when no finding is high or critical.
- **Extensions:**
  - 2a. A high or critical finding: the scan fails and lists it.
  - 2b. The project accepted the finding in its `.grype.yaml`, with the reason: it does not count.

## Functional requirements

- **F1 One call** (UC1; AC1, AC2, AC4, AC6). `koryph.lib.image` takes the project's own packages, the entrypoint and
  the image's name, version, source and revision, and gives a Docker archive any OCI runtime loads. Each store path is
  a layer, up to the format's limit. Nothing in it depends on the time or the host.
- **F2 Rules** (UC1; AC3). Over everything the image holds, not the entrypoint alone:
  - a non-root numeric user, 65532 unless given;
  - no shell, by the names shells have in a package's `bin/`;
  - at most the size the call must state, as Nix measures the closure (NAR size);
  - standard OCI labels for source, revision and version;
  - written paths declared as volumes.
- **F3 Scan** (UC2; AC7). The SBOM comes from the Nix closure, as CycloneDX and SPDX. It is never run by a hook.
- **F4 What the service does.** [The page](../assets/docs/containers.md) states the rules a reviewer checks: what an
  image must not hold (package managers, unneeded tools, secrets), a liveness and a readiness endpoint, logs, traces and
  configuration.

## Non-functional requirements

| Id  | Category    | Requirement                                                                                              | Observed by        | Gate |
| --- | ----------- | -------------------------------------------------------------------------------------------------------- | ------------------ | ---- |
| N1  | Portability | Builds for `x86_64-linux`. **Status:** planned: proof on `aarch64-linux`, declared alike; no host has it | `make image-check` | no   |

## Acceptance criteria

None is proven until its plan merges; the plan ticks it.

- [x] AC1: archives generated twice from identical pinned inputs are byte for byte the same.
- [x] AC2: two images that share a dependency share its layer.
- [x] AC3: an image whose user is not a number above 0, that holds `sh`, `bash`, `dash`, `ash`, `zsh`, `ksh`, `fish` or
  `busybox` in any package's `bin/`, or that is over its size is not built, and the refusal names the cause; a waiver
  with a reason lifts root and shell, and one without a reason is refused.
- [x] AC4: an image's labels name its source, revision and version, and its user and volumes are those declared.
- [x] AC5: an image serves under rootless Podman with a read-only root (by [test tiers](test-tiers.md) AC1).
- [x] AC6: the same image serves under Docker, checked once by hand before 1.2.0 is released: on 2026-12-22, with
  Docker 29.8.2.
- [x] AC7: the scan writes both SBOMs, fails on a high finding, and passes once `.grype.yaml` accepts every high and
  critical one.

## Out of scope

- Registries, deployment and orchestration; runtime policy beyond the runtime's defaults.
- Pushing and signing, which the page leaves to the owner's own tools.
- Dockerfile builds; Windows and macOS images; emulation.
