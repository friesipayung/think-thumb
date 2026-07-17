# Specification: File Manager

> Component: `internal/tui/views/files/` + `internal/fs/`
> Phase: 5
> In-TUI file browser with tree view and preview pane

## Purpose

Browse, navigate, and manage files within the TUI. Integrate with preview pane and AI agent.

## Data Model

```go
type FileEntry struct {
    Name     string
    Path     string
    IsDir    bool
    Size     int64
    Mode     os.FileMode
    ModTime  time.Time
    MimeType string
}

type FileTree struct {
    Root     string
    Entries  []FileEntry
    Cursor   int
    Selected map[string]bool  // multi-select
    Filter   string
    SortBy   SortField
    ShowHidden bool
}

type SortField int
const (
    SortName SortField = iota
    SortSize
    SortModTime
    SortType
)
```

## View Layout

```
┌─ Files: /home/thumb ─────────────────────────────────────┐
│ 📁 ..           │  Preview: main.py                       │
│ 📁 Documents    │  ────────────────────────────────       │
│ 📁 Pictures     │  import os                              │
│ 📄 main.py ◀──  │  import sys                             │
│ 📄 config.toml  │                                         │
│ 🖼 photo.jpg    │  def main():                            │
│ 📄 report.pdf   │      for f in os.listdir('.'):          │
│ 🎬 demo.mp4     │          print(f)                       │
│                  │                                         │
│ 8 items │ 2 dirs │ Type: Python │ Size: 1.2KB │ Modified  │
└───────────────────────────────────────────────────────────┘
```

Width split: file list 50% | preview 50% (toggleable)

## Keybindings

| Key | Action | Description |
|---|---|---|
| `j`/`↓` | cursor down | |
| `k`/`↑` | cursor up | |
| `l`/`Enter` | open | enter dir or open file |
| `h`/`Backspace` | parent | go to parent directory |
| `Space` | select | toggle selection |
| `gg` | top | jump to first item |
| `G` | bottom | jump to last item |
| `/` | search | filter by name |
| `.` | hidden | toggle hidden files |
| `s` | sort | cycle sort mode |
| `y` | copy | copy selected to clipboard |
| `x` | cut | cut selected to clipboard |
| `p` | paste | paste from clipboard |
| `d` | delete | delete selected (confirm) |
| `r` | rename | rename item |
| `a` | agent | add to AI agent context |
| `Tab` | preview | toggle preview pane |
| `q` | back | return to agent view |

## File Type Icons (Nerd Fonts)

```go
var Icons = map[string]string{
    ".py":     "🐍", ".go":     "🔵", ".js":     "🟡",
    ".rs":     "🦀", ".md":     "📝", ".txt":    "📄",
    ".pdf":    "📕", ".jpg":    "🖼", ".png":    "🖼",
    ".mp4":    "🎬", ".zip":    "📦", ".tar":    "📦",
    ".toml":   "⚙", ".yaml":   "⚙", ".json":   "📋",
    "dir":     "📁", "link":    "🔗",
}
```

## Preview Integration

On cursor move, send file path to preview engine:

```go
func (m FilesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    case cursorMoveMsg:
        m.preview = preview.Render(m.currentFile(), m.previewWidth, m.previewHeight)
}
```

## Agent Integration

Press `a` on selected files → inject into agent context:

```go
type AddToContextMsg struct {
    Paths []string
}
```

Agent receives as: `The user has selected the following files for context: [paths]`
