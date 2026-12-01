.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-30s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

.PHONY: unit
unit: ## Run all unit tests.
	@go test -v ./output/... ./input/... ./internal/...

.PHONY: e2e
e2e: ## Run all e2e tests.
	@cd tests && go test -v -count=1 -timeout 15m ./...
