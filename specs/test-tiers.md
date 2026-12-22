<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Test tiers: unit, integration and end-to-end

Inherits: the Owner, Agent and Project actors, P1 to P3 and N1 to N5 of [project](project.md).

## Problem

Projects need tests against real dependencies, and tests that drive the interface in real browsers, without slow or
flaky suites in every change. Each would otherwise invent its own tiers, fixtures and browser setup. The owner chose one
strategy, supplied by koryph, with Playwright (2026-12-02) and rootless Podman (2026-12-21).

## Actors

| Actor | What they want from this feature                                                    |
| ----- | ----------------------------------------------------------------------------------- |
| Agent | To run a plan's tests against real services on a host, and to see why a test failed |
| Owner | Hosts that keep nothing of a run, and one set-up step for each host                 |

```mermaid
flowchart LR
  P[plan's verify:] --> U[unit<br/>workstation]
  P -->|koryph remote| R[test run on a host:<br/>services and tests on<br/>a network with no way out]
  R -->|not passed| A[traces, videos and<br/>service logs come back]
  R --> D[everything removed]
```

## Use cases

### UC1 Run integration or end-to-end tests

- **Actor:** agent.
- **Goal:** the tests ran against their services and nothing else, and the host keeps nothing of the run.
- **Preconditions:** the project declares the run in its flake (F2); UC2 for the host; for end-to-end, the project's
  [images](containers.md).
- **Criteria:** AC1 to AC5.
- **Main flow:**
  1. The plan's `verify:` names the tier's target, and `koryph remote` runs it on a host.
  2. The run starts the services on a network of their own and waits until each is ready.
  3. It runs the project's test command there.
  4. It removes the services, their volumes and the network, and returns the command's status.
- **Extensions:**
  - 2a. A service is not ready after 60 seconds of waiting for it: the run fails, naming it.
  - 3a. A test reaches for anything but the services: it cannot connect.
  - 3b. A test fails: the services' logs join the test's own files, which come back ([engine](engine.md) UC13).
  - 3c. The run is interrupted or terminated: step 4 still happens. Not after `kill -9`.

### UC2 Prepare a host

- **Actor:** owner.
- **Goal:** the job's user can run rootless Podman.
- **Preconditions:** a compute host of the pool.
- **Criteria:** AC1.
- **Main flow:** the owner installs, once, what needs root ([compute hosts](../assets/docs/compute.md#host-rules)).
- **Extensions:** the part is missing: the run fails in Podman's words.

## Functional requirements

- **F1 Tiers** (UC1). Unit, integration and end-to-end, as [the page](../assets/docs/test-tiers.md) defines them. The
  project writes each target; koryph installs none, since a target that passes without tests proves nothing. A plan
  names the tiers; hooks run none. The [testing rules](../assets/docs/testing.md) hold in each.
- **F2 Test run** (UC1; AC1 to AC4). `koryph.lib.testRun` serves both upper tiers. Services are Nix images, so
  each is pinned and none is fetched during the run. The project's own run with a read-only root and no capabilities.
- **F3 Browsers** (UC1; AC2, AC4). Chromium, Firefox and WebKit, headless, with Playwright's runner, from the
  project's nixpkgs; nothing is downloaded by a test.

## Non-functional requirements

| Id  | Category    | Requirement                                                                                           | Observed by      | Gate |
| --- | ----------- | ----------------------------------------------------------------------------------------------------- | ---------------- | ---- |
| N1  | Portability | Runs on `x86_64-linux`. **Status:** planned: proof on `aarch64-linux`, declared alike; no host has it | `make run-check` | no   |

## Acceptance criteria

None is proven until its plan merges; the plan ticks it.

- [x] AC1: a test run on a host with rootless Podman starts an image of `koryph.lib.image`, reaches it by name and
  returns the command's status.
- [x] AC2: one test finds a heading and presses a button by role in all three browsers.
- [ ] AC3: no container, volume or network of a run is left after it passes, fails or is terminated.
  Missing: the volume is checked only after a terminated run.
- [x] AC4: in each browser, a page outside the run does not load, though a container on an ordinary network reaches it.
- [x] AC5: a failing browser test's trace and video, and the service's log, are on the workstation after
  `koryph remote`.

## Out of scope

- Performance and load tests, visual baselines, mobile and desktop interfaces, report dashboards.
- A tool that finds sleeps on real time: the reviewer does.
