# Think-Thumb — Specification Document

> Bootable Linux USB that detects hardware, auto-configures Gemma 4 E2B LLM, and presents a unified AI-powered TUI workstation.

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [Core Requirements](#2-core-requirements)
3. [System Architecture](#3-system-architecture)
4. [Approaches](#4-approaches)
5. [Recommended Approach](#5-recommended-approach)
6. [Component Design](#6-component-design)
7. [Hardware Detection & LLM Config](#7-hardware-detection--llm-config)
8. [TUI Specification](#8-tui-specification)
9. [USB Layout](#9-usb-layout)
10. [Boot Flow](#10-boot-flow)
11. [Open Questions](#11-open-questions)

---

## 1. Project Overview

**Think-Thumb** is a bootable USB drive containing a minimal Linux environment that:
- Boots directly into a terminal/TUI-only interface
- Detects machine hardware specs on boot
- Auto-configures Gemma 4 E2B (local LLM with thinking + multimodal)
- Provides an AI agent workspace comparable to OpenCode / Hermes Agent
- Includes file management, file preview, and WiFi setup — all in TUI

**Target users**: Developers, sysadmins, researchers who want a portable AI workstation on a USB stick.

---

## 2. Core Requirements

| # | Requirement | Priority |
|---|---|---|
| R1 | Boot into TUI-only (no GUI/DE) | Must |
| R2 | Auto-detect hardware (CPU, RAM, GPU/VRAM, storage) | Must |
| R3 | Auto-configure Gemma 4 E2B based on detected specs | Must |
| R4 | Enable thinking mode + multimodal (vision) for LLM | Must |
| R5 | Login screen on boot (local user auth) | Must |
| R6 | AI agent as default shell/session | Must |
| R7 | WiFi setup via `/wifi` slash command in TUI | Must |
| R8 | File manager accessible from TUI | Must |
| R9 | File preview: PDF, image, text, video in TUI | Must |
| R10 | Persistence for user data, model cache, configs | Should |
| R11 | Works on UEFI + Legacy BIOS | Should |
| R12 | Minimum USB size: 16 GB | Should |

---

## 3. System Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    USB Flash Drive                       │
│                                                         │
│  ┌──────────┐  ┌───────────┐  ┌───────────────────────┐│
│  │ Boot     │  │ Root FS    │  │ Data Partition        ││
│  │ (EFI+    │  │ (squashfs  │  │ (ext4, persistent)    ││
│  │  BIOS)   │  │  + overlay)│  │                       ││
│  │ ~50MB    │  │ ~500MB     │  │ /home/  (user data)   ││
│  │          │  │            │  │ /opt/models/ (GGUF)   ││
│  │          │  │            │  │ /opt/ollama/ (cache)   ││
│  └──────────┘  └───────────┘  └───────────────────────┘│
└─────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────┐
│                   Runtime Stack                          │
│                                                         │
│  ┌─────────────────────────────────────────────────┐    │
│  │  think-thumb TUI (Bubbletea / Textual)          │    │
│  │  ┌───────────┬───────────────┬───────────────┐  │    │
│  │  │ AI Agent  │ File Manager  │ Preview Pane  │  │    │
│  │  │ (Ollama   │ (Yazi/custom) │ (sixel/kitty  │  │    │
│  │  │  + Gemma) │               │  /chafa)      │  │    │
│  │  └───────────┴───────────────┴───────────────┘  │    │
│  │  [Status Bar] [Command Palette] [WiFi /wifi]    │    │
│  └─────────────────────────────────────────────────┘    │
│                         │                               │
│  ┌─────────────────────────────────────────────────┐    │
│  │  Ollama Server (background daemon)              │    │
│  │  └─ Gemma 4 E2B (QAT or Q4_K_M, thinking+vis)  │    │
│  └─────────────────────────────────────────────────┘    │
│                         │                               │
│  ┌─────────────────────────────────────────────────┐    │
│  │  Linux Kernel + Init (OpenRC / systemd)         │    │
│  │  └─ hw-detect → ollama-config → TUI launch      │    │
│  └─────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────┘
```

---

## 4. Approaches

### Approach A: Alpine Linux + Go/Bubbletea (Custom TUI)

| Aspect | Detail |
|---|---|
| **Base** | Alpine Linux (standard ISO, ~240 MB) |
| **Init** | OpenRC (fast boot, simple) |
| **TUI** | Custom Go binary using Bubbletea + Lipgloss |
| **AI Agent** | Custom, following Crush/OpenCode architecture |
| **File Manager** | Custom panel or embedded Yazi |
| **Preview** | chafa + sixel/kitty protocol |
| **LLM Runtime** | Ollama (compiled for musl or glibc compat layer) |
| **Persistence** | overlayfs via Alpine `lbu` |

**Pros:**
- Smallest footprint (~240 MB base), max space for models
- Fastest boot (~5-8s on USB 3.0)
- Single TUI binary (Go compiles to static binary)
- Proven architecture (Crush/OpenCode did this)
- Full control over UX

**Cons:**
- musl libc — need musl-compatible Ollama build (may need to compile)
- Custom TUI = more development effort
- No Python/Node runtime available by default (if needed)

**Effort**: ~4-6 weeks (experienced Go developer)

---

### Approach B: Debian Minimal + Python/Textual (TUI)

| Aspect | Detail |
|---|---|
| **Base** | Debian Minimal (via live-build, ~400-650 MB) |
| **Init** | systemd |
| **TUI** | Python Textual framework |
| **AI Agent** | Custom Textual app + Ollama Python SDK |
| **File Manager** | Yazi (external) or Textual file browser widget |
| **Preview** | Textual built-in Image widget + chafa |
| **LLM Runtime** | Ollama (official install script works) |
| **Persistence** | overlayfs (standard Debian Live persistence) |

**Pros:**
- glibc — everything works out of the box (Ollama, PyTorch, etc.)
- Python Textual has richest widget set (built-in Image, DataTable, Tree, etc.)
- Easier development for Python developers
- `live-build` is gold standard for custom ISO creation
- Best hardware detection (firmware-nonfree available)

**Cons:**
- Larger base ISO (~400-650 MB)
- Python runtime adds overhead
- Slower boot than Alpine
- Python dependency management on live USB is tricky

**Effort**: ~3-5 weeks (experienced Python developer)

---

### Approach C: Arch Linux + Rust/Ratatui + Yazi (Modular)

| Aspect | Detail |
|---|---|
| **Base** | Arch Linux (via archiso, ~800 MB) |
| **Init** | systemd |
| **TUI** | Ratatui (Rust) + Yazi as embedded file manager |
| **AI Agent** | Custom Rust binary or shell wrapper around Ollama CLI |
| **File Manager** | Yazi (native, same ecosystem) |
| **Preview** | Yazi built-in (sixel/kitty/ueberzug) |
| **LLM Runtime** | Ollama (AUR package) |
| **Persistence** | overlayfs (manual archiso setup) |

**Pros:**
- Fastest runtime (Rust compiled)
- Yazi is already the best file manager — can fork/embed
- AUR has every package available
- Cutting-edge kernel (best hardware support)

**Cons:**
- Largest base ISO (~800 MB)
- archiso customization is more manual
- Rust development is slower for UI work
- Rolling release = potential instability on USB

**Effort**: ~5-8 weeks (Rust developer)

---

### Approach D: Debian Minimal + Shell Wrapper (Hybrid, MVP)

| Aspect | Detail |
|---|---|
| **Base** | Debian Minimal (via live-build) |
| **Init** | systemd |
| **TUI** | **No custom TUI** — uses existing tools stitched together |
| **AI Agent** | Ollama CLI + shell wrapper (`ollama run`) |
| **File Manager** | Yazi (standalone) |
| **Preview** | chafa + yazi preview |
| **LLM Runtime** | Ollama (official) |
| **Persistence** | overlayfs |

**Pros:**
- **Fastest to build** (~1-2 weeks)
- No custom code to maintain
- All battle-tested tools
- Easy to iterate

**Cons:**
- No unified TUI experience (disjointed tools)
- AI agent is basic (just `ollama run`, no slash commands)
- Login is plain getty, no custom flow
- Harder to add features later

**Effort**: ~1-2 weeks

---

## 5. Recommended Approach

### Primary: Approach A (Alpine + Go/Bubbletea)

**Reasoning:**
1. Smallest footprint — leaves max USB space for models (critical on 16 GB USB)
2. Fastest boot — users want instant-on experience
3. Single Go binary — zero runtime dependencies, easy to update
4. Crush/OpenCode proved Bubbletea works for AI agent TUI
5. Full control over UX = best end result

### MVP Path: Approach D → Approach A

Start with **Approach D** for a working prototype in 1-2 weeks, then build **Approach A** as the polished version. This lets you test the hardware detection + LLM config logic on real machines before investing in custom TUI.

---

## 6. Component Design

### 6.1 TUI Layout

```
┌─ Think-Thumb ──────────────────────────────────────────┐
│                                                         │
│  ┌─ Sidebar ─┐ ┌─ Main Panel ────────────────────────┐ │
│  │           │ │                                      │ │
│  │ 🤖 Agent  │ │  > Hello! I'm Think-Thumb AI.       │ │
│  │ 📁 Files  │ │    How can I help?                   │ │
│  │ ⚙ Config  │ │                                      │ │
│  │ 📶 WiFi   │ │  > /file main.py                     │ │
│  │           │ │  [Preview: main.py - Python]         │ │
│  │           │ │   1│ import os                        │ │
│  │           │ │   2│ def main():                      │ │
│  │           │ │   3│     print("hello")               │ │
│  │           │ │                                      │ │
│  └───────────┘ └──────────────────────────────────────┘ │
│                                                         │
│  ┌─ Input ────────────────────────────────────────────┐ │
│  │ > Type message or /command...                      │ │
│  └────────────────────────────────────────────────────┘ │
│                                                         │
│  [CPU: 45%] [RAM: 6.2/8GB] [GPU: GTX1060 6GB] [WiFi: ✓]│
└─────────────────────────────────────────────────────────┘
```

### 6.2 Slash Commands

| Command | Action |
|---|---|
| `/wifi` | Open WiFi setup dialog (scan, select, connect) |
| `/file <path>` | Open file manager or navigate to path |
| `/preview <path>` | Preview file in side pane |
| `/config` | Show/modify LLM config (model, quant, ctx) |
| `/info` | Show detected hardware specs |
| `/logout` | Logout and return to login screen |
| `/help` | Show all commands |
| `/theme` | Switch TUI color theme |
| `/model` | Switch between available models |

### 6.3 AI Agent Features

The AI agent (default session) supports:
- **Chat**: Natural language conversation with Gemma 4 E2B
- **Thinking**: Visible reasoning chain (toggle on/off)
- **Vision**: Send images for analysis (drag-drop path or `/preview` → ask)
- **Code**: Syntax-highlighted code blocks in responses
- **File ops**: Agent can read/write files (with user confirmation)
- **Shell**: Agent can execute commands (sandboxed, with confirmation)
- **Context**: Agent aware of current directory, selected files

---

## 7. Hardware Detection & LLM Config

### 7.1 Detection Script (`hw-detect`)

Runs once at boot, outputs JSON to `/tmp/hw-specs.json`:

```json
{
  "cpu": {
    "model": "Intel i7-8750H",
    "cores": 6,
    "threads": 12,
    "arch": "x86_64",
    "flags": ["avx2", "fma", "sse4_2"],
    "score": "medium"
  },
  "ram": {
    "total_gb": 16.0,
    "available_gb": 14.2
  },
  "gpu": {
    "detected": true,
    "vendor": "nvidia",
    "model": "GTX 1060",
    "vram_gb": 6.0,
    "driver": "nouveau",
    "cuda": false,
    "vulkan": true
  },
  "storage": {
    "usb_size_gb": 32.0,
    "usb_free_gb": 24.5
  },
  "network": {
    "wifi_adapters": ["wlan0"],
    "ethernet": ["eth0"]
  }
}
```

### 7.2 LLM Config Matrix

| RAM | GPU VRAM | Model | Quant | GPU Layers | Context | Est. Speed |
|---|---|---|---|---|---|---|
| < 6 GB | any | gemma4:e2b-it-qat | QAT (4.3GB) | 0 | 2048 | ~5 tok/s |
| 6-8 GB | any | gemma4:e2b-it-qat | QAT (4.3GB) | 0 | 4096 | ~5 tok/s |
| 8-10 GB | < 4 GB | gemma4:e2b | Q4_K_M (7.2GB) | 0 | 8192 | ~8 tok/s |
| 8-10 GB | ≥ 4 GB | gemma4:e2b | Q4_K_M (7.2GB) | all | 8192 | ~25 tok/s |
| 10-12 GB | any | gemma4:e2b | Q4_K_M (7.2GB) | all | 32768 | ~25 tok/s |
| 12-16 GB | any | gemma4:e4b | QAT (6.1GB) | all | 32768 | ~20 tok/s |
| 16+ GB | any | gemma4:12b | Q4_K_M (7.6GB) | all | 32768 | ~15 tok/s |

### 7.3 Config File Output

Generated at `/etc/think-thumb/model.conf`:

```ini
[model]
name = gemma4:e2b
quantization = Q4_K_M
context_length = 8192
gpu_layers = all
thinking = true
multimodal = true

[ollama]
host = 127.0.0.1
port = 11434
num_parallel = 1
flash_attention = true

[sampling]
temperature = 1.0
top_p = 0.95
top_k = 64
```

---

## 8. TUI Specification

### 8.1 Login Screen

```
    ╔═══════════════════════════════╗
    ║      🧠 Think-Thumb          ║
    ║   AI Workstation on a USB     ║
    ╠═══════════════════════════════╣
    ║                               ║
    ║   Username: [____________]    ║
    ║   Password: [____________]    ║
    ║                               ║
    ║   [ Login ]                   ║
    ║                               ║
    ║   Hardware: i7/16GB/GTX1060   ║
    ║   Model:    Gemma 4 E2B Q4   ║
    ╚═══════════════════════════════╝
```

- Default user: `thumb` (password set on first boot or pre-configured)
- Shows detected hardware summary below login
- Auto-login option for trusted environments (flag in config)

### 8.2 WiFi Setup (`/wifi`)

```
    ┌─ WiFi Setup ─────────────────────┐
    │                                    │
    │  Available Networks:               │
    │  ▸ MyNetwork     ████░ WPA2       │
    │    CoffeeShop    ██░░░ Open       │
    │    Neighbor_5G   █████ WPA3       │
    │                                    │
    │  [Connect] [Refresh] [Disconnect] │
    │                                    │
    │  Status: Connected to MyNetwork   │
    │  IP: 192.168.1.42                 │
    └────────────────────────────────────┘
```

Implementation: `nmcli` (NetworkManager CLI) backend.

### 8.3 File Manager

Two modes:
1. **Embedded panel** in main TUI (simple tree + preview)
2. **Full-screen Yazi** launch (press `F2` or `/file`)

```
    ┌─ Files: /home/thumb/projects ──────────────────┐
    │                                                  │
    │  📁 ..                  │  Preview: main.py      │
    │  📁 src/                │  ─────────────────      │
    │  📄 main.py     1.2 KB  │  import os              │
    │  📄 config.toml  0.3 KB │  import sys             │
    │  🖼 photo.jpg   2.4 MB  │                         │
    │  📄 report.pdf  856 KB  │  def main():            │
    │  🎬 demo.mp4   12.1 MB │      print("hello")     │
    │                          │                         │
    │  [Enter=Open] [Space=Select] [Tab=Preview]       │
    └──────────────────────────────────────────────────┘
```

### 8.4 File Preview

| Format | Tool | Protocol |
|---|---|---|
| **Text/Code** | `bat` (syntax highlight) | Direct terminal output |
| **Image** | `chafa` or native sixel/kitty | Sixel/Kitty/Unicode blocks |
| **PDF** | `pdftoppm` → first page image → chafa | Sixel/Kitty |
| **Video** | `ffmpeg` thumbnail → image → chafa | Sixel/Kitty |
| **Markdown** | `glow` or `glamour` | Terminal markdown render |
| **Archive** | `atool -l` or `tar -tf` | Text listing |

Terminal detection:
- If sixel capable → use sixel (best quality)
- If kitty protocol → use kitty graphics
- Fallback → chafa unicode blocks (works everywhere)

---

## 9. USB Layout

```
/dev/sdX (USB Drive, 16+ GB)
├── /dev/sdX1  EFI System Partition   FAT32   50 MB    (GRUB/syslinux EFI)
├── /dev/sdX2  Boot                   FAT32   300 MB   (kernel, initramfs, squashfs)
├── /dev/sdX3  Persistence            ext4    4 GB     (overlayfs upper, user home)
└── /dev/sdX4  Models                 ext4    rest     (Gemma GGUF, ollama data)
```

### Size Budget (16 GB USB)

| Component | Size |
|---|---|
| Boot partitions | ~350 MB |
| Alpine rootfs (squashfs) | ~250 MB |
| Ollama + tools | ~200 MB |
| TUI binary | ~30 MB |
| Preview tools (chafa, bat, etc.) | ~20 MB |
| Persistence (home, configs) | ~2 GB |
| **Gemma 4 E2B QAT** | **~4.3 GB** |
| **Remaining free** | **~8.8 GB** |

---

## 10. Boot Flow

```
Power On
  │
  ├─ UEFI/BIOS → GRUB/syslinux
  │
  ├─ Linux kernel boot
  │   └─ Load initramfs
  │       └─ Mount squashfs (rootfs)
  │       └─ Mount persistence partition
  │       └─ overlayfs merge (squashfs + persistence)
  │
  ├─ Init (OpenRC)
  │   ├─ 1. hw-detect → /tmp/hw-specs.json
  │   ├─ 2. think-thumb-config
  │   │       ├─ Read hw-specs.json
  │   │       ├─ Select model + quant
  │   │       ├─ Generate /etc/think-thumb/model.conf
  │   │       └─ Check if model exists on USB
  │   │           ├─ Yes → proceed
  │   │           └─ No → download prompt or offline notice
  │   ├─ 3. Start Ollama daemon (background)
  │   ├─ 4. Start NetworkManager
  │   └─ 5. Launch TUI on tty1
  │
  ├─ Login Screen (TUI)
  │   └─ Authenticate (PAM)
  │
  └─ AI Agent Session (default)
      └─ Connect to Ollama → Ready
```

---

## 11. Open Questions

| # | Question | Options | Impact |
|---|---|---|---|
| Q1 | First boot: download model or pre-bundle on USB? | Pre-bundle (offline ready) vs Download (smaller USB, needs internet) | USB size, first-boot UX |
| Q2 | Auth system: simple password file or full PAM? | PAM (standard) vs custom (simpler) | Security, complexity |
| Q3 | GPU driver strategy on live USB? | Include proprietary drivers (nvidia) vs OSS only (nouveau/mesa) | ISO size, GPU perf |
| Q4 | Update mechanism for TUI/model? | Manual (re-flash USB) vs OTA (download updates) | Complexity, internet dependency |
| Q5 | Multi-model support? | Single model (Gemma only) vs multiple (Gemma + Qwen + etc.) | Storage, config complexity |
| Q6 | Custom terminal emulator or use system default? | WezTerm (best protocol support) vs foot (lighter) vs default VT | Image preview quality |

---

## References

- [Research: Linux Live Distros](research-linux-live-distros.md)
- [Research: Gemma 4 E2B](research-gemma4-e2b.md)
- [Research: TUI Stack](research-tui-stack.md)
