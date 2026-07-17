package preview

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCanPreview(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"main.go", true},
		{"readme.md", true},
		{"photo.jpg", true},
		{"doc.pdf", true},
		{"movie.mp4", true},
		{"archive.zip", true},
		{"data.xyz", false},
	}
	for _, tt := range tests {
		got := CanPreview(tt.path)
		if got != tt.want {
			t.Errorf("CanPreview(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestFileTypeInfo(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"main.go", "Text"},
		{"readme.md", "Markdown"},
		{"photo.jpg", "Image"},
		{"doc.pdf", "PDF"},
		{"movie.mp4", "Video"},
		{"archive.zip", "Archive"},
		{"data.xyz", "File"},
	}
	for _, tt := range tests {
		got := FileTypeInfo(tt.path)
		if got != tt.want {
			t.Errorf("FileTypeInfo(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestRenderText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	os.WriteFile(path, []byte("line 1\nline 2\nline 3\n"), 0o644)

	p := NewPreviewer(TermCapabilities{}, 80, 20)
	result, err := p.Render(path)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	if result == "" {
		t.Fatal("Render() returned empty")
	}
	if !contains(result, "line 1") {
		t.Error("should contain 'line 1'")
	}
	if !contains(result, "1 │") {
		t.Error("should have line numbers")
	}
}

func TestRenderMarkdownFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.md")
	os.WriteFile(path, []byte("# Hello\n\nWorld\n"), 0o644)

	p := NewPreviewer(TermCapabilities{}, 80, 20)
	result, err := p.Render(path)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	if !contains(result, "# Hello") {
		t.Error("should contain markdown content")
	}
}

func TestRenderImageNoSupport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "photo.jpg")
	os.WriteFile(path, []byte("fake"), 0o644)

	p := NewPreviewer(TermCapabilities{}, 80, 20)
	result, err := p.Render(path)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	if !contains(result, "no terminal graphics support") {
		t.Errorf("should indicate no support: %q", result)
	}
}

func TestRenderImageWithChafa(t *testing.T) {
	if _, err := os.Stat("/usr/bin/chafa"); os.IsNotExist(err) {
		t.Skip("chafa not installed")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "photo.jpg")
	os.WriteFile(path, []byte("fake"), 0o644)

	p := NewPreviewer(TermCapabilities{Chafa: true}, 40, 10)
	result, err := p.Render(path)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	if result == "" {
		t.Error("Render() returned empty")
	}
}

func TestRenderHex(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "binary.bin")
	os.WriteFile(path, []byte{0x00, 0x01, 0x02, 0xff}, 0o644)

	p := NewPreviewer(TermCapabilities{}, 80, 20)
	result, err := p.Render(path)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}

	if result == "" {
		t.Error("Render() returned empty for binary")
	}
}

func TestDetectCapabilities(t *testing.T) {
	caps := DetectCapabilities()
	// Just verify it doesn't panic
	_ = caps.Chafa
	_ = caps.Kitty
	_ = caps.Sixel
}

func TestIsText(t *testing.T) {
	tests := []struct {
		ext  string
		want bool
	}{
		{".go", true}, {".py", true}, {".js", true}, {".txt", true},
		{".toml", true}, {".yaml", true}, {".json", true},
		{".jpg", false}, {".pdf", false}, {".mp4", false},
	}
	for _, tt := range tests {
		got := isText(tt.ext)
		if got != tt.want {
			t.Errorf("isText(%q) = %v, want %v", tt.ext, got, tt.want)
		}
	}
}

func TestIsImage(t *testing.T) {
	tests := []struct {
		ext  string
		want bool
	}{
		{".jpg", true}, {".png", true}, {".gif", true}, {".webp", true},
		{".go", false}, {".txt", false},
	}
	for _, tt := range tests {
		got := isImage(tt.ext)
		if got != tt.want {
			t.Errorf("isImage(%q) = %v, want %v", tt.ext, got, tt.want)
		}
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
