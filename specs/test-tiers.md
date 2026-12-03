<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Test tiers: unit, integration and end-to-end

## Problem

Projects need integration and end-to-end tests, including tests that drive the user interface
headlessly, without letting slow or flaky suites into every change. Each project would otherwise
invent its own tiers, fixtures and browser setup. The owner chose (2026-12-02) one strategy,
installed by koryph, with Playwright for the user interface.

## Behaviour

```mermaid
flowchart LR
  P[plan verify:] -->|names the tiers<br/>its files touch| U[test-unit<br/>workstation, seconds]
  P --> I[test-integration<br/>real dependencies<br/>in containers]
  P --> E[test-e2e<br/>shipped images +<br/>headless Playwright]
  I & E -->|make remote| H[compute hosts<br/>both platforms]
  E --> A[on failure:<br/>trace, video,<br/>screenshots, logs]
```

| Tier        | Scope                                                                                  | Runs          | Target                  |
| ----------- | -------------------------------------------------------------------------------------- | ------------- | ----------------------- |
| unit        | one module, no network, disk or clock of its own                                       | workstation   | `make test-unit`        |
| integration | one service with its real dependencies (database, queue) in containers                 | compute hosts | `make test-integration` |
| end-to-end  | the whole system from the images that ship, driven through its user interface and APIs | compute hosts | `make test-e2e`         |

- **Selection.** Hooks never run tests. A plan's `verify:` names the tiers its files touch;
  nothing selects them automatically.
- **Determinism.** Every tier follows the testing rules: injected clocks, fixed seeds, no sleeps
  on real time, each test creates and removes its own data, no order between tests. A flaky test
  is a bug; retries, reruns and longer timeouts are not fixes.
- **Integration.** Dependencies start from pinned images on a private network per test run and
  are removed after it, pass or fail.
- **End-to-end.** The suite starts the project's own images ([containers](containers.md)), then
  drives the interface with Playwright: headless Chromium, Firefox and WebKit, pinned through the
  dev shell (never downloaded at test time). Tests locate elements by role and label, wait on
  conditions Playwright checks, never on time. A failing test keeps its trace, video, screenshots
  and service logs as artifacts that `make remote` copies back.
- **Platforms.** Integration and end-to-end tiers run on `x86_64-linux` and `aarch64-linux`
  hosts.

## Acceptance criteria

- [ ] AC1: each target exists in an installed project, runs only its tier, and passes with no
  tests defined.
- [ ] AC2: a test that sleeps on real time or reaches an undeclared network host fails.
- [ ] AC3: integration dependencies are gone after a run, whether it passed, failed or was
  interrupted.
- [ ] AC4: the end-to-end tier runs with no network access beyond its own services: browsers and
  drivers come from the dev shell.
- [ ] AC5: a failing end-to-end test leaves its trace, video and logs on the workstation after
  `make remote`.
- [ ] AC6: an example end-to-end test drives a page headlessly in all three browsers on both
  platforms.

## Out of scope

- Performance and load testing.
- Visual regression baselines.
- Mobile and native desktop interfaces.
- Test reporting dashboards.
