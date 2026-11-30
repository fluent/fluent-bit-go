PLUGIN      ?= out_multiinstance
FLB_VERSION ?= latest

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-30s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

.PHONY: tidy
tidy: ## Tidy the go.mod and go.sum files.
	@go mod tidy

.PHONY: build
build: ## Building the plugin as a shared library.
	@go build -buildmode=c-shared -o $(PLUGIN).so .

.PHONY: clean
clean: ## Remove generated files.
	@rm -rf *.so *.h *~

.PHONY: docker-build
docker-build: ## Build the Docker image for Fluent Bit image.
	@docker build --build-arg FLB_VERSION=$(FLB_VERSION) -t $(PLUGIN):$(FLB_VERSION) -f Dockerfile ../..

.PHONY: docker-run
docker-run: ## Run the plugin's Docker container.
	@docker run --rm $(PLUGIN):$(FLB_VERSION)
