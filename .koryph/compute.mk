# SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me)
# SPDX-License-Identifier: Apache-2.0
#
# The compute group's targets, included by workflow.mk when installed. See docs/compute.md.
# T, HOST, PLATFORM and STATE reach the script through the environment (make exports
# command-line variables), so the shell never parses their values.

.PHONY: remote hosts host

remote: ## Run make $(T) on the committed HEAD on a compute host (T=target [PLATFORM=p] [HOST=alias])
	$(KORYPH_DIR)scripts/remote.sh run "$$T" "$${HOST:-auto}" "$${PLATFORM:-any}"

hosts: ## Show the compute host pool
	$(KORYPH_DIR)scripts/remote.sh hosts

host: ## Owner only: enable or disable a pool host (HOST=alias|local STATE=on|off)
	$(KORYPH_DIR)scripts/remote.sh host "$$HOST" "$$STATE"
