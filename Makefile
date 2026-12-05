# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The workflow targets come from .koryph/koryph.mk, which koryph enter writes.

.PHONY: help test package

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## /{printf "%-12s %s\n", $$1, $$2}' Makefile .koryph/koryph.mk

test: ## Go tests
	go test ./...

package: ## Build the koryph binary
	nix build .#koryph

include .koryph/koryph.mk
