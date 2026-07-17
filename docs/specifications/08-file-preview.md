# Specification: File Preview & Rendering

> Component: `internal/preview/` + `pkg/sixel/`
> Phase: 5
> Multi-format file preview with image rendering in terminal

## Purpose

Render file previews in the TUI: text with syntax highlighting, images via sixel/kitty, PDF/video thumbnails.

## Preview Dispatcher

```go
type Previewer struct {
    termCaps  TermCapabilities
    maxWidth  int
    maxHeight int
}

type TermCapabilities struct {
    Sixel    bool
    Kitty    bool
    ITerm2   bool
    Chafa    bool    // fallback
    Width    int
    Height   int
}

func (p *Previewer) Render(path string) (string, error) {
    ext := strings.ToLower(filepath.Ext(path))
    switch {
    case isText(ext):
        return p.renderText(path)
    case isImage(ext):
        return p.renderImage(path)
    case ext == ".pdf":
        return p.renderPDF(path)
    case isVideo(ext):
        return p.renderVideo(path)
    case ext == ".md":
        return p.renderMarkdown(path)
    case isArchive(ext):
        return p.renderArchive(path)
    default:
        return p.renderHex(path)
    }
}
```

## Text Preview

```go
func (p *Previewer) renderText(path string) (string, error) {
    // 1. Detect language from extension
    // 2. Read file (max 500 lines)
    // 3. Syntax highlight via chroma
    // 4. Add line numbers
    // 5. Truncate to fit maxHeight
}
```

Uses `github.com/alecthomas/chroma` for syntax highlighting.

## Image Preview

```go
func (p *Previewer) renderImage(path string) (string, error) {
    // 1. Read image
    // 2. Resize to fit maxWidth × maxHeight (preserve aspect ratio)
    // 3. Choose protocol:
    switch {
    case p.termCaps.Kitty:
        return p.renderKitty(img)
    case p.termCaps.Sixel:
        return p.renderSixel(img)
    case p.termCaps.Chafa:
        return p.renderChafa(path)
    default:
        return "[image: no terminal graphics support]", nil
    }
}
```

### Sixel Rendering

```go
func (p *Previewer) renderSixel(img image.Image) (string, error) {
    // 1. Quantize to 256 colors
    // 2. Encode as sixel escape sequence
    // Return: ESC P q <sixel data> ESC \
}
```

### Kitty Graphics

```go
func (p *Previewer) renderKitty(img image.Image) (string, error) {
    // 1. Encode as PNG
    // 2. Base64 encode
    // 3. Return: ESC _ G a=T,f=100,t=d;<base64> ST
}
```

### Chafa Fallback

```go
func (p *Previewer) renderChafa(path string) (string, error) {
    // Run: chafa --size=<W>x<H> --format=sixels <path>
    // Capture stdout
    cmd := exec.Command("chafa", "--size", size, "--format", "sixels", path)
    return captureOutput(cmd)
}
```

## PDF Preview

```go
func (p *Previewer) renderPDF(path string) (string, error) {
    // 1. Run: pdftoppm -png -f 1 -l 1 -r 150 <path> /tmp/thumb
    // 2. Read generated PNG
    // 3. Render as image (sixel/kitty/chafa)
    // 4. Clean up temp file
}
```

## Video Preview

```go
func (p *Previewer) renderVideo(path string) (string, error) {
    // 1. Run: ffmpeg -y -ss 00:00:01 -i <path> -frames:v 1 /tmp/thumb.png
    // 2. Read generated PNG
    // 3. Render as image
    // 4. Also show: duration, resolution, codec (from ffprobe)
}
```

## Markdown Preview

```go
func (p *Previewer) renderMarkdown(path string) (string, error) {
    // Use glamour (Charm) for terminal markdown rendering
    // Style: dark theme, fits terminal width
    renderer, _ := glamour.NewTermRenderer(
        glamour.WithStylePath("dark"),
        glamour.WithWordWrap(p.maxWidth),
    )
    return renderer.Render(content)
}
```

## Terminal Capability Detection

```go
func DetectCapabilities() TermCapabilities {
    caps := TermCapabilities{}

    // Check environment variables
    if os.Getenv("KITTY_WINDOW_ID") != "" {
        caps.Kitty = true
    }
    if os.Getenv("TERM_PROGRAM") == "WezTerm" {
        caps.Sixel = true
        caps.Kitty = true
    }

    // Query terminal via DA1 (Device Attributes)
    // ESC [ c → response contains capabilities
    // Sixel: look for ;4 in response

    // Check chafa availability
    if _, err := exec.LookPath("chafa"); err == nil {
        caps.Chafa = true
    }

    return caps
}
```
