# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Every target runs inside the dev shell (direnv loads it; `nix develop` otherwise).
# Groups: setup, quality, tests, workflow. Add a target with a `## help` comment.

SHELL := bash
.DEFAULT_GOAL := help

.PHONY: help setup fmt lint lint-shell lint-docs test test-unit test-workflow plan-check plan-status approve merge push

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

# --- setup -----------------------------------------------------------------
setup: ## Enable the hooks and direnv; show signatures checked against allowed_signers
	git config core.hooksPath .githooks
	git config gpg.ssh.allowedSignersFile allowed_signers
	@if command -v direnv >/dev/null; then direnv allow; else echo "direnv not installed: use 'nix develop' instead"; fi

# --- quality ---------------------------------------------------------------
fmt: ## Format every tracked file
	scripts/fmt.sh write

lint: lint-shell lint-docs ## Run every check (formatting included)
	scripts/fmt.sh check

lint-shell: ## shellcheck the scripts and hooks
	shellcheck -x scripts/*.sh .githooks/* tests/workflow/*.sh

lint-docs: ## Every docs page is listed in its directory index
	scripts/docs-index.sh

# --- tests -----------------------------------------------------------------
test: test-unit test-workflow ## Run all local tests

test-unit: ## Unit tests (none yet; first feature plan adds them)
	@echo "no unit tests yet"

test-workflow: ## The shared workflow's guard rails, end to end in a throwaway clone
	bash tests/workflow/guardrails.sh

# --- workflow --------------------------------------------------------------
plan-check: ## Check staged files against the branch's approved plan
	scripts/plan.sh check

plan-status: ## List plans and their status on main
	scripts/plan.sh status

approve: ## Owner only: approve plans/$(P).md in a signed commit (P=slug)
	scripts/plan.sh approve $(P)

merge: ## Owner only: fast-forward main to plan/$(P) (P=slug [CONFIRM=<commit>])
	CONFIRM=$(CONFIRM) scripts/plan.sh merge $(P)

push: ## Owner approves: push main as a fast-forward ([CONFIRM=<commit>])
	CONFIRM=$(CONFIRM) scripts/plan.sh push
