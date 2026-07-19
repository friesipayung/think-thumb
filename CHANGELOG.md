# CHANGELOG.md

All notable changes to Think-Thumb are documented here.

Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)

---

## [v0.1.0] — 2026-07-18

Initial release. Bootable AI-powered terminal workstation on Alpine Linux.

### Phase 0: Project Scaffolding
- Go monorepo structure (`cmd/`, `internal/`, `pkg/`)
- Makefile with build, test, lint, fmt, clean targets
- GoReleaser config (linux/amd64 + arm64)
- golangci-lint config
- GitHub Actions CI (disabled)
- AGENTS.md, README.md, DESIGN.md

### Phase 1: Hardware Detection & Config Generator
- **3-tier GPU detection**: PCI scan → driver sysfs → userspace tools
  - Tier 1: Always works (PCI vendor ID: NVIDIA/AMD/Intel)
  - Tier 2: Driver loaded (sysfs VRAM, driver name)
  - Tier 3: nvidia-smi, vulkaninfo, clinfo (optional)
- **CPU detection**: /proc/cpuinfo parser (model, cores, threads, flags, score)
- **RAM detection**: /proc/meminfo parser (total, available, swap)
- **Storage detection**: lsblk parser + /sys/block fallback
- **Network detection**: /sys/class/net scanner (WiFi via wireless dir)
- **Config generator**: Decision matrix (RAM+VRAM → model/quant/context)
  - Conservative fallback when detection tier < 3
  - Validation with warnings

### Phase 2: Ollama Client
- REST API client: Chat, Generate, ListModels, PullModel
- NDJSON streaming via channels
- Thinking mode parser (`<|channel|>analysis/final` markers)
- Daemon manager: Start, Stop, IsRunning, WaitReady
- Error types: OllamaError, ErrModelNotFound, ErrDaemonNotRunning

### Phase 3: TUI Shell
- Bubbletea App model with view switching
- Sidebar navigation (Agent, Files, Config, WiFi)
- Status bar (CPU, RAM, GPU, WiFi, model)
- Theme system: Catppuccin Mocha, Dracula
- Layout: sidebar (20ch) + main panel + status bar (1 line)
- Global keybindings: 1-4 views, Tab/Shift+Tab cycle, Ctrl+C quit

### Phase 4: AI Agent & Tool System
- **Agent Runner**: Streaming LLM → tool execution → LLM loop
  - Max 10 iterations per conversation turn
  - AgentEvent channel: TextDelta, ThinkingDelta, ToolCallStart/Result, Done, Error
  - System prompt with hardware context
- **Tool Registry**: Register, Get, List, Execute, Materialize (→ Ollama ToolDef)
- **Permission levels**: PermNone, PermRead, PermWrite, PermDestructive, PermExecute
- **6 built-in tools**:
  - `bash`: Shell command execution with timeout
  - `read`: File reader + directory lister with offset/limit
  - `write`: File writer with mkdir -p
  - `edit`: Find-and-replace in file
  - `glob`: filepath.Glob wrapper
  - `grep`: Regex search across files

### Phase 5: File Manager & Preview
- **FileTree**: Browsable file listing with cursor, selection, sort, filter
  - Navigation: CursorUp/Down/Top/Bottom, NavigateInto, NavigateParent
  - Sorting: SortName, SortSize, SortModTime, SortType (dirs first)
  - Selection: ToggleSelect, SelectedPaths (multi-select)
  - Filter: Case-insensitive name filter
  - Hidden: ToggleHidden (. prefix)
- **File type icons**: 📁🐍🔵🟡🦀📝📄📕🖼🎬📦⚙📋💻
- **FormatSize**: Human-readable bytes (B/KB/MB/GB)
- **Operations**: CopyFile, CopyPath (recursive), MovePath, DeletePath, RenamePath
- **ReadFile**: Line-based reader with offset/limit
- **Previewer**: Terminal capability detection (Kitty/Sixel/Chafa)
  - Text preview with line numbers
  - Markdown preview (glow fallback to plain text)
  - Image preview (chafa fallback to placeholder)
  - Hex preview for binary files
  - Archive listing

### Phase 6: WiFi Manager
- nmcli wrapper: Scan, Connect, ConnectOpen, Disconnect, Status, Forget, Stored, AutoConnect
- nmcli -t output parser (escaped colons for BSSID)
- Signal bars: ████/███░/██░░/█░░░/░░░░
- Security icons: 🔒WPA3 🔐WPA2 ⚠WEP 🔓Open ❓unknown
- Error mapping: User-friendly messages for nmcli errors

### Phase 7: Alpine ISO Builder
- **APK package**: think-thumb-0.1.0-r0.apk (2.1MB)
  - Builds thumbtui, thumbcli, thumbinstall
  - Installs to /usr/bin + /etc/think-thumb
- **ISO image**: think-thumb-x86_64.iso (1.3GB, bootable UEFI)
  - Alpine edge (linux-lts 6.18.38, linux-firmware)
  - 144 packages, 942MB rootfs
  - Squashfs (XZ compressed)
  - GRUB EFI bootloader
- **OpenRC services**: ollama.initd, think-thumb.initd
- **Overlay script**: genapkovl-thinkthumb.sh (user, auto-login, services)
- **Build environment**: Docker container with Go 1.26 + Alpine tools
- **Build scripts**: mkiso.sh (argument parsing, prereq checks)

### Phase 8: USB Installer TUI
- **Model registry**: 5 popular models with size/quant/speed rating
  - gemma4:e2b, gemma4:2b, llama3.2:1b, phi-4-mini, qwen3:1.7b
  - SpeedStars, FormatSizeMB, RecommendModel (by RAM)
- **Device detection**: lsblk parser + /sys/block fallback
- **Safety checks**: is_block_device, is_removable, not_system_disk, min_size
- **Actions**: FlashISO (dd), CreatePartitions (parted+mkfs), Verify
- **TUI installer**: Bubbletea wizard with 8 screens
  - Welcome → ISO Source → Device Select → Model Select → Config → Confirm → Progress → Done
  - Vim-style navigation (j/k/arrows), Enter/Esc/q
  - Checkbox toggle for config options
- **Non-interactive mode**: --noninteractive flag with CLI flags

### Phase 9: Documentation & Release
- INSTALL.md: USB creation guide (3 methods)
- USAGE.md: TUI user guide (agent, files, WiFi, config, keybindings)
- CONTRIBUTING.md: Development setup, architecture, testing, release process
- CHANGELOG.md: This file

### Known Limitations (v0.1.0)
- x86_64 only (no ARM support yet)
- UEFI boot only (no Legacy BIOS in ISO)
- NVIDIA/AMD GPU only (no Intel discrete GPU)
- Terminal must support sixel/kitty for image preview
- Single user mode (no multi-user)
- Ollama and NetworkManager not bundled in ISO (external deps)

### Dependencies
- Go 1.25+
- Alpine Linux (target OS)
- Ollama (LLM runtime)
- Bubbletea + Lipgloss + Bubbles (TUI framework)
- BurntSushi/toml (config parsing)

---

## [v0.0.1] — Development

Initial development phase. Internal only.

[v0.1.0]: https://github.com/friesipayung/think-thumb/releases/tag/v0.1.0
