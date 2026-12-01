# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The workflow targets come from assets/workflow.mk; this file holds koryph's own.

# core.hooksPath is shared by every worktree, and main's worktrees have only .githooks/.
KORYPH_HOOKS := .githooks
include assets/workflow.mk

.PHONY: lint-shell test test-unit test-workflow

lint:: lint-shell

lint-shell: ## shellcheck the scripts and hooks
	shellcheck -x assets/scripts/*.sh assets/hooks/* .githooks/* tests/workflow/*.sh

# --- tests -----------------------------------------------------------------
test: test-unit test-workflow ## Run all local tests

test-unit: ## Unit tests (none yet; first feature plan adds them)
	@echo "no unit tests yet"

test-workflow: ## The shared workflow's guard rails, end to end in a throwaway clone
	bash tests/workflow/guardrails.sh
