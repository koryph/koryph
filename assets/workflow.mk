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

.PHONY: help setup fmt lint lint-format lint-docs plan-check plan-status approve merge push

help: ## List targets
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

# --- setup -----------------------------------------------------------------
# Until a project splits its allowed_signers into trust/, signatures show against the old file.
setup: ## Enable the hooks and direnv; show signatures checked against trust/approvers
	git config core.hooksPath '$(KORYPH_HOOKS)'
	git config gpg.ssh.allowedSignersFile $(if $(wildcard allowed_signers),allowed_signers,trust/approvers)
	@if command -v direnv >/dev/null; then direnv allow; else echo "direnv not installed: use 'nix develop' instead"; fi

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

# Optional groups add their targets when installed.
-include $(KORYPH_DIR)compute.mk
