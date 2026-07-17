# Phase 5: File Manager & File Preview

> In-TUI file browser with preview pane. Support text, image, PDF, video.

## Goals

- Embedded file browser panel in main TUI
- Preview pane for multiple file types
- Sixel/kitty image rendering
- Integration with AI agent (add files to context)

## Tasks

### 5.1 File Manager View (`internal/tui/views/files/`)

- [ ] `model.go` — File tree model (directory listing, navigation)
- [ ] `tree.go` — Directory tree with expand/collapse
- [ ] `icons.go` — Nerd Font icons per file type
- [ ] `sorting.go` — Sort by name, size, date, type
- [ ] `filter.go` — Filter by extension, hidden files toggle
- [ ] `selection.go` — Multi-select for batch operations

### 5.2 File Operations

- [ ] `ops.go` — Copy, move, delete, rename (with confirmation)
- [ ] `clipboard.go` — Cut/copy/paste buffer
- [ ] `mkdir.go` — Create directory
- [ ] `permissions.go` — chmod/chown display

### 5.3 Keybindings (File Manager)

| Key | Action |
|---|---|
| `j/k` or `↑/↓` | Navigate |
| `Enter` | Open file / enter directory |
| `Backspace` | Go to parent |
| `Space` | Select/deselect |
| `y` | Copy selected |
| `x` | Cut selected |
| `p` | Paste |
| `d` | Delete (confirm) |
| `r` | Rename |
| `/` | Search/filter |
| `Tab` | Toggle preview pane |
| `a` | Add to AI agent context |

### 5.4 Preview Engine (`internal/preview/`)

- [ ] `previewer.go` — Dispatcher: detect type → route to handler
- [ ] `text.go` — Text preview with syntax highlighting (chroma/bat)
- [ ] `image.go` — Image preview via sixel/kitty protocol
- [ ] `pdf.go` — PDF preview: `pdftoppm` → image → sixel/kitty
- [ ] `video.go` — Video preview: `ffmpeg` thumbnail → image → sixel/kitty
- [ ] `markdown.go` — Markdown rendered via glamour
- [ ] `archive.go` — Archive listing via `atool -l` or `tar -tf`
- [ ] `binary.go` — Hex dump for unknown binary files

### 5.5 Image Rendering (`pkg/sixel/`)

- [ ] `detect.go` — Terminal capability detection:
  - Check `$TERM`, `$TERM_PROGRAM`, `$KITTY_WINDOW_ID`
  - Query terminal via DA1/DA2 escape sequences
  - Detect: sixel, kitty graphics, iterm2, fallback to chafa

- [ ] `sixel.go` — Sixel encoder (raw escape sequence generation)
- [ ] `kitty.go` — Kitty graphics protocol encoder
- [ ] `chafa.go` — Chafa subprocess wrapper (fallback)
- [ ] `render.go` — Unified `RenderImage(path, width, height) string`

### 5.6 Terminal Protocols

**Sixel** (widest support):
```
ESC P q <width> <height> <sixel data> ESC \
```

**Kitty Graphics** (best quality):
```
ESC _ G a=T,f=100,t=d;<base64> ST
```

**Fallback**: chafa --format=sixels /path/to/image

### 5.7 AI Agent Integration

- [ ] From file manager, press `a` to add file to agent context
- [ ] Agent can call `preview` tool to show files
- [ ] Agent can describe images (multimodal Gemma 4 vision)

## Preview Type Matrix

| Type | Extension | Tool | Output |
|---|---|---|---|
| Text/Code | .py .go .js .rs .c .h .toml .yaml .json .md .txt | chroma syntax highlight | Terminal text |
| Image | .png .jpg .gif .webp .svg | sixel/kitty/chafa | Inline image |
| PDF | .pdf | pdftoppm → image | First page preview |
| Video | .mp4 .mkv .avi .webm | ffmpeg -ss 00:00:01 -frames:v 1 | Thumbnail image |
| Markdown | .md | glamour | Rendered markdown |
| Archive | .tar .zip .gz .7z | atool -l | File listing |
| Binary | other | xxd | Hex dump |

## Preview Pane Layout

```
┌─ Files ──────────────────────────────────────────┐
│ 📁 /home/thumb/projects                         │
│                                                  │
│ 📁 ..          │  Preview: photo.jpg              │
│ 📁 src/        │  ┌────────────────────────────┐ │
│ 📄 main.py     │  │                            │ │
│ 📄 go.mod      │  │    [Image rendered via     │ │
│ 🖼 photo.jpg ◀─│──│     sixel protocol]        │ │
│ 📄 report.pdf  │  │                            │ │
│ 🎬 demo.mp4    │  │                            │ │
│                │  └────────────────────────────┘ │
│ 12 files, 3 dirs │ Size: 2.4 MB | Modified: today│
└──────────────────────────────────────────────────┘
```

## Acceptance Criteria

- File tree navigable with keyboard
- Preview pane shows syntax-highlighted code
- Image preview works via sixel or chafa fallback
- PDF first page renders as image
- Video thumbnail displays
- Files can be added to AI agent context
- All file operations work with confirmation

## Dependencies

- Phase 3 (TUI shell)
- Phase 4 (agent integration)

## Estimated Effort

~6-8 days
