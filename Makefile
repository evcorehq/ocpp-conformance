SHELL := /bin/bash

.PHONY: help rig-citrineos rig-up rig-down

help: ## List the targets
	@grep -E '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "%-16s %s\n", $$1, $$2}'

rig-citrineos: ## Run the rig stories against CitrineOS v2.1.0 and store the report in results/
	rig/run.sh citrineos-v2.1.0

rig-up: ## Start the CitrineOS v2.1.0 target and leave it running
	docker compose --file rig/citrineos-v2.1.0/compose.yaml up --detach --wait

rig-down: ## Stop the CitrineOS v2.1.0 target and remove its data
	docker compose --file rig/citrineos-v2.1.0/compose.yaml down --volumes --remove-orphans
