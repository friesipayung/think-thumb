package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func setupTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create structure:
	// dir/
	// ├── .hidden
	// ├── a.txt
	// ├── b.go
	// ├── subdir/
	// │   └── c.txt
	// └── z.md
	os.WriteFile(filepath.Join(dir, ".hidden"), []byte("hidden"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello\nworld\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.go"), []byte("package main\n"), 0o644)
	os.Mkdir(filepath.Join(dir, "subdir"), 0o755)
	os.WriteFile(filepath.Join(dir, "subdir", "c.txt"), []byte("nested"), 0o644)
	os.WriteFile(filepath.Join(dir, "z.md"), []byte("# Title\n"), 0o644)

	return dir
}

func TestNewFileTree(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)

	// Should not include .hidden by default
	if len(ft.Entries) != 4 {
		t.Errorf("len(Entries) = %d, want 4 (subdir, a.txt, b.go, z.md)", len(ft.Entries))
		for _, e := range ft.Entries {
			t.Logf("  %s", e.Name)
		}
	}
}

func TestShowHidden(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)
	ft.ToggleHidden()

	if len(ft.Entries) != 5 {
		t.Errorf("len(Entries) = %d, want 5 with hidden", len(ft.Entries))
	}
}

func TestFilter(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)
	ft.SetFilter(".txt")

	if len(ft.Entries) != 1 {
		t.Errorf("len(Entries) = %d, want 1 (.txt filter)", len(ft.Entries))
	}
	if len(ft.Entries) > 0 && ft.Entries[0].Name != "a.txt" {
		t.Errorf("Name = %q, want %q", ft.Entries[0].Name, "a.txt")
	}
}

func TestCursorMovement(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)

	ft.CursorDown()
	if ft.Cursor != 1 {
		t.Errorf("Cursor = %d, want 1", ft.Cursor)
	}

	ft.CursorUp()
	if ft.Cursor != 0 {
		t.Errorf("Cursor = %d, want 0", ft.Cursor)
	}

	ft.CursorBottom()
	if ft.Cursor != len(ft.Entries)-1 {
		t.Errorf("Cursor = %d, want %d", ft.Cursor, len(ft.Entries)-1)
	}

	ft.CursorTop()
	if ft.Cursor != 0 {
		t.Errorf("Cursor = %d, want 0", ft.Cursor)
	}

	// Don't go below 0
	ft.CursorUp()
	if ft.Cursor != 0 {
		t.Errorf("Cursor = %d, want 0 (stay at top)", ft.Cursor)
	}
}

func TestCurrentEntry(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)

	entry := ft.CurrentEntry()
	if entry == nil {
		t.Fatal("CurrentEntry() is nil")
	}

	// Empty tree
	ft2 := &FileTree{Root: "/nonexistent", Selected: make(map[string]bool)}
	ft2.Refresh()
	if ft2.CurrentEntry() != nil {
		t.Error("CurrentEntry() should be nil for empty tree")
	}
}

func TestToggleSelect(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)

	ft.ToggleSelect()
	if len(ft.Selected) != 1 {
		t.Errorf("Selected len = %d, want 1", len(ft.Selected))
	}

	ft.ToggleSelect()
	if len(ft.Selected) != 0 {
		t.Errorf("Selected len = %d, want 0 after deselect", len(ft.Selected))
	}
}

func TestSelectedPaths(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)

	// No selection → current entry
	paths := ft.SelectedPaths()
	if len(paths) != 1 {
		t.Errorf("len = %d, want 1", len(paths))
	}

	// With selection
	ft.ToggleSelect()
	ft.CursorDown()
	ft.ToggleSelect()
	paths = ft.SelectedPaths()
	if len(paths) != 2 {
		t.Errorf("len = %d, want 2", len(paths))
	}
}

func TestNavigateInto(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)

	// Find subdir
	for i, e := range ft.Entries {
		if e.Name == "subdir" {
			ft.Cursor = i
			break
		}
	}

	if err := ft.NavigateInto(); err != nil {
		t.Fatalf("NavigateInto() error: %v", err)
	}

	if ft.Root != filepath.Join(dir, "subdir") {
		t.Errorf("Root = %q, want subdir", ft.Root)
	}
	if len(ft.Entries) != 1 {
		t.Errorf("len(Entries) = %d, want 1 (c.txt)", len(ft.Entries))
	}
}

func TestNavigateParent(t *testing.T) {
	dir := setupTestDir(t)
	subdir := filepath.Join(dir, "subdir")
	ft := NewFileTree(subdir)

	if err := ft.NavigateParent(); err != nil {
		t.Fatalf("NavigateParent() error: %v", err)
	}
	if ft.Root != dir {
		t.Errorf("Root = %q, want %q", ft.Root, dir)
	}
}

func TestCycleSort(t *testing.T) {
	dir := setupTestDir(t)
	ft := NewFileTree(dir)

	ft.CycleSort()
	if ft.SortBy != SortSize {
		t.Errorf("SortBy = %d, want SortSize(%d)", ft.SortBy, SortSize)
	}
}

func TestIcon(t *testing.T) {
	tests := []struct {
		name string
		isDir bool
		want string
	}{
		{"main.go", false, "🔵"},
		{"script.py", false, "🐍"},
		{"readme.md", false, "📝"},
		{"photo.jpg", false, "🖼"},
		{"data.zip", false, "📦"},
		{"config.toml", false, "⚙"},
		{"dir", true, "📁"},
		{"unknown.xyz", false, "📄"},
	}
	for _, tt := range tests {
		entry := FileEntry{Name: tt.name, IsDir: tt.isDir}
		got := Icon(entry)
		if got != tt.want {
			t.Errorf("Icon(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{0, "0B"},
		{512, "512B"},
		{1024, "1.0KB"},
		{1536, "1.5KB"},
		{1048576, "1.0MB"},
		{1073741824, "1.0GB"},
	}
	for _, tt := range tests {
		got := FormatSize(tt.bytes)
		if got != tt.want {
			t.Errorf("FormatSize(%d) = %q, want %q", tt.bytes, got, tt.want)
		}
	}
}

func TestCopyAndDelete(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	os.WriteFile(src, []byte("content"), 0o644)

	if err := CopyFile(src, dst); err != nil {
		t.Fatalf("CopyFile() error: %v", err)
	}

	data, _ := os.ReadFile(dst)
	if string(data) != "content" {
		t.Errorf("dst content = %q, want %q", string(data), "content")
	}

	if err := DeletePath(dst); err != nil {
		t.Fatalf("DeletePath() error: %v", err)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Error("dst should be deleted")
	}
}

func TestMovePath(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "sub", "dst.txt")
	os.WriteFile(src, []byte("moved"), 0o644)

	if err := MovePath(src, dst); err != nil {
		t.Fatalf("MovePath() error: %v", err)
	}

	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Error("src should be gone")
	}

	data, _ := os.ReadFile(dst)
	if string(data) != "moved" {
		t.Errorf("dst content = %q, want %q", string(data), "moved")
	}
}

func TestRenamePath(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "old.txt")
	os.WriteFile(old, []byte("data"), 0o644)

	if err := RenamePath(old, "new.txt"); err != nil {
		t.Fatalf("RenamePath() error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "new.txt")); err != nil {
		t.Error("new.txt should exist")
	}
}
