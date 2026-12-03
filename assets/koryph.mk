# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# koryph enter writes this file; a project's Makefile may include it and add its own fmt:: and lint:: steps.

koryph_goal := $(.DEFAULT_GOAL)

.PHONY: approve merge push review diff plan-status doctor setup fmt lint remote hosts host release

approve: ## Approve plans/P.md in a signed commit; the owner's unless [autonomy] delegates it (P=slug)
	koryph approve $(P)
merge: ## Merge plan/P with the review note; the owner's unless [autonomy] delegates it (P=slug FILE=note [CONFIRM=plan/P's id] [OVERSIZE=<reason>])
	koryph merge "$(P)" "$(FILE)"
push: ## Push main as a fast-forward; the owner's unless [autonomy] delegates it ([CONFIRM=main's id])
	koryph push
review: ## Show plan/P's review card (P=slug [FILE=note])
	koryph review "$(P)" "$(FILE)"
diff: ## Show plan/P's change against main side by side ([P=slug])
	koryph diff $(P)
plan-status: ## List plans and their status on main
	koryph status
doctor: ## Check the installation; changes nothing
	koryph doctor
setup: ## The owner's step: install the hooks in this clone
	koryph setup
fmt:: ## Format the tracked and untracked, not ignored, files with koryph.toml's formatters
	koryph fmt
lint:: ## Check those files' formatting and that docs/ READMEs link every page
	koryph lint
remote: ## Run make T on the committed HEAD on a compute host (T=target [PLATFORM=p] [HOST=alias])
	koryph remote "$(T)" "$(HOST)" "$(PLATFORM)"
hosts: ## Show the compute host pool
	koryph hosts
host: ## Turn a pool host on or off (HOST=alias|local STATE=on|off)
	koryph host "$(HOST)" "$(STATE)"
release: ## Owner tags and pushes a signed release (V=x.y.z [CONFIRM=<commit>])
	koryph release $(V)

.DEFAULT_GOAL := $(koryph_goal)
