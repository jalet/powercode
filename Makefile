VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
LDFLAGS  := -s -w \
	-X github.com/jalet/powercode/internal/version.Version=$(VERSION) \
	-X github.com/jalet/powercode/internal/version.Commit=$(COMMIT)
BINARY   := ./bin/powercode
PKG      := ./cmd/powercode

.PHONY: build image lint test clean all

all: build image

build:
	@echo "→ copying build context..."
	@rm -rf cmd/powercode/build_context
	@cp -r build/package cmd/powercode/build_context
	@echo "→ building $(BINARY)..."
	@mkdir -p bin
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(BINARY) $(PKG)
	@echo "✓ $(BINARY)"

image:
	@echo "→ building Docker image..."
	$(BINARY) build
	@echo "✓ powercode:latest"

lint:
	@echo "→ running golangci-lint..."
	golangci-lint run ./...

test:
	@echo "→ running tests..."
	go test -v -race ./...

clean:
	@echo "→ cleaning..."
	@rm -rf bin/ cmd/powercode/build_context/
	@echo "✓ cleaned"
