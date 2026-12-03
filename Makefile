# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The workflow targets come from the installed .koryph/workflow.mk; this file holds koryph's own.

include .koryph/workflow.mk

.PHONY: lint-shell lint-go package release test test-unit test-workflow

lint:: lint-shell lint-go

lint-go: ## go vet
	go vet ./...

package: ## Build the koryph binary (nix build .#koryph)
	nix build .#koryph

release: ## Owner tags and pushes a signed release: V=x.y.z ([CONFIRM=<commit>])
	CONFIRM=$(CONFIRM) scripts/release.sh $(V)

lint-shell: ## shellcheck the scripts and hooks
	shellcheck -x scripts/*.sh assets/scripts/*.sh assets/hooks/* tests/workflow/*.sh

# --- tests -----------------------------------------------------------------
test: test-unit test-workflow ## Run all local tests

test-unit: ## Go unit tests
	go test ./...

test-workflow: ## The shared workflow's guard rails, end to end in a throwaway clone
	bash tests/workflow/guardrails.sh
