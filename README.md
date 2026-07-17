# Think-Thumb

> Bootable AI-powered terminal workstation on Alpine Linux.

Think-Thumb turns any USB drive into a portable AI workstation. Boot from USB, get a full TUI environment with local LLM inference via Ollama — no cloud, no accounts, no tracking.

## Features

- **TUI Shell** — Full terminal interface built with Bubbletea (Go)
- **Local LLM** — Ollama inference server with Gemma 4 E2B model
- **AI Agent** — Conversational AI with tool execution (file ops, shell, search)
- **File Manager** — Browse, preview, and manage files in the TUI
- **WiFi Manager** — Connect to WiFi networks via nmcli
- **Auto-Configuration** — Hardware detection auto-configures optimal LLM settings
- **Persistence** — USB persistence partition saves your data across reboots
- **Portable** — Boot on any x86_64 machine from USB

## Quick Start

### Prerequisites

- Go 1.24+
- Linux (development), Alpine Linux (target)

### Build

```bash
make build
```

Produces:
- `bin/thumbtui` — Main TUI application
- `bin/thumbcli` — CLI utilities
- `bin/thumbinstall` — USB installer

### Run

```bash
# Launch TUI (requires Ollama running)
./bin/thumbtui

# Detect hardware
./bin/thumbcli hw-detect

# Launch USB installer
./bin/thumbinstall
```

## Project Structure

```
cmd/                    Entry points
├── thumbtui/           Main TUI
├── thumbcli/           CLI tools
└── thumbinstall/       USB installer

internal/               Private packages
├── tui/                Bubbletea TUI
├── agent/              AI agent + tools
├── ollama/             Ollama API client
├── hw/                 Hardware detection
├── config/             Configuration
├── wifi/               WiFi management
├── preview/            File preview
└── fs/                 File manager

pkg/                    Public packages
├── protocol/           Shared types
└── sixel/              Image rendering

configs/                Default configs + themes
build/                  Alpine ISO + OpenRC
scripts/                Build scripts
docs/                   Specifications + phases
```

## Documentation

- [Specifications](docs/specifications/) — Component-level specs
- [Phase Plans](docs/phases/) — Implementation roadmap
- [Summary](docs/specifications/00-summary.md) — All specs overview

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go |
| TUI | Bubbletea + Lipgloss + Bubbles |
| LLM | Ollama (Gemma 4 E2B) |
| Base OS | Alpine Linux |
| Init | OpenRC |
| Config | TOML |
| Database | SQLite |

## License

MIT
