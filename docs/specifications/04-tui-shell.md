# Specification: TUI Shell

> Component: `internal/tui/`
> Phase: 3
> Main application shell with multi-panel layout

## Purpose

Provide the unified terminal UI shell that hosts all views (Agent, Files, Config, WiFi).

## App Model

```go
type App struct {
    state    ViewState
    width    int
    height   int
    sidebar  SidebarModel
    status   StatusModel
    login    LoginModel
    agent    AgentModel
    files    FilesModel
    config   ConfigModel
    wifi     WifiModel
    help     HelpModel
    theme    Theme
    ready    bool
}

type ViewState int
const (
    ViewLogin ViewState = iota
    ViewAgent
    ViewFiles
    ViewConfig
    ViewWifi
)
```

## View Interface

Every view implements `tea.Model`:

```go
type View interface {
    tea.Model
    Title() string
    Icon() string
    Resize(width, height int)
}
```

## Layout System

```
┌─────────────────────────────────────────────────┐
│ ┌──────┐ ┌─────────────────────────────────────┐│
│ │      │ │          Main Panel                  ││
│ │ Side │ │     (active view fills this)         ││
│ │ bar  │ │                                      ││
│ │ 20ch │ │                                      ││
│ │      │ │                                      ││
│ │      │ │                                      ││
│ └──────┘ └─────────────────────────────────────┘│
│ ┌──────────────────────────────────────────────┐ │
│ │ Status Bar (1 line, full width)              │ │
│ └──────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────┘
```

Lipgloss layout:

```go
func (a App) View() string {
    sidebar := a.sidebar.View()
    main := a.currentView().View()
    status := a.status.View()

    body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
    return lipgloss.JoinVertical(lipgloss.Left, body, status)
}
```

## Sidebar Model

```go
type SidebarModel struct {
    items    []SidebarItem
    active   int
    width    int
    height   int
}

type SidebarItem struct {
    Icon  string  // nerd font icon
    Label string
    View  ViewState
}
```

Renders:

```
  🤖 Agent
  📁 Files
  ⚙ Config
  📶 WiFi
```

Active item highlighted with accent color.

## Status Bar Model

```go
type StatusModel struct {
    cpu    float64   // percentage
    ram    RamInfo
    gpu    string    // model name or "none"
    wifi   string    // SSID or "disconnected"
    model  string    // active LLM model name
    theme  string
}
```

Renders:

```
 CPU 45% │ RAM 6.2/16GB │ GTX1060 │ WiFi: MyNetwork │ gemma4:e2b │ catppuccin
```

## Login Model

```go
type LoginModel struct {
    username  textinput.Model
    password  textinput.Model
    focus     int   // 0=username, 1=password
    err       error
    hwSpec    *hw.Spec
    config    *config.Config
}
```

Auth flow:
1. Display login form
2. On submit → validate via PAM (`/etc/shadow` check) or simple password file
3. On success → transition to ViewAgent
4. On fail → show error, retry

## Global Keybindings

```go
var GlobalKeys = map[string]ViewState{
    "1": ViewAgent,
    "2": ViewFiles,
    "3": ViewConfig,
    "4": ViewWifi,
}

// Always active
var QuitKeys = []string{"ctrl+c"}
var HelpKey = "?"
var TabKey = "tab"        // cycle forward
var ShiftTabKey = "shift+tab"  // cycle backward
```

## Theme System

```go
type Theme struct {
    Name      string
    Primary   lipgloss.Color
    Secondary lipgloss.Color
    Accent    lipgloss.Color
    Error     lipgloss.Color
    Success   lipgloss.Color
    Warning   lipgloss.Color
    Muted     lipgloss.Color
    BG        lipgloss.Color
    FG        lipgloss.Color
    Border    lipgloss.Color
}
```

Built-in themes: Catppuccin Mocha, Dracula, Gruvbox Dark, Nord.
