# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The workflow targets come from .koryph/koryph.mk, which koryph enter writes.

.PHONY: help test image-check run-check package site-build site

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## /{printf "%-12s %s\n", $$1, $$2}' Makefile .koryph/koryph.mk

test: ## Go tests
	go test -timeout 30m ./...

image-check run-check: SYSTEM = $(shell nix eval --raw --impure --expr builtins.currentSystem)
image-check: ## Check koryph.lib.image, on Linux only; the second build fails if it differs from the first
	nix build --no-link -L .#checks.$(SYSTEM).image
	nix build --no-link --rebuild .#checks.$(SYSTEM).image

run-check: ## Check koryph.lib.testRun, on Linux with rootless Podman only
	nix run -L .#checks.$(SYSTEM).run

package: ## Build the koryph binary
	nix build .#koryph

# The site's Node comes from the flake's pinned nixpkgs, outside the dev shell.
site-build: ## Build the site into site/dist
	nix shell --inputs-from . nixpkgs#nodejs --command sh -c 'cd site && npm ci && npm run build'

site: site-build ## Build the site and serve it on localhost:4321
	nix shell --inputs-from . nixpkgs#nodejs --command sh -c 'cd site && npm run preview'

include .koryph/koryph.mk
