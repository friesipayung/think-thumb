# Phase 0: Project Scaffolding

> Monorepo setup, tooling, CI baseline. No runtime features.

## Goals

- Establish Go monorepo structure (`cmd/`, `internal/`, `pkg/`)
- Configure build tooling (Makefile, GoReleaser, golangci-lint)
- Set up testing framework
- Create module stubs for all future components

## Directory Structure

```
think-thumb/
├── cmd/
│   ├── thumbtui/         # Main TUI entry point
│   │   └── main.go
│   ├── thumbcli/         # CLI utilities (hw-detect, config gen)
│   │   └── main.go
│   └── thumbinstall/     # USB installer tool
│       └── main.go
├── internal/
│   ├── tui/              # Bubbletea models, views, components
│   ├── agent/            # AI agent: tools, session, runner
│   ├── ollama/           # Ollama API client
│   ├── hw/               # Hardware detection
│   ├── config/           # Config management
│   ├── wifi/             # WiFi management (nmcli)
│   ├── preview/          # File preview engine
│   └── fs/               # File manager logic
├── pkg/
│   ├── protocol/         # Shared types (LSP-style tool defs, messages)
│   └── sixel/            # Image rendering (sixel/kitty/chafa)
├── configs/
│   ├── default.toml      # Default config
│   └── themes/           # TUI color themes
├── scripts/
│   ├── build.sh
│   └── mkiso.sh
├── build/
│   ├── alpine/           # Alpine overlay, profile scripts
│   └── openrc/           # OpenRC service files
├── test/
│   └── integration/      # E2E tests
├── Makefile
├── .goreleaser.yml
├── .golangci.yml
├── go.mod
└── go.sum
```

## Tasks

- [ ] `go mod init github.com/friesipayung/think-thumb`
- [ ] Create `cmd/thumbtui/main.go` (prints banner, exits)
- [ ] Create `cmd/thumbcli/main.go` (stub CLI with subcommands)
- [ ] Create `cmd/thumbinstall/main.go` (stub)
- [ ] Create `internal/` package stubs with README
- [ ] Create `pkg/protocol/` shared types: `Message`, `ToolDef`, `ToolResult`
- [ ] Write `Makefile` with targets: `build`, `test`, `lint`, `clean`, `fmt`
- [ ] Write `.goreleaser.yml` (linux/amd64 + arm64, thumbtui + thumbcli + thumbinstall)
- [ ] Write `.golangci.yml` (standard linters)
- [ ] Set up `go test ./...` pass on all packages
- [ ] Add GitHub Actions CI: lint + test + build
- [ ] Commit + push

## Makefile Targets

```makefile
.PHONY: build test lint fmt clean

build:
	go build -o bin/thumbtui ./cmd/thumbtui
	go build -o bin/thumbcli ./cmd/thumbcli
	go build -o bin/thumbinstall ./cmd/thumbinstall

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
	goimports -w .

clean:
	rm -rf bin/
```

## Acceptance Criteria

- `make build` produces 3 binaries in `bin/`
- `make test` passes (all packages have at least a placeholder test)
- `make lint` clean
- CI green on GitHub

## Dependencies

None (first phase).

## Estimated Effort

~1 day
