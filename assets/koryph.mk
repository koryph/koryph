# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# koryph enter writes this file; a project's Makefile may include it and add its own fmt:: and lint:: steps.

koryph_goal := $(.DEFAULT_GOAL)

.PHONY: approve merge rebase push review diff plan-status stats doctor outdated upgrade skill setup fmt lint remote \
 hosts host release

approve: ## Approve plans/P.md in a signed commit; the owner's unless [autonomy] delegates it (P=slug)
	koryph approve $(P)
merge: ## Merge plan/P; the owner's unless [autonomy] delegates it (P=slug FILE=note [CONFIRM=id] [OVERSIZE=<reason>])
	koryph merge "$(P)" "$(FILE)"
rebase: ## Rebase plan/P onto main in its worktree; the owner's unless [autonomy] delegates merge (P=slug [A=--abort])
	koryph rebase $(A) $(P)
push: ## Push main as a fast-forward; the owner's unless [autonomy] delegates it ([CONFIRM=main's id])
	koryph push
review: ## Show plan/P's review card (P=slug [FILE=note])
	koryph review "$(P)" "$(FILE)"
diff: ## Show plan/P's change against main side by side ([P=slug])
	koryph diff $(P)
plan-status: ## List plans and their status on main
	koryph status
stats: ## Show the project's version, lines, plans, release state and plan branches; changes nothing
	koryph stats
doctor: ## Check the installation; changes nothing
	koryph doctor
outdated: ## Show the running koryph version, the newest release and whether a newer one exists
	koryph outdated
upgrade: ## Move the flake's koryph input to the newest release, or V, and commit it on a plan's branch ([V=x.y.z])
	koryph upgrade $(V)
skill: ## Fetch a listed source's skill, or place plan/<slug>'s pins (A="fetch SOURCE PATH [REF]"|"fetch NAME"|apply)
	koryph skill $(A)
setup: ## The owner's step: install the hooks in this clone
	koryph setup
fmt:: ## Format project files with the built-in formatters and each [[tool]] write
	koryph fmt
lint:: ## Run the built-in format checks, each [[tool]] check, the width check and the Markdown indexes under docs/
	koryph lint
remote: ## Run make T on the committed HEAD on a compute host (T=target [PLATFORM=p] [HOST=alias] [DIR=path])
	koryph remote "$(T)" "$(HOST)" "$(PLATFORM)" "$(DIR)"
hosts: ## Show the compute host pool
	koryph hosts
host: ## Turn a pool host on or off (HOST=alias|local STATE=on|off)
	koryph host "$(HOST)" "$(STATE)"
release: ## Owner tags and pushes a signed release (V=x.y.z [CONFIRM=<commit>])
	koryph release $(V)

.DEFAULT_GOAL := $(koryph_goal)
