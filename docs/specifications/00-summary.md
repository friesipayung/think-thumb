# Think-Thumb Specifications — Summary

> Component-level specifications for Think-Thumb v0.1.0

## Architecture Overview

```
┌──────────────────────────────────────────────────────────────┐
│                    Think-Thumb Monorepo                       │
│                                                              │
│  cmd/               internal/                pkg/            │
│  ├─ thumbtui/       ├─ tui/                  ├─ protocol/    │
│  ├─ thumbcli/       │  ├─ app/               └─ sixel/       │
│  └─ thumbinstall    │  ├─ views/                              │
│                     │  │  ├─ agent/                           │
│                     │  │  ├─ files/                           │
│                     │  │  ├─ config/                          │
│                     │  │  ├─ wifi/                            │
│                     │  │  └─ login/                           │
│                     │  └─ components/                         │
│                     ├─ agent/                                 │
│                     │  ├─ tools/                              │
│                     │  └─ session/                            │
│                     ├─ ollama/                                │
│                     ├─ hw/                                    │
│                     ├─ config/                                │
│                     ├─ wifi/                                  │
│                     ├─ preview/                               │
│                     └─ fs/                                    │
│                                                              │
│  build/             scripts/               configs/          │
│  ├─ alpine/         ├─ mkiso.sh            ├─ default.toml   │
│  └─ openrc/         └─ build.sh            └─ themes/        │
└──────────────────────────────────────────────────────────────┘
```

## Component Specifications

| # | Component | Spec File | Phase | Effort |
|---|---|---|---|---|
| 1 | Hardware Detection | [01-hw-detection.md](01-hw-detection.md) | Phase 1 | 3-4d |
| 2 | Config Generator | [02-config-generator.md](02-config-generator.md) | Phase 1 | 2-3d |
| 3 | Ollama Client | [03-ollama-client.md](03-ollama-client.md) | Phase 2 | 4-5d |
| 4 | TUI Shell | [04-tui-shell.md](04-tui-shell.md) | Phase 3 | 5-6d |
| 5 | AI Agent | [05-ai-agent.md](05-ai-agent.md) | Phase 4 | 10-12d |
| 6 | Tool System | [06-tool-system.md](06-tool-system.md) | Phase 4 | included |
| 7 | File Manager | [07-file-manager.md](07-file-manager.md) | Phase 5 | 4-5d |
| 8 | File Preview & Rendering | [08-file-preview.md](08-file-preview.md) | Phase 5 | 3-4d |
| 9 | WiFi Manager | [09-wifi-manager.md](09-wifi-manager.md) | Phase 6 | 2-3d |
| 10 | Alpine ISO Builder | [10-alpine-iso.md](10-alpine-iso.md) | Phase 7 | 5-7d |
| 11 | USB Installer (TUI) | [11-usb-installer.md](11-usb-installer.md) | Phase 8 | 5-6d |

## Total Estimated Effort: ~51-66 days (solo developer)

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.22+ |
| TUI Framework | Bubbletea + Lipgloss + Bubbles |
| Markdown | Glamour |
| Syntax Highlight | Chroma |
| Image Rendering | Sixel/Kitty protocol + chafa fallback |
| LLM Runtime | Ollama (REST API on :11434) |
| Model | Gemma 4 E2B (QAT/Q4_K_M) |
| Base OS | Alpine Linux |
| Init System | OpenRC |
| Persistence | overlayfs + lbu |
| Package Format | Alpine APK |
| Bootloader | GRUB (UEFI) + syslinux (BIOS) |
| WiFi | NetworkManager (nmcli) |
| Database | SQLite (sessions, history) |
| Config Format | TOML |
| Build | Makefile + GoReleaser |
| CI | GitHub Actions |
