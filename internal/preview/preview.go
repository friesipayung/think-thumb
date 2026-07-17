package preview

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// TermCapabilities describes terminal graphics support.
type TermCapabilities struct {
	Sixel  bool
	Kitty  bool
	ITerm2 bool
	Chafa  bool
	Width  int
	Height int
}

// Previewer renders file previews.
type Previewer struct {
	caps      TermCapabilities
	maxWidth  int
	maxHeight int
}

// NewPreviewer creates a previewer with the given capabilities and size.
func NewPreviewer(caps TermCapabilities, width, height int) *Previewer {
	return &Previewer{caps: caps, maxWidth: width, maxHeight: height}
}

// Render renders a preview of the file at path.
func (p *Previewer) Render(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))

	switch {
	case isText(ext):
		return p.renderText(path)
	case ext == ".md":
		return p.renderMarkdown(path)
	case isImage(ext):
		return p.renderImage(path)
	case ext == ".pdf":
		return p.renderPDF(path)
	case isVideo(ext):
		return p.renderVideo(path)
	case isArchive(ext):
		return p.renderArchive(path)
	default:
		// Check if binary
		if isBinary(path) {
			return p.renderHex(path)
		}
		return p.renderText(path)
	}
}

// renderText renders a text file with optional syntax highlighting.
func (p *Previewer) renderText(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		if lineNum > p.maxHeight {
			lines = append(lines, fmt.Sprintf("... (%d more lines)", countLines(path)-p.maxHeight))
			break
		}
		lines = append(lines, fmt.Sprintf("%3d │ %s", lineNum, scanner.Text()))
	}

	return strings.Join(lines, "\n"), nil
}

// renderMarkdown renders markdown using glamour if available.
func (p *Previewer) renderMarkdown(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	// Try glamour
	if _, err := exec.LookPath("glow"); err == nil {
		cmd := exec.Command("glow", "-s", "dark", "-w", fmt.Sprintf("%d", p.maxWidth), path)
		out, err := cmd.Output()
		if err == nil {
			return string(out), nil
		}
	}

	// Fallback: plain text with line numbers
	lines := strings.Split(string(data), "\n")
	if len(lines) > p.maxHeight {
		lines = lines[:p.maxHeight]
	}

	var result []string
	for i, line := range lines {
		result = append(result, fmt.Sprintf("%3d │ %s", i+1, line))
	}
	return strings.Join(result, "\n"), nil
}

// renderImage renders an image using the best available protocol.
func (p *Previewer) renderImage(path string) (string, error) {
	switch {
	case p.caps.Kitty:
		return fmt.Sprintf("[kitty image: %s]", filepath.Base(path)), nil
	case p.caps.Sixel:
		return fmt.Sprintf("[sixel image: %s]", filepath.Base(path)), nil
	case p.caps.Chafa:
		cmd := exec.Command("chafa", "--size", fmt.Sprintf("%dx%d", p.maxWidth, p.maxHeight), path)
		out, err := cmd.Output()
		if err == nil {
			return string(out), nil
		}
		return fmt.Sprintf("[image: %s — chafa error: %v]", filepath.Base(path), err), nil
	default:
		return fmt.Sprintf("[image: %s — no terminal graphics support]", filepath.Base(path)), nil
	}
}

// renderPDF renders first page of PDF as image.
func (p *Previewer) renderPDF(path string) (string, error) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return fmt.Sprintf("[pdf: %s — pdftoppm not available]", filepath.Base(path)), nil
	}

	tmpFile := filepath.Join(os.TempDir(), "thumb-pdf-preview.png")
	defer os.Remove(tmpFile)

	cmd := exec.Command("pdftoppm", "-png", "-f", "1", "-l", "1", "-r", "150", "-singlefile", path, filepath.Join(os.TempDir(), "thumb-pdf-preview"))
	if err := cmd.Run(); err != nil {
		return fmt.Sprintf("[pdf: %s — render error: %v]", filepath.Base(path), err), nil
	}

	return p.renderImage(tmpFile)
}

// renderVideo renders a video thumbnail.
func (p *Previewer) renderVideo(path string) (string, error) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Sprintf("[video: %s — ffmpeg not available]", filepath.Base(path)), nil
	}

	tmpFile := filepath.Join(os.TempDir(), "thumb-video-preview.png")
	defer os.Remove(tmpFile)

	cmd := exec.Command("ffmpeg", "-y", "-ss", "00:00:01", "-i", path, "-frames:v", "1", "-vf", fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease", p.maxWidth*8, p.maxHeight*16), tmpFile)
	if err := cmd.Run(); err != nil {
		return fmt.Sprintf("[video: %s — thumbnail error: %v]", filepath.Base(path), err), nil
	}

	return p.renderImage(tmpFile)
}

// renderArchive lists archive contents.
func (p *Previewer) renderArchive(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".zip":
		return runCmd("unzip", "-l", path)
	case ".tar", ".gz", ".tgz":
		return runCmd("tar", "-tf", path)
	case ".xz":
		return runCmd("xz", "-l", path)
	default:
		return fmt.Sprintf("[archive: %s]", filepath.Base(path)), nil
	}
}

// renderHex renders a hex dump of a binary file.
func (p *Previewer) renderHex(path string) (string, error) {
	return runCmd("xxd", "-l", fmt.Sprintf("%d", p.maxHeight*16), path)
}

// DetectCapabilities detects terminal graphics capabilities.
func DetectCapabilities() TermCapabilities {
	caps := TermCapabilities{}

	if os.Getenv("KITTY_WINDOW_ID") != "" {
		caps.Kitty = true
	}
	if os.Getenv("TERM_PROGRAM") == "WezTerm" {
		caps.Sixel = true
		caps.Kitty = true
	}
	if _, err := exec.LookPath("chafa"); err == nil {
		caps.Chafa = true
	}

	return caps
}

// CanPreview returns true if the file type is previewable.
func CanPreview(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return isText(ext) || isImage(ext) || ext == ".md" || ext == ".pdf" || isVideo(ext) || isArchive(ext)
}

// FileTypeInfo returns a human-readable file type description.
func FileTypeInfo(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case isText(ext):
		return "Text"
	case ext == ".md":
		return "Markdown"
	case isImage(ext):
		return "Image"
	case ext == ".pdf":
		return "PDF"
	case isVideo(ext):
		return "Video"
	case isArchive(ext):
		return "Archive"
	default:
		return "File"
	}
}

func isText(ext string) bool {
	textExts := map[string]bool{
		".go": true, ".py": true, ".js": true, ".ts": true, ".rs": true,
		".c": true, ".cpp": true, ".h": true, ".hpp": true, ".java": true,
		".rb": true, ".php": true, ".sh": true, ".bash": true, ".zsh": true,
		".toml": true, ".yaml": true, ".yml": true, ".json": true, ".xml": true,
		".html": true, ".css": true, ".scss": true, ".sql": true,
		".txt": true, ".log": true, ".cfg": true, ".conf": true, ".ini": true,
		".env": true, ".gitignore": true, ".dockerfile": true, ".makefile": true,
		".vim": true, ".lua": true, ".r": true, ".swift": true, ".kt": true,
		".zig": true, ".nim": true, ".ex": true, ".exs": true, ".erl": true,
	}
	return textExts[ext]
}

func isImage(ext string) bool {
	imgExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
		".webp": true, ".bmp": true, ".tiff": true, ".svg": true,
	}
	return imgExts[ext]
}

func isVideo(ext string) bool {
	vidExts := map[string]bool{
		".mp4": true, ".mkv": true, ".avi": true, ".mov": true,
		".webm": true, ".flv": true, ".wmv": true,
	}
	return vidExts[ext]
}

func isArchive(ext string) bool {
	archExts := map[string]bool{
		".zip": true, ".tar": true, ".gz": true, ".tgz": true,
		".xz": true, ".7z": true, ".bz2": true, ".rar": true,
	}
	return archExts[ext]
}

func isBinary(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return true
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	for i := 0; i < n; i++ {
		if buf[i] == 0 {
			return true
		}
	}
	return false
}

func runCmd(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s: %w", string(out), err)
	}
	return string(out), nil
}

func countLines(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	count := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		count++
	}
	return count
}
