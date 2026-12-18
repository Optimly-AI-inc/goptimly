# Every target runs in Docker. The host needs Docker and nothing else — no Go
# toolchain, no module cache, no GOPATH. That keeps the build reproducible and
# stops this repository from writing anything outside the checkout.
IMAGE  := optimly-go-dev
DOCKER := docker
GO     := $(DOCKER) run --rm -v "$(CURDIR)":/src -w /src $(IMAGE)

.PHONY: help build test vet fmt check clean

help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk -F':.*?## ' '{printf "  %-8s %s\n", $$1, $$2}'

build: ## Build the Docker test image
	$(DOCKER) build -t $(IMAGE) .

test: ## Run the tests inside Docker
	$(GO) go test -race -count=1 ./...

vet: ## Run go vet inside Docker
	$(GO) go vet ./...

fmt: ## Format sources (writes to your checkout, still using the container toolchain)
	$(GO) go fmt ./...

check: build ## Build the image and run vet + tests, the same gate CI runs
	$(GO) sh -c 'go vet ./... && go test -race -count=1 ./...'

clean: ## Remove the local image
	-$(DOCKER) rmi $(IMAGE)
