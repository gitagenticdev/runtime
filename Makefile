.PHONY: build test clean docker lint run-node run-cli help

BIN_DIR := bin
LDFLAGS := -ldflags="-s -w -X main.version=$$(git describe --tags --always --dirty 2>/dev/null || echo dev)"

help:
	@echo "GitAgentic Runtime — make targets:"
	@echo ""
	@echo "  build       Build all binaries into ./bin"
	@echo "  test        Run tests"
	@echo "  lint        Run golangci-lint"
	@echo "  docker      Build Docker image"
	@echo "  run-node    Run a local node on :9000"
	@echo "  run-cli     Build and run the ga CLI"
	@echo "  clean       Remove build artifacts"

build:
	@mkdir -p $(BIN_DIR)
	go build $(LDFLAGS) -o $(BIN_DIR)/gitagentic-node ./node
	go build $(LDFLAGS) -o $(BIN_DIR)/ga ./cli
	go build $(LDFLAGS) -o $(BIN_DIR)/git-remote-gitagentic ./cmd/git-remote-gitagentic
	@echo "✓ built into $(BIN_DIR)/"

test:
	go test -race -cover ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "install: https://golangci-lint.run"; exit 1; }
	golangci-lint run ./...

docker:
	docker build -t gitagentic/node:latest .

run-node: build
	./$(BIN_DIR)/gitagentic-node --port 9000 --bootstrap node.gitagentic.dev

run-cli: build
	./$(BIN_DIR)/ga --help

clean:
	rm -rf $(BIN_DIR) coverage.* dist/
