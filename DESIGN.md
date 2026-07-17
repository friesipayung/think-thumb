# Think-Thumb — Design Document

> High-level architectural decisions and rationale for Think-Thumb v0.1.0.

## Vision

A bootable USB stick that turns any computer into an AI workstation. No installation, no accounts, no cloud dependency. Plug in, boot up, start talking to a local LLM.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Think-Thumb                           │
│                                                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────────────────┐  │
│  │  TUI     │  │  CLI     │  │  USB Installer       │  │
│  │ (thumbtui)│  │(thumbcli)│  │ (thumbinstall)       │  │
│  └────┬─────┘  └────┬─────┘  └──────────┬───────────┘  │
│       │              │                    │              │
│  ┌────┴──────────────┴────────────────────┴───────────┐ │
│  │                  internal/                          │ │
│  │  ┌──────┐ ┌───────┐ ┌──────┐ ┌────┐ ┌──────┐      │ │
│  │  │agent │ │ollama │ │  hw  │ │wifi│ │config│      │ │
│  │  └──┬───┘ └───┬───┘ └──┬───┘ └─┬──┘ └──┬───┘      │ │
│  │     │         │        │       │       │           │ │
│  │  ┌──┴───┐ ┌───┴────┐ ┌┴─────┐ ┌┴─────┐           │ │
│  │  │tools │ │session │ │preview│ │  fs  │           │ │
│  │  └──────┘ └────────┘ └──────┘ └──────┘           │ │
│  └───────────────────────────────────────────────────┘ │
│                                                         │
│  ┌────────────────────────────────────────────────────┐ │
│  │                    pkg/                             │ │
│  │  ┌──────────┐  ┌──────────┐                        │ │
│  │  │ protocol │  │  sixel   │                        │ │
│  │  └──────────┘  └──────────┘                        │ │
│  └────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
         │                │                │
    ┌────┴────┐    ┌──────┴──────┐   ┌────┴────┐
    │ Ollama  │    │  Alpine OS  │   │  USB    │
    │ :11434  │    │  (OpenRC)   │   │ Storage │
    └─────────┘    └─────────────┘   └─────────┘
```

## Key Design Decisions

### 1. Go Monorepo

**Decision**: Single repository, single go.mod, three binaries.

**Rationale**: Solo developer, shared internal packages (hw detection used by thumbtui AND thumbcli), simplified dependency management. Go's `internal/` enforces package boundaries at compile time.

### 2. Bubbletea TUI Framework

**Decision**: Charmbracelet stack (Bubbletea + Lipgloss + Bubbles).

**Rationale**: Elm architecture (Model-Update-View) maps cleanly to terminal UIs. Mature ecosystem, good documentation, active development. Supports complex layouts (split panes, tables, forms). Glamour for markdown rendering.

### 3. Ollama as LLM Runtime

**Decision**: Use Ollama's REST API rather than loading models directly.

**Rationale**: Ollama handles model management, quantization, GPU offloading, and memory management. REST API is simple (single `:11434` port). Supports Gemma 4 E2B out of the box. Avoids embedding GGML/llama.cpp directly (massive CGO dependency).

### 4. 3-Tier Hardware Detection

**Decision**: Detect hardware in 3 tiers — kernel-only → driver sysfs → userspace tools.

**Rationale**: Alpine live ISO may not have proprietary drivers or detection tools installed. Tier 1 (PCI scan) always works. Higher tiers provide more detail but gracefully degrade. Never blocks boot. Config generator adapts to detection confidence.

### 5. Alpine Linux Base

**Decision**: Custom Alpine ISO with Think-Thumb pre-installed.

**Rationale**: Minimal footprint (~100MB base), fast boot, musl libc for static binaries. OpenRC init is simple. `apk` package manager. overlayfs for persistence. Runs entirely in RAM after boot (fast).

### 6. USB Persistence via OverlayFS

**Decision**: Separate persistence partition with overlayfs upper directory.

**Rationale**: Live ISO is read-only (squashfs). OverlayFS upper on USB partition captures changes. Survives reboots. Model partition is separate so models persist independently.

### 7. TOML Configuration

**Decision**: TOML for all configuration files.

**Rationale**: Human-readable, supports comments (unlike JSON), well-defined spec (unlike YAML edge cases). BurntSushi/toml is the standard Go library. Maps cleanly to nested Go structs.

### 8. No CGO

**Decision**: `CGO_ENABLED=0` for all builds.

**Rationale**: Alpine uses musl libc, not glibc. Static binaries avoid libc dependency issues. SQLite driver can use pure-Go implementation (modernc.org/sqlite). Sixel rendering done via escape codes, not C libraries.

## Component Interaction

### Boot Sequence

```
1. BIOS/UEFI → GRUB → Linux kernel → initramfs
2. OpenRC starts
3. Mount squashfs (read-only root)
4. Mount overlayfs (persistence upper on USB)
5. Start NetworkManager
6. Start Ollama service
7. Run hw-detect (if no config exists)
8. Run config-gen (auto-configure model settings)
9. Auto-login as 'thumb' user on tty1
10. Start thumbtui
```

### Agent Tool Execution

```
User Input → TUI → Agent Session
                      ↓
                  Ollama Chat API
                      ↓
                  LLM Response (may include tool_call)
                      ↓
                  Tool Registry → Execute Tool → Result
                      ↓
                  Ollama Chat API (with tool result)
                      ↓
                  Final Response → TUI → User
```

### Hardware Detection Flow

```
Detect()
  ├── DetectCPU()       → /proc/cpuinfo (Tier 1)
  ├── DetectRAM()       → /proc/meminfo (Tier 1)
  ├── DetectGPU()
  │   ├── Tier 1: PCI scan /sys/bus/pci
  │   ├── Tier 2: Driver sysfs /sys/class/drm
  │   └── Tier 3: nvidia-smi, vulkaninfo, clinfo
  ├── DetectStorage()   → lsblk (Tier 1)
  └── DetectNetwork()   → /sys/class/net (Tier 1)

→ Config Generator uses Spec + Warnings
→ Conservative config if tier < 3
→ Warnings logged for user
```

## Data Flow

### Model Selection

```
HW Spec (RAM, VRAM, GPU)
  → Config Generator
  → Model recommendation (name, quant)
  → Ollama pulls model
  → Model stored on USB models partition
```

### Session Persistence

```
Conversation messages
  → Session Manager
  → SQLite database (on persistence partition)
  → Survives reboot
```

## Security Considerations

- No network services exposed by default (Ollama on 127.0.0.1 only)
- No telemetry or phone-home
- All inference is local
- Default user is unprivileged (uid 1000)
- USB installer validates device before writing (safety checks)
- No Secure Boot support (can be disabled in BIOS)

## Constraints

- **RAM**: Minimum 2 GB (model + OS + TUI)
- **Storage**: Minimum 8 GB USB (boot + persistence + small model)
- **Architecture**: x86_64 primary, aarch64 future
- **Network**: Required for initial model download; offline after
- **GPU**: Optional. CPU inference works. GPU (via Ollama) accelerates.
