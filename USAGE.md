# USAGE.md — Think-Thumb User Guide

## Getting Started

After booting from USB, Think-Thumb TUI starts automatically.

### First Boot

1. System detects hardware (CPU, RAM, GPU)
2. Auto-configures optimal model settings
3. Starts Ollama LLM server
4. Launches TUI shell

### Main Interface

```
┌─────────────────────────────────────────────┐
│ 🤖 Agent  │  Chat with AI assistant         │
│ 📁 Files  │  Browse and manage files        │
│ ⚙ Config │  System settings                │
│ 📶 WiFi   │  Network connections            │
├─────────────────────────────────────────────┤
│ CPU 45% │ RAM 6.2/16GB │ WiFi: MyNetwork   │
└─────────────────────────────────────────────┘
```

### Navigation

| Key | Action |
|---|---|
| `1`-`4` | Switch view (Agent, Files, Config, WiFi) |
| `Tab` / `Shift+Tab` | Cycle views |
| `?` | Help |
| `Ctrl+C` | Quit |

## Agent View

Chat with your AI assistant. The agent can:
- Answer questions
- Execute shell commands
- Read/write files
- Search code
- Edit files with diffs

### Slash Commands

| Command | Description |
|---|---|
| `/help` | Show available commands |
| `/clear` | Clear conversation |
| `/model` | Switch model |
| `/thinking` | Toggle thinking mode |
| `/context` | Show context info |
| `/save` | Save conversation |
| `/load` | Load conversation |
| `/export` | Export to file |

### Tool Execution

The agent can use tools to interact with the system:

- **bash** — Execute shell commands
- **read** — Read file contents
- **write** — Write files
- **edit** — Edit files (find/replace)
- **glob** — Find files by pattern
- **grep** — Search file contents

### Thinking Mode

When enabled, shows the model's reasoning process:

```
┌─ 💭 Thinking ─────────────────────┐
│ Let me analyze this code...        │
│ The function has a potential...    │
└────────────────────────────────────┘

Here's my analysis of your code...
```

## File Manager

Browse and manage files with preview pane.

### Keybindings

| Key | Action |
|---|---|
| `j`/`k` or `↓`/`↑` | Navigate |
| `Enter` / `l` | Open file/directory |
| `Backspace` / `h` | Parent directory |
| `Space` | Select/deselect |
| `gg` / `G` | Jump to top/bottom |
| `/` | Search/filter |
| `.` | Toggle hidden files |
| `s` | Cycle sort mode |
| `Tab` | Toggle preview pane |
| `q` | Back to agent |

### File Preview

Supported formats:
- **Text** — Syntax highlighting (Go, Python, JS, etc.)
- **Markdown** — Rendered with Glamour
- **Images** — Sixel/Kitty/Chafa terminal graphics
- **PDF** — First page thumbnail
- **Video** — Thumbnail + metadata
- **Archive** — Contents listing

## WiFi Manager

Connect to WiFi networks.

### Scanning

1. Open WiFi view (`4` or `📶`)
2. Networks auto-scan
3. Signal strength shown as bars (████/███░/██░░/█░░░)

### Connecting

1. Select network with `j`/`k`
2. Press `Enter`
3. Enter password if required
4. Connection status updates

## Configuration

System settings and preferences.

### Options

- **Model** — Switch AI model
- **Theme** — Color scheme (Catppuccin, Dracula)
- **Images** — Enable/disable terminal graphics
- **Persistence** — Manage saved data

## Offline Mode

Think-Thumb works offline after initial setup:
- Model stored on USB
- No internet required for inference
- WiFi needed only for model download/updates

## Performance Tips

- **RAM** — Close unused views to free memory
- **Speed** — Smaller models (E2B) are faster
- **Storage** — Clean old sessions periodically
- **GPU** — NVIDIA/AMD GPU accelerates inference
