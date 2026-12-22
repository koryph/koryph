<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Testing rules

- **Each acceptance criterion has a test** that fails without the change.
- **A test passes or fails the same way on every host**; a flaky test is fixed before anything
  else is merged; reruns, retries and longer timeouts are not fixes ([AGENTS.md](../AGENTS.md)).
- **Performance is a target, not correctness.** A timing or capacity measurement is reported; it
  blocks a merge only when the spec marks its requirement a gate ([specs](specs.md#rules)).
- **Small, focused suites.** Test a component through its contract in isolation; no giant
  end-to-end tests to prove the platform. Integration and end-to-end tests: [test tiers](test-tiers.md).
