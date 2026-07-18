.PHONY: build test lint fmt clean install

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS  = -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

# Build all binaries
build:
	go build -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/thumbtui ./cmd/thumbtui
	go build -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/thumbcli ./cmd/thumbcli
	go build -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/thumbinstall ./cmd/thumbinstall

# Install to GOPATH/bin
install:
	go install -ldflags "$(LDFLAGS)" ./cmd/thumbtui
	go install -ldflags "$(LDFLAGS)" ./cmd/thumbcli
	go install -ldflags "$(LDFLAGS)" ./cmd/thumbinstall

# Run tests
test:
	go test -race -cover ./...

# Run tests with verbose output
test-verbose:
	go test -race -cover -v ./...

# Run linter
lint:
	golangci-lint run ./...

# Format code
fmt:
	gofmt -s -w .
	goimports -w .

# Tidy modules
tidy:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/

# Run all checks (format, lint, test)
check: fmt lint test

# Build for Alpine Linux (amd64)
build-alpine:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/thumbtui ./cmd/thumbtui
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/thumbcli ./cmd/thumbcli
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/thumbinstall ./cmd/thumbinstall
