# CONTRIBUTING.md — Development Guide

## Setup

### Prerequisites

- Go 1.24+
- Linux (development), Alpine Linux (target)
- Docker (for ISO builds)
- golangci-lint (optional, for linting)

### Clone & Build

```bash
git clone https://github.com/friesipayung/think-thumb.git
cd think-thumb
make build
```

### Run Tests

```bash
make test
```

### Lint

```bash
make lint
```

## Architecture

See [DESIGN.md](DESIGN.md) for full architecture overview.

### Monorepo Layout

```
cmd/                    Entry points (thin main.go)
├── thumbtui/           Main TUI application
├── thumbcli/           CLI utilities
└── thumbinstall/       USB installer

internal/               Private packages
├── tui/                Bubbletea TUI shell
├── agent/              AI agent + tools
├── ollama/             Ollama API client
├── hw/                 Hardware detection
├── config/             Configuration
├── installer/          USB installer logic
├── wifi/               WiFi management
├── preview/            File preview
└── fs/                 File manager

pkg/                    Public packages
├── protocol/           Shared types
└── sixel/              Image rendering
```

### Key Principles

1. **cmd/ is thin** — Only wiring and flags
2. **internal/ is private** — Go-enforced package boundaries
3. **No CGO** — Static binaries for Alpine compatibility
4. **Alpine-first** — Target OS is Alpine Linux
5. **Testable** — Mock filesystem, mock commands

### Adding a New Feature

1. Write spec in `docs/specifications/`
2. Add phase task in `docs/phases/`
3. Implement in `internal/`
4. Write tests (target 60%+ coverage)
5. Update documentation
6. Submit PR

### Testing

```bash
# Run all tests
make test

# Run specific package
go test -v ./internal/hw/...

# Run with coverage
go test -cover ./...

# Race detection
go test -race ./...
```

### Code Style

- Follow Go standard style
- Use `gofmt` + `goimports`
- Table-driven tests
- Error wrapping: `fmt.Errorf("context: %w", err)`
- Package doc comments

## Release Process

1. Update CHANGELOG.md
2. Tag release: `git tag v0.1.0`
3. Push tag: `git push origin v0.1.0`
4. GoReleaser creates GitHub Release
5. Build ISO: `scripts/mkiso.sh`
6. Upload ISO to release

## Known Issues

See [CHANGELOG.md](CHANGELOG.md) for known limitations.
