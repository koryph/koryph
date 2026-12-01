<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Testing

## Tiers

| Tier        | Runs on                           | Speed   | Make target             | Examples                       |
| ----------- | --------------------------------- | ------- | ----------------------- | ------------------------------ |
| Unit        | any host, including the laptop    | seconds | `make test-unit`        | engine logic, encoders         |
| Integration | compute hosts                     | minutes | `make test-integration` | the plugin against a real Orca |
| End to end  | compute hosts                     | minutes | `make test-e2e`         | a project set up end to end    |
| Performance | scaled infrastructure, on request | varies  | separate suite          | load, scaling                  |

The shared workflow's own guard rails have `make test-workflow`: a throwaway clone with a
throwaway SSH key and a local fake origin runs every hook and the workflow `make` targets
(approve, merge, push, lint-docs) against this working
tree's scripts, so a test can fail before its fix exists.

A plan's `verify:` names the tiers that prove its spec. Each tier's target is added by the first
plan that needs it.

## Rules

- **Deterministic.** Inject clocks; never sleep on real time; events, not machine speed, decide
  outcomes. A flaky test is fixed before anything else is merged. Reruns, retries and longer
  timeouts are not fixes.
- **No host-dependent outcomes.** A test passes or fails the same way on every host.
- **Performance is not correctness.** Assertions about timing or capacity live in the
  performance suite, which never blocks a merge.
- **Each acceptance criterion has a test** that fails without the change.
- **Containers prefer the larger remote hosts.** Local containers are fine while the laptop is
  enabled as a compute host and they speed development.
- **Small, focused suites.** Test a component through its contract in isolation; no giant
  end-to-end tests to prove the platform.
