APP        := microfast-server
MODULE     := github.com/888zxc/microfast
VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS    := -s -w -X $(MODULE)/pkg/version.Version=$(VERSION) -X $(MODULE)/pkg/version.BuildTime=$(BUILD_TIME)

.PHONY: all build build-version run test bench lint vet fmt clean docker-build docker-run help

all: lint test build  ## Default: lint → test → build

build:  ## Build the server binary
	go build -o $(APP) ./cmd/server

build-version:  ## Build with version/time injected via ldflags
	go build -ldflags "$(LDFLAGS)" -o $(APP) ./cmd/server

run: build  ## Build and run the server
	./$(APP)

test:  ## Run all tests with race detector
	go test -race -v -timeout 120s ./...

bench:  ## Run benchmarks
	go test -run='^$$' -bench=. -benchmem -count=3 ./...

lint: vet fmt  ## Run all static checks

vet:  ## Run go vet
	go vet ./...

fmt:  ## Check gofmt formatting
	@UNFORMATTED=$$(gofmt -l .); \
	if [ -n "$$UNFORMATTED" ]; then \
		echo "Unformatted files:"; echo "$$UNFORMATTED"; exit 1; \
	fi

clean:  ## Remove build artifacts
	rm -f $(APP)

docker-build:  ## Build Docker image
	docker build --build-arg VERSION=$(VERSION) --build-arg BUILD_TIME=$(BUILD_TIME) -t microfast:$(VERSION) .

docker-run: docker-build  ## Run in Docker
	docker run --rm -p 8080:8080 microfast:$(VERSION)

help:  ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'
