# AGENTS.md

> Guidance for AI coding agents working on the Think-Thumb codebase.

## Project Overview

Think-Thumb is a bootable AI-powered terminal workstation built on Alpine Linux. It runs a TUI (Bubbletea) that integrates with Ollama for local LLM inference. The project is a Go monorepo.

## Repository Layout

```
cmd/                    Entry points (thin main.go, no business logic)
├── thumbtui/           Main TUI application
├── thumbcli/           CLI utilities (hw-detect, config-gen)
└── thumbinstall/       USB installer (TUI-based)

internal/               Private packages (Go-enforced, not importable externally)
├── tui/                Bubbletea models, views, components
├── agent/              AI agent: tools, session management
├── ollama/             Ollama REST API client
├── hw/                 Hardware detection (3-tier: kernel/driver/userspace)
├── config/             TOML configuration management
├── wifi/               WiFi via nmcli
├── preview/            File preview + rendering
└── fs/                 File manager operations

pkg/                    Public/reusable packages
├── protocol/           Shared types (Message, ToolDef, ToolResult)
└── sixel/              Image rendering (sixel/kitty/chafa)

configs/                Default config files + themes
scripts/                Build scripts (mkiso.sh)
build/                  Alpine overlay + OpenRC service files
test/                   Integration/E2E tests
docs/                   Specifications + phase plans
```

## Key Rules

1. **cmd/ is thin** — only wiring/flags, real logic in internal/
2. **internal/ is private** — never import from external modules
3. **pkg/ is reusable** — only genuinely cross-cutting types go here
4. **Single go.mod** at root — no nested modules
5. **No CGO** by default — Alpine compatibility requires static binaries
6. **Alpine-first** — target OS is Alpine Linux with OpenRC

## Build Commands

```bash
make build          # Build all 3 binaries to bin/
make test           # Run tests with race detection + coverage
make lint           # Run golangci-lint
make fmt            # Format with gofmt + goimports
make clean          # Remove bin/
make build-alpine   # Cross-compile static Linux binaries
```

## Conventions

- **Go 1.22+** idioms: errors.Is/As, context propagation, table-driven tests
- **Test files** next to source: `foo.go` → `foo_test.go`
- **Package doc** as doc.go or package comment in first file
- **Error handling**: wrap errors with `fmt.Errorf("context: %w", err)`
- **Config**: TOML via BurntSushi/toml, defaults in `configs/default.toml`
- **TUI**: Bubbletea models follow Elm architecture (Model-Update-View)

## Documentation

- `docs/specifications/` — Component-level specs (source of truth for behavior)
- `docs/phases/` — Implementation phases with task checklists
- `docs/specifications/00-summary.md` — Entry point, lists all specs

## Specifications Index

| Spec | Component |
|---|---|
| 01-hw-detection.md | Hardware detection (3-tier: kernel/driver/userspace tools) |
| 02-config-generator.md | Auto-generate config from HW specs |
| 03-ollama-client.md | Ollama REST API client |
| 04-tui-shell.md | Main TUI shell (Bubbletea) |
| 05-ai-agent.md | AI agent with tool execution |
| 06-tool-system.md | Tool registry + built-in tools |
| 07-file-manager.md | File manager view |
| 08-file-preview.md | File preview + rendering |
| 09-wifi-manager.md | WiFi management via nmcli |
| 10-alpine-iso.md | Custom Alpine ISO builder |
| 11-usb-installer.md | USB installer TUI |

## Phase Order

0. Scaffolding ← current
1. HW Detection + Config Generator
2. Ollama Client
3. TUI Shell
4. AI Agent + Tools
5. File Manager + Preview
6. WiFi Manager
7. Alpine ISO
8. USB Installer
9. Integration

## Testing Strategy

- **Unit tests**: table-driven, mock /proc and /sys for HW detection
- **Integration tests**: `test/integration/` — test against real Ollama if available
- **TUI tests**: Bubbletea teatest package for component testing
- **CI**: GitHub Actions — lint + test + build on every push to main

## Release Process

Use `.github/RELEASE_TEMPLATE.md` as the base for every GitHub release.

```bash
# 1. Update CHANGELOG.md with new version entries

# 2. Commit and tag
git add -A && git commit -m "release: vX.Y.Z"
git tag vX.Y.Z
git push origin main && git push origin vX.Y.Z

# 3. Create release from template
gh release create vX.Y.Z \
  --title "vX.Y.Z — Short Title" \
  --notes-file /tmp/release-notes.md   # fill from RELEASE_TEMPLATE.md
```

**Template usage:**
1. Copy `.github/RELEASE_TEMPLATE.md` → `/tmp/release-notes.md`
2. Replace `$VERSION` with actual version
3. Fill in Highlights, Changes (Added/Changed/Fixed/Removed)
4. Keep Hardware Requirements and Known Limitations sections
5. Remove Migration Notes section if not applicable
6. Attach ISO and APK files if available: `gh release upload vX.Y.Z dist/think-thumb-x86_64.iso`
