# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The workflow's make targets. A project's Makefile includes this file first, then adds its own
# targets and its own recipes for the double-colon targets fmt and lint. Every target runs inside
# the dev shell. Add a target with a `## help` comment.

# This file's directory, read before a later include changes MAKEFILE_LIST.
KORYPH_DIR := $(dir $(lastword $(MAKEFILE_LIST)))
# The hooks make setup enables; a Makefile may set it before the include.
KORYPH_HOOKS ?= $(KORYPH_DIR)hooks
SHELL := bash

.PHONY: help setup doctor fmt lint lint-format lint-docs plan-check plan-status approve merge push review review-note review-done

help: ## List targets by group
	@$(KORYPH_DIR)scripts/help.sh $(MAKEFILE_LIST)

# --- setup -----------------------------------------------------------------
# Until main has trust/, signatures show against allowed_signers (the guards' rule); rerun once it does.
setup: ## Enable the hooks and direnv; show signatures checked against trust/approvers
	git config core.hooksPath '$(KORYPH_HOOKS)'
	git config gpg.ssh.allowedSignersFile $(if $(shell git cat-file -e refs/heads/main:trust 2>/dev/null && echo y),trust/approvers,allowed_signers)
	@if command -v direnv >/dev/null; then direnv allow; else echo "direnv not installed: use 'nix develop' instead"; fi

doctor: ## Check the installation, so a refusal reads as policy, not breakage; changes nothing
	KORYPH_HOOKS='$(KORYPH_HOOKS)' $(KORYPH_DIR)scripts/doctor.sh

# --- quality ---------------------------------------------------------------
fmt:: ## Format tracked and new files (installed files under .koryph/ excepted)
	$(KORYPH_DIR)scripts/fmt.sh write

lint:: lint-format lint-docs ## Run every check (formatting included)

lint-format: ## Tracked and new files are formatted (.koryph/ excepted)
	$(KORYPH_DIR)scripts/fmt.sh check

lint-docs: ## Every docs page is listed in its directory index
	$(KORYPH_DIR)scripts/docs-index.sh

# --- workflow --------------------------------------------------------------
plan-check: ## Check staged files against the branch's approved plan
	$(KORYPH_DIR)scripts/plan.sh check

plan-status: ## List plans and their status on main
	$(KORYPH_DIR)scripts/plan.sh status

approve: ## Owner only: approve plans/$(P).md in a signed commit (P=slug)
	$(KORYPH_DIR)scripts/plan.sh approve $(P)

merge: ## Owner only: fast-forward main to plan/$(P) (P=slug [CONFIRM=<commit>])
	CONFIRM=$(CONFIRM) $(KORYPH_DIR)scripts/plan.sh merge $(P)

push: ## Owner approves: push main as a fast-forward ([CONFIRM=<commit>])
	CONFIRM=$(CONFIRM) $(KORYPH_DIR)scripts/plan.sh push

# --- review ----------------------------------------------------------------
# P, OPEN and FILE reach the script through the environment, so the shell never parses them.
review: ## Show plan/$(P)'s review card, then a view (P=slug [OPEN=term|worktree])
	$(KORYPH_DIR)scripts/review.sh card "$$P" "$${OPEN:-}"

review-note: ## Attach FILE as the implementer's note on plan/$(P)'s tip (P=slug FILE=path)
	$(KORYPH_DIR)scripts/review.sh note "$$P" "$$FILE"

review-done: ## Remove plan/$(P)'s review worktree (P=slug)
	$(KORYPH_DIR)scripts/review.sh done "$$P"

# Optional groups add their targets when installed.
-include $(KORYPH_DIR)compute.mk
