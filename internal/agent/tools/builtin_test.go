package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultRegistry(t *testing.T) {
	r := DefaultRegistry()
	list := r.List()

	expected := map[string]bool{
		"bash": false, "read": false, "write": false,
		"edit": false, "glob": false, "grep": false,
	}

	for _, tool := range list {
		if _, ok := expected[tool.Name]; ok {
			expected[tool.Name] = true
		}
	}

	for name, found := range expected {
		if !found {
			t.Errorf("DefaultRegistry missing tool: %s", name)
		}
	}
}

func TestMaterialize(t *testing.T) {
	r := DefaultRegistry()
	defs := r.Materialize()

	if len(defs) != 6 {
		t.Errorf("Materialize() len = %d, want 6", len(defs))
	}

	for _, d := range defs {
		if d.Type != "function" {
			t.Errorf("ToolDef.Type = %q, want %q", d.Type, "function")
		}
		if d.Function.Name == "" {
			t.Error("ToolDef.Function.Name is empty")
		}
		if d.Function.Description == "" {
			t.Errorf("ToolDef %q has empty description", d.Function.Name)
		}
	}
}

func TestBashTool(t *testing.T) {
	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: t.TempDir()}

	result, err := r.Execute(ctx, "bash", map[string]any{
		"command": "echo hello",
	}, execCtx)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(result.Content, "hello") {
		t.Errorf("output = %q, want contain 'hello'", result.Content)
	}
	if result.IsError {
		t.Error("should not be error")
	}
}

func TestBashToolError(t *testing.T) {
	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: t.TempDir()}

	result, _ := r.Execute(ctx, "bash", map[string]any{
		"command": "false",
	}, execCtx)
	if !result.IsError {
		t.Error("failing command should return IsError=true")
	}
}

func TestReadToolFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	os.WriteFile(path, []byte("line 1\nline 2\nline 3\n"), 0o644)

	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: dir}

	result, err := r.Execute(ctx, "read", map[string]any{
		"path": "test.txt",
	}, execCtx)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !strings.Contains(result.Content, "line 1") {
		t.Errorf("output missing 'line 1': %q", result.Content)
	}
}

func TestReadToolDir(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte(""), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte(""), 0o644)
	os.Mkdir(filepath.Join(dir, "subdir"), 0o755)

	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: dir}

	result, _ := r.Execute(ctx, "read", map[string]any{
		"path": ".",
	}, execCtx)

	if !strings.Contains(result.Content, "a.txt") {
		t.Error("should list a.txt")
	}
	if !strings.Contains(result.Content, "subdir/") {
		t.Error("should list subdir/")
	}
}

func TestWriteTool(t *testing.T) {
	dir := t.TempDir()
	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: dir}

	result, err := r.Execute(ctx, "write", map[string]any{
		"path":    "output.txt",
		"content": "hello world",
	}, execCtx)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if result.IsError {
		t.Errorf("error: %s", result.Content)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "output.txt"))
	if string(data) != "hello world" {
		t.Errorf("file content = %q, want %q", string(data), "hello world")
	}
}

func TestEditTool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	os.WriteFile(path, []byte("hello world\n"), 0o644)

	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: dir}

	result, _ := r.Execute(ctx, "edit", map[string]any{
		"path":       "test.txt",
		"old_string": "hello",
		"new_string": "goodbye",
	}, execCtx)

	if result.IsError {
		t.Errorf("error: %s", result.Content)
	}

	data, _ := os.ReadFile(path)
	if string(data) != "goodbye world\n" {
		t.Errorf("content = %q, want %q", string(data), "goodbye world\n")
	}
}

func TestGlobTool(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte(""), 0o644)
	os.WriteFile(filepath.Join(dir, "b.go"), []byte(""), 0o644)
	os.WriteFile(filepath.Join(dir, "c.txt"), []byte(""), 0o644)

	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: dir}

	result, _ := r.Execute(ctx, "glob", map[string]any{
		"pattern": "*.go",
	}, execCtx)

	if !strings.Contains(result.Content, "a.go") {
		t.Error("should match a.go")
	}
	if !strings.Contains(result.Content, "b.go") {
		t.Error("should match b.go")
	}
	if strings.Contains(result.Content, "c.txt") {
		t.Error("should not match c.txt")
	}
}

func TestGrepTool(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.go"), []byte("package main\nfunc hello() {}\n"), 0o644)

	r := DefaultRegistry()
	ctx := context.Background()
	execCtx := ExecContext{CWD: dir}

	result, _ := r.Execute(ctx, "grep", map[string]any{
		"pattern": "func",
		"include": "*.go",
	}, execCtx)

	if !strings.Contains(result.Content, "func hello") {
		t.Errorf("should find 'func hello': %q", result.Content)
	}
}

func TestExecuteNotFound(t *testing.T) {
	r := NewRegistry()
	result, err := r.Execute(context.Background(), "nonexistent", nil, ExecContext{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Error("should be error for missing tool")
	}
}
