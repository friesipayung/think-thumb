# Think-Thumb

> Bootable AI-powered terminal workstation on Alpine Linux.

[![Version](https://img.shields.io/badge/version-v0.1.0-blue)](https://github.com/friesipayung/think-thumb/releases/tag/v0.1.0)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25+-00ADD8?logo=go)](https://golang.org)

> **⚠️ Not actively maintained.** Feel free to [fork](https://github.com/friesipayung/think-thumb/fork) and build your own version. See [CONTRIBUTING.md](CONTRIBUTING.md) for ideas.

Think-Thumb turns any USB drive into a portable AI workstation. Boot from USB, get a full TUI environment with local LLM inference via Ollama — no cloud, no accounts, no tracking.

## Features

- **TUI Shell** — Terminal interface built with Bubbletea
- **Local LLM** — Ollama inference with Gemma 4 E2B model
- **AI Agent** — Chat with tool execution (bash, read, write, edit, glob, grep)
- **File Manager** — Browse, preview, and manage files
- **WiFi Manager** — Connect to WiFi networks via nmcli
- **Hardware Detection** — Auto-configure based on CPU/RAM/GPU
- **Persistence** — USB persistence partition survives reboots
- **Portable** — Boot on any x86_64 machine from USB

## Quick Start

### Download

Get the latest release from [GitHub Releases](https://github.com/friesipayung/think-thumb/releases):

- `think-thumb-x86_64.iso` — Bootable ISO image
- `thumbinstall` — USB installer tool

### Create USB Drive

```bash
# Option 1: Direct flash
sudo dd if=think-thumb-x86_64.iso of=/dev/sdX bs=4M status=progress

# Option 2: Interactive installer (recommended)
chmod +x thumbinstall
sudo ./thumbinstall
```

### Boot

1. Insert USB drive into target machine
2. Enable USB boot in BIOS/UEFI settings
3. Boot from USB
4. Think-Thumb TUI starts automatically

## Documentation

| Document | Description |
|---|---|
| [INSTALL.md](INSTALL.md) | How to create USB drive |
| [USAGE.md](USAGE.md) | TUI user guide, keybindings, slash commands |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Development setup, architecture, testing |
| [CHANGELOG.md](CHANGELOG.md) | Version history, features, known limitations |
| [DESIGN.md](DESIGN.md) | Architecture decisions, data flow |
| [AGENTS.md](AGENTS.md) | Agent guidance for this codebase |

### Specifications

| Spec | Component |
|---|---|
| [01-hw-detection.md](docs/specifications/01-hw-detection.md) | Hardware detection (3-tier) |
| [02-config-generator.md](docs/specifications/02-config-generator.md) | Auto-config from HW specs |
| [03-ollama-client.md](docs/specifications/03-ollama-client.md) | Ollama REST API client |
| [04-tui-shell.md](docs/specifications/04-tui-shell.md) | TUI shell (Bubbletea) |
| [05-ai-agent.md](docs/specifications/05-ai-agent.md) | AI agent with tool execution |
| [06-tool-system.md](docs/specifications/06-tool-system.md) | Tool registry + built-in tools |
| [07-file-manager.md](docs/specifications/07-file-manager.md) | File manager view |
| [08-file-preview.md](docs/specifications/08-file-preview.md) | File preview + rendering |
| [09-wifi-manager.md](docs/specifications/09-wifi-manager.md) | WiFi management |
| [10-alpine-iso.md](docs/specifications/10-alpine-iso.md) | Alpine ISO builder |
| [11-usb-installer.md](docs/specifications/11-usb-installer.md) | USB installer TUI |

## Build from Source

### Prerequisites

- Go 1.25+
- Linux (development), Alpine Linux (target)
- Docker (for ISO builds)

### Build

```bash
git clone https://github.com/friesipayung/think-thumb.git
cd think-thumb
make build
```

### Test

```bash
make test
```

### Build ISO

```bash
docker build -t think-thumb-builder -f Dockerfile.builder .
docker run --rm --privileged -v $(pwd):/build think-thumb-builder scripts/mkiso.sh
```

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
| Build | Makefile + GoReleaser |

## Hardware Requirements

**Minimum:**
- x86_64 CPU (Intel/AMD)
- 2 GB RAM
- 8 GB USB drive
- UEFI boot support

**Recommended:**
- 4+ core CPU
- 4 GB RAM
- USB 3.0 drive (16+ GB)
- NVIDIA/AMD GPU (accelerates inference)

## License

MIT — See [LICENSE](LICENSE) for details.

## Acknowledgments

- [Ollama](https://ollama.ai) — LLM runtime
- [Bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Alpine Linux](https://alpinelinux.org) — Minimal Linux distro
- [Gemma](https://ai.google.dev/gemma) — Google's open model
