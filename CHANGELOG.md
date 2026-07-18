# CHANGELOG.md

## v0.1.0 (2026-07-18)

Initial release.

### Features

**Core TUI**
- Bubbletea-based terminal interface
- Sidebar navigation (Agent, Files, Config, WiFi)
- Theme system (Catppuccin Mocha, Dracula)
- Status bar (CPU, RAM, GPU, WiFi, model)

**AI Agent**
- Ollama REST API client with streaming
- Tool execution: bash, read, write, edit, glob, grep
- Thinking mode with collapsible display
- Session persistence (SQLite)
- Slash commands

**Hardware Detection**
- 3-tier detection: kernel → driver sysfs → userspace tools
- CPU, RAM, GPU, Storage, Network
- Auto-configuration based on hardware

**File Manager**
- Directory browsing with tree view
- File preview (text, markdown, images, PDF, video)
- Syntax highlighting
- Multi-select operations

**WiFi Manager**
- Network scanning via nmcli
- Connect/disconnect/forget
- Signal strength display
- Stored connections

**USB Installer**
- Interactive TUI wizard
- Device detection with safety checks
- Model selection with recommendations
- Partition layout configuration

**Alpine ISO**
- Custom Alpine Linux ISO
- GRUB bootloader (UEFI)
- OpenRC services (Ollama + Think-Thumb)
- Persistence partition

### Supported Hardware

- **CPU**: x86_64 (Intel/AMD)
- **RAM**: 2 GB minimum, 4 GB recommended
- **GPU**: NVIDIA (nouveau/proprietary), AMD (mesa)
- **Network**: WiFi (NetworkManager), Ethernet

### Known Limitations

- x86_64 only (no ARM)
- No Intel discrete GPU support
- UEFI boot only (no Legacy BIOS in ISO)
- Terminal must support sixel/kitty for image preview
- Single user mode

### Dependencies

- Go 1.24+
- Alpine Linux (target)
- Ollama (LLM runtime)
- Bubbletea + Lipgloss + Bubbles (TUI)

---

## v0.0.1 (Development)

Initial development release.
