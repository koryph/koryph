# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# Every target calls the dev shell's koryph, built from this tree. CONFIRM and OVERSIZE reach it
# through the environment: make exports variables given on its command line.

.PHONY: help approve merge push review diff plan-status doctor setup fmt lint test remote hosts host package release

help: ## List the targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## /{printf "%-12s %s\n", $$1, $$2}' Makefile

approve: ## Owner only: approve plans/P.md in a signed commit (P=slug)
	koryph approve $(P)

merge: ## Owner only: merge plan/P with the review note (P=slug FILE=note [CONFIRM=<commit>] [OVERSIZE=<reason>])
	koryph merge $(P) $(FILE)

# The tracked shell merges the cutover; the engine's push refuses a done commit its own merge did not write.
push: ## Owner approves: push main as a fast-forward ([CONFIRM=<commit>])
	CONFIRM=$(CONFIRM) .koryph/scripts/plan.sh push

review: ## Show plan/P's review card (P=slug [FILE=note])
	koryph review $(P) $(FILE)

diff: ## Show plan/P's change against main side by side ([P=slug])
	koryph diff $(P)

plan-status: ## List plans and their status on main
	koryph status

doctor: ## Check the installation; changes nothing
	koryph doctor

setup: ## Owner only: install the hooks in this clone
	koryph setup

fmt: ## Format tracked and new files
	koryph fmt

lint: ## Run every check, then go vet
	koryph lint
	go vet ./...

test: ## Go tests
	go test ./...

remote: ## Run make T on the committed HEAD on a compute host (T=target [PLATFORM=p] [HOST=alias])
	koryph remote "$(T)" "$(HOST)" "$(PLATFORM)"

hosts: ## Show the compute host pool
	koryph hosts

host: ## Owner only: enable or disable a pool host (HOST=alias|local STATE=on|off)
	koryph host "$(HOST)" "$(STATE)"

package: ## Build the koryph binary
	nix build .#koryph

release: ## Owner tags and pushes a signed release (V=x.y.z [CONFIRM=<commit>])
	koryph release $(V)
