# Contributing to Think-Thumb

> **⚠️ Maintenance Notice**
> This repository is **not actively maintained**. The author may not respond to issues or merge PRs in a timely manner. If you find this project useful, the best way forward is to **fork it and make it your own**.

## Forking & Building Your Own

Think-Thumb is released under the [MIT License](LICENSE) — you are free to:

- **Fork** this repo and modify it for your own use case
- **Build on top of it** — add features, change the TUI, swap the LLM backend, target a different distro
- **Create your own project** inspired by the same idea but with a different approach entirely
- **Redistribute** under the same or a different license

If you build something based on Think-Thumb, a mention back is appreciated but not required.

### Ideas for Forks

- Target a different Linux distro (Debian, Fedora, Arch)
- Support ARM64 / Raspberry Pi
- Use a different LLM backend (llama.cpp, vLLM, LocalAI)
- Build a different TUI (textual, ncurses, GTK terminal)
- Add multi-user / networking features
- Focus on a specific use case (education, security, dev tools)

## Development Setup

### Prerequisites

- Go 1.25+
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

## Submitting Changes

Pull requests are welcome but may not be reviewed quickly (see maintenance notice above). If you need changes merged urgently, maintaining your own fork is the recommended path.

## Known Issues

See [CHANGELOG.md](CHANGELOG.md) for known limitations.
