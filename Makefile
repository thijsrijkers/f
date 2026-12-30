# F lang — development commands
# Run `make` to list them. Add `## description` to a target to show it there.

.PHONY: help test lint fmt vet ci
.DEFAULT_GOAL := help

BOLD  := \033[1m
CYAN  := \033[36m
DIM   := \033[2m
RESET := \033[0m

help:
	@printf "\n$(BOLD)F lang$(RESET) $(DIM)— development commands$(RESET)\n\n"
	@grep -E '^[a-z]+:.*## ' $(MAKEFILE_LIST) | \
		awk -F':.*## ' '{printf "  $(CYAN)make %-6s$(RESET) %s\n", $$1, $$2}'
	@printf "\n"

# ---------------------------------------------------------------------------
# Quality
# ---------------------------------------------------------------------------

test: ## Run the tests (with race detector)
	go test -race ./tests/

lint: vet ## Run go vet and check formatting
	@out=$$(gofmt -l .); \
	if [ -n "$$out" ]; then \
		printf "Not formatted (run 'make fmt'):\n$$out\n"; exit 1; \
	fi

vet: ## Run go vet
	go vet ./...

fmt: ## Format all Go files
	gofmt -w .

ci: lint test ## Lint + test, same as CI
