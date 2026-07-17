package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "read.txt")
	os.WriteFile(path, []byte("line1\nline2\nline3\nline4\n"), 0o644)

	// Full read
	content, err := ReadFile(path, 0, 0)
	if err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	}
	if !containsStr(content, "line1") {
		t.Error("should contain line1")
	}

	// With offset
	content, err = ReadFile(path, 2, 2)
	if err != nil {
		t.Fatalf("ReadFile(offset=2,limit=2) error: %v", err)
	}
	if containsStr(content, "line1") {
		t.Error("should not contain line1 with offset=2")
	}
	if !containsStr(content, "line2") {
		t.Error("should contain line2")
	}
}

func TestReadFileNotFound(t *testing.T) {
	_, err := ReadFile("/nonexistent/file.txt", 0, 0)
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestCopyDir(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	dstDir := filepath.Join(dir, "dst")

	os.MkdirAll(filepath.Join(srcDir, "sub"), 0o755)
	os.WriteFile(filepath.Join(srcDir, "a.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(srcDir, "sub", "b.txt"), []byte("b"), 0o644)

	if err := CopyPath(srcDir, dstDir); err != nil {
		t.Fatalf("CopyPath() error: %v", err)
	}

	a, _ := os.ReadFile(filepath.Join(dstDir, "a.txt"))
	b, _ := os.ReadFile(filepath.Join(dstDir, "sub", "b.txt"))
	if string(a) != "a" {
		t.Errorf("a.txt = %q, want %q", string(a), "a")
	}
	if string(b) != "b" {
		t.Errorf("b.txt = %q, want %q", string(b), "b")
	}
}

func TestMovePathRename(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	os.WriteFile(src, []byte("data"), 0o644)

	dst := filepath.Join(dir, "dst.txt")
	if err := MovePath(src, dst); err != nil {
		t.Fatalf("MovePath() error: %v", err)
	}

	data, _ := os.ReadFile(dst)
	if string(data) != "data" {
		t.Errorf("content = %q, want %q", string(data), "data")
	}
}

func TestDeletePathDir(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "to_delete")
	os.MkdirAll(target, 0o755)
	os.WriteFile(filepath.Join(target, "file.txt"), []byte(""), 0o644)

	if err := DeletePath(target); err != nil {
		t.Fatalf("DeletePath() error: %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Error("directory should be deleted")
	}
}

func TestRenamePathNotFound(t *testing.T) {
	err := RenamePath("/nonexistent/file.txt", "new.txt")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestFileTreeEmptyDir(t *testing.T) {
	dir := t.TempDir()
	ft := NewFileTree(dir)

	if len(ft.Entries) != 0 {
		t.Errorf("len(Entries) = %d, want 0", len(ft.Entries))
	}
	if ft.CurrentEntry() != nil {
		t.Error("CurrentEntry() should be nil for empty")
	}
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
