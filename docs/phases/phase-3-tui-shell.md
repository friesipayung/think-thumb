# Phase 3: TUI Shell (Bubbletea)

> Main application shell: layout, navigation, view routing, status bar.

## Goals

- Multi-panel TUI layout using Bubbletea + Lipgloss
- View router (Agent, Files, Config, WiFi)
- Responsive layout (resize handling)
- Status bar with hardware/network info
- Login screen
- Keyboard-driven navigation

## Tasks

### 3.1 App Model (`internal/tui/app/`)

- [ ] `app.go` — Root model: state machine, view routing, global keybindings
- [ ] `router.go` — View enum + switch logic
- [ ] `layout.go` — Panel layout (sidebar + main + status bar) via Lipgloss
- [ ] `resize.go` — WindowSizeMsg propagation to all sub-models

### 3.2 View Models

Each view implements `tea.Model`:

- [ ] `login/model.go` — Login screen (username + password inputs, PAM auth)
- [ ] `agent/model.go` — AI agent chat panel (placeholder for Phase 4)
- [ ] `files/model.go` — File browser panel (placeholder for Phase 5)
- [ ] `config/model.go` — Config viewer/editor (model, quant, context)
- [ ] `wifi/model.go` — WiFi setup dialog (placeholder for Phase 6)

### 3.3 Shared Components (`internal/tui/components/`)

- [ ] `sidebar.go` — Navigation sidebar with icons
- [ ] `statusbar.go` — CPU, RAM, GPU, WiFi, model info
- [ ] `input.go` — Styled text input (for chat, slash commands)
- [ ] `dialog.go` — Modal dialog (confirm, alert, form)
- [ ] `spinner.go` — Loading indicator
- [ ] `help.go` — Keybinding help overlay

### 3.4 Keybindings

| Key | Action |
|---|---|
| `Tab` / `Shift+Tab` | Cycle views (Agent → Files → Config → WiFi) |
| `1-4` | Jump to view directly |
| `Ctrl+C` | Quit |
| `?` | Toggle help |
| `/` | Focus command input |
| `Esc` | Close dialog / back |

### 3.5 Lipgloss Layout

```
┌────────────────────────────────────────────────┐
│ ┌──────┐ ┌────────────────────────────────────┐│
│ │Side  │ │          Main Panel                 ││
│ │bar   │ │                                    ││
│ │      │ │                                    ││
│ │🤖    │ │                                    ││
│ │📁    │ │                                    ││
│ │⚙     │ │                                    ││
│ │📶    │ │                                    ││
│ └──────┘ └────────────────────────────────────┘│
│ ┌────────────────────────────────────────────┐ │
│ │ Status: CPU 45% | RAM 6/8GB | WiFi: ✓     │ │
│ └────────────────────────────────────────────┘ │
└────────────────────────────────────────────────┘
```

- Sidebar: fixed 20 chars width
- Main: fills remaining space
- Status bar: full width, 1 line

### 3.6 Theme System

- [ ] `theme.go` — Color palette struct (Catppuccin, Dracula, Gruvbox, Nord)
- [ ] `colors.go` — Named colors: Primary, Secondary, Accent, Error, Success, Muted
- [ ] Configurable via `configs/themes/*.toml`

## Acceptance Criteria

- TUI launches, shows login screen
- After login, shows multi-panel layout with sidebar
- Tab switches between views
- Status bar shows hardware info (reads from /tmp/hw-specs.json)
- Responsive on terminal resize
- Clean exit on Ctrl+C

## Dependencies

- Phase 0 (scaffolding)
- Phase 1 (hw-detect for status bar data)

## Estimated Effort

~5-6 days
