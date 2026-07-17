# TUI Stack Research Report for AI-Powered Terminal Workstation

## 1. TUI Application Frameworks

### Go: Bubbletea + Lipgloss (⭐ 43.8k + 11.6k) — RECOMMENDED
- **Architecture**: Elm-architecture (Model-Update-View) TUI framework
- **Stars**: 43.8k (most popular TUI framework)
- **Ecosystem**: Lipgloss (styling), Bubbles (pre-built components), Glamour (markdown rendering)
- **Strengths**: Composability, massive community, Charm ecosystem, used by OpenCode/Crush
- **Image support**: Bubbletea can integrate sixel/kitty protocols via custom renderers
- **Used by**: Crush (OpenCode successor), Glow, Soft-serve, many CLI tools

### Python: Textual (⭐ 36.6k)
- **Architecture**: CSS-like styling system, widget-based, full app framework
- **Stars**: 36.6k
- **Strengths**: Richest widget set (DataTable, Tree, Input, etc.), web browser target too, async
- **Built-in widgets**: Panels, dialogs, modals, tabs, scrollable containers, file tree
- **Image support**: Built-in Image widget (sixel, kitty, iterm2 protocols)
- **Weakness**: Python runtime overhead, not as fast as Go/Rust for heavy rendering
- **Best for**: If Python is the primary language

### Rust: Ratatui (⭐ 21.7k)
- **Architecture**: Immediate-mode rendering (like Dear ImGui for terminal)
- **Stars**: 21.7k
- **Strengths**: Fastest rendering, zero-cost abstractions, great for performance-critical TUIs
- **Weakness**: More manual layout work, smaller widget ecosystem
- **Used by**: Yazi file manager

### Node.js: Blessed (⭐ 11k)
- **Status**: Largely unmaintained (last major update years ago)
- **Not recommended** for new projects

### ncurses (C)
- **Status**: Low-level foundation, still used but not recommended for new app development
- **Too primitive** for a unified IDE-like environment

---

## 2. Terminal Image/Video Preview

### Image Display Protocols (ranked by quality)

| Protocol | Quality | Terminal Support | Notes |
|----------|---------|-----------------|-------|
| **Sixel** | Excellent | foot, mlterm, xterm, WezTerm, mintty, Windows Terminal | Widest terminal compatibility, good quality |
| **Kitty Graphics** | Excellent | Kitty, WezTerm, Ghostty | Best quality, supports animations |
| **iTerm2** | Good | iTerm2, WezTerm, Ghostty | macOS-centric |
| **ueberzug/ueberzugpp** | Good | X11/Wayland (any terminal) | Overlay window, works everywhere on Linux |
| **chafa** | Good (ASCII/ANSI) | Any terminal | Braille/block/sixel fallback, universal |
| **timg** | Good | Any terminal (sixel/kitty/iterm2/unicode) | Multi-protocol, video support |

### Key Tools
- **ueberzugpp** (⭐ 1.3k): Drop-in X11/Wayland image overlay, supports sixel+kitty+iterm2. Works with yazi, lf, fzf, ranger
- **chafa** (⭐ 5k): Universal image-to-terminal renderer. Supports sixel, kitty, iterm2, and pure Unicode block art. Best fallback tool
- **timg**: Multi-protocol image/video viewer, supports animated GIFs, sixel, kitty, iterm2, unicode blocks

### For PDF Preview
- **poppler-utils** (pdftoppm) + image preview protocol — convert PDF pages to images, then display
- **mupdf** / **MuPDF** — can render to framebuffer or export images
- **marker** / **pandoc** — convert PDF to markdown/text for text-based preview
- **Best approach**: pdftoppm → sixel/kitty image display (first page thumbnail)

---

## 3. Terminal File Managers

### Yazi (⭐ 40.4k) — RECOMMENDED
- **Language**: Rust
- **Stars**: 40.4k (most popular modern file manager)
- **Features**: Async I/O, built-in image preview (sixel/kitty/ueberzug), Lua plugin system, VFS support
- **Preview**: Images, PDF (via pdftoppm), video thumbnails, syntax-highlighted code, archive contents
- **Integration**: Can be embedded/launched from TUI, DDS (data distribution service) for inter-process communication
- **Config**: Lua-based configuration, extremely customizable

### Other File Managers
- **ranger** (⭐ 15k): Python, classic, image preview via w3m/ueberzug, slower
- **lf** (⭐ 6.5k): Go, fast, sixel/kitty preview, simpler than yazi
- **nnn** (⭐ 19k): C, ultra-lightweight, plugin-based, minimal UI
- **vifm** (⭐ 2k): C, vi-keybindings, dual pane, ueberzug support
- **superfile** (⭐ 11k): Go, modern TUI, built with Bubbletea

---

## 4. AI Terminal Agents/IDEs

### Crush by Charm (⭐ 26.6k) — BEST REFERENCE
- **Language**: Go, built on Bubbletea + Lipgloss
- **Successor to**: OpenCode (archived, was also Bubbletea-based)
- **Architecture**: Full TUI with chat pane, file context, tool execution
- **Features**: MCP support, multi-provider (OpenAI, Anthropic, etc.), file editing, git integration, shell execution
- **What makes it good**: Beautiful TUI, streaming responses, context-aware, built-in tools
- **Key lesson**: Bubbletea is proven for building AI agent TUIs

### Aider (⭐ 47.5k)
- **Language**: Python
- **Approach**: Terminal chat that edits files directly, repo-map for context
- **Strengths**: Best file editing workflow, tree-sitter code understanding, benchmarks
- **Weakness**: Not a full TUI (chat-only interface), no panels/IDE feel
- **Key lesson**: Tree-sitter repo-map is powerful for code understanding

### Hermes Agent
- **Architecture**: CLI + gateway + plugins, skill-based system
- **Approach**: Tool orchestration, multi-session, cron jobs, voice
- **Key lesson**: Skill/plugin architecture enables extensibility

### Continue (VS Code extension) & Cody (Sourcegraph)
- **Not terminal-native** — IDE extensions, not relevant for TUI workstation

---

## 5. Recommended Stack

### Primary: Go (Bubbletea Ecosystem)

```
┌─────────────────────────────────────────────────┐
│  Unified TUI Shell (Bubbletea + Lipgloss)       │
│  ┌───────────┬─────────────────┬──────────────┐ │
│  │ File      │  AI Agent Chat  │  Preview     │ │
│  │ Manager   │  Panel          │  Pane        │ │
│  │ (Yazi or  │  (Crush-style)  │  (sixel/     │ │
│  │  custom)  │                 │   kitty)     │ │
│  └───────────┴─────────────────┴──────────────┘ │
│  ┌─────────────────────────────────────────────┐ │
│  │ Status Bar / Command Palette (fzf)          │ │
│  └─────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────┘
```

### Component Choices

| Component | Recommendation | Why |
|-----------|---------------|-----|
| **TUI Framework** | Bubbletea + Lipgloss + Bubbles | Proven for AI agent UIs (Crush), best ecosystem |
| **File Manager** | Yazi (embedded) or custom Bubbletea panel | Yazi has best preview support, can be launched/embedded |
| **Image Preview** | chafa + sixel/kitty protocol | chafa for universal fallback, native protocols for quality |
| **PDF Preview** | pdftoppm → sixel/kitty image | Convert first page to image, display in preview pane |
| **Video Preview** | ffmpeg thumbnail → image preview | Extract frame, display as image |
| **Text Preview** | bat / rich (for syntax highlighting) | Already proven, great terminal rendering |
| **Markdown** | Glamour (Go) | Charm ecosystem, beautiful terminal markdown |
| **AI Backend** | OpenAI/Anthropic/Ollama APIs | Same as Crush — multi-provider support |
| **Fuzzy Finder** | fzf | Universal, fast, preview support |
| **Terminal** | foot or WezTerm | Best sixel + kitty support |

### Why Go + Bubbletea Over Alternatives

1. **Crush/OpenCode proved it works** — Bubbletea is the only framework with a production AI agent TUI
2. **Single binary deployment** — Critical for a bootable USB (no Python/Node runtime)
3. **Performance** — Go compiles to native, fast rendering, low memory
4. **Charm ecosystem** — Lipgloss, Bubbles, Glamour, Wish (SSH), all battle-tested
5. **Image protocol integration** — Go has sixel/kitty libraries, can render inline
6. **Rust/Ratatui is second choice** — Yazi proves it works, but smaller widget ecosystem

### Terminal Emulator for USB

**WezTerm** or **foot** — both support sixel + kitty graphics protocol natively.
- WezTerm: More features, GPU-accelerated, Lua config, cross-platform
- foot: Lightweight, fast, native Wayland, perfect for embedded use

### Alternative: Python Textual Stack

If Python is preferred:
- Textual for TUI framework (richer widgets out of box)
- Textual has built-in Image widget with protocol detection
- Aider-style AI integration (Python native)
- **Downside**: Needs Python runtime on USB, slower startup

---

## 6. Implementation Architecture

```
bootable-usb/
├── /usr/bin/ai-workstation       # Main TUI binary (Go, Bubbletea)
├── /usr/bin/yazi                  # File manager
├── /usr/bin/chafa                 # Image preview fallback
├── /usr/bin/bat                   # Syntax-highlighted preview
├── /usr/bin/fzf                   # Fuzzy finder
├── /usr/bin/pdftoppm              # PDF→image conversion
├── /usr/bin/ffmpeg                # Video thumbnail extraction
├── /usr/bin/timg                  # Multi-protocol image viewer
├── /etc/ai-workstation/           # Config
│   ├── config.toml                # API keys, providers
│   └── themes/                    # Color themes
└── /usr/share/ai-workstation/
    └── prompts/                   # System prompts
```

### Key Integration Points
1. **File Manager ↔ Preview**: yazi sends file path → preview pane renders (image/text/pdf)
2. **File Manager ↔ AI Agent**: Select files → add to AI context
3. **AI Agent ↔ Shell**: Agent can execute commands, read/write files
4. **Preview ↔ AI Agent**: Agent can describe images, summarize PDFs

---

## Summary

**Build with Go + Bubbletea** (following Crush's architecture), use **Yazi** as the file manager component (or fork/embed its logic), **chafa + sixel/kitty** for image preview, **WezTerm** as the terminal emulator, and design the AI agent panel similar to Crush's streaming chat interface. This gives you a single-binary, performant, production-proven stack that works perfectly on a bootable USB.
