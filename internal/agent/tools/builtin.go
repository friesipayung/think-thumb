package tools

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const maxOutputSize = 50 * 1024 // 50KB

// BashTool executes shell commands.
var BashTool = Tool{
	Name:        "bash",
	Description: "Execute a shell command and return output",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": map[string]any{"type": "string", "description": "Shell command to execute"},
			"timeout": map[string]any{"type": "integer", "description": "Timeout in seconds (default 30)"},
			"workdir": map[string]any{"type": "string", "description": "Working directory"},
		},
		"required": []string{"command"},
	},
	Permission: PermExecute,
	Execute: func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error) {
		command, _ := input["command"].(string)
		if command == "" {
			return Result{Content: "command is required", IsError: true}, nil
		}

		timeout := 30 * time.Second
		if t, ok := input["timeout"].(float64); ok && t > 0 {
			timeout = time.Duration(t) * time.Second
		}

		workdir := execCtx.CWD
		if w, ok := input["workdir"].(string); ok && w != "" {
			workdir = w
		}

		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		cmd := exec.CommandContext(ctx, "sh", "-c", command)
		cmd.Dir = workdir
		output, err := cmd.CombinedOutput()

		result := string(output)
		if len(result) > maxOutputSize {
			result = result[:maxOutputSize] + "\n... (truncated)"
		}

		if err != nil {
			return Result{Content: result + "\n" + err.Error(), IsError: true}, nil
		}
		return Result{Content: result}, nil
	},
}

// ReadTool reads file contents or lists directories.
var ReadTool = Tool{
	Name:        "read",
	Description: "Read file contents or list directory",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":   map[string]any{"type": "string", "description": "File or directory path"},
			"offset": map[string]any{"type": "integer", "description": "Line offset (1-indexed)"},
			"limit":  map[string]any{"type": "integer", "description": "Max lines (default 500)"},
		},
		"required": []string{"path"},
	},
	Permission: PermRead,
	Execute: func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error) {
		path, _ := input["path"].(string)
		if path == "" {
			return Result{Content: "path is required", IsError: true}, nil
		}

		// Resolve relative path
		if !filepath.IsAbs(path) {
			path = filepath.Join(execCtx.CWD, path)
		}

		info, err := os.Stat(path)
		if err != nil {
			return Result{Content: fmt.Sprintf("error: %v", err), IsError: true}, nil
		}

		if info.IsDir() {
			return listDir(path)
		}

		return readFile(path, input)
	},
}

func listDir(path string) (Result, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return Result{Content: fmt.Sprintf("error: %v", err), IsError: true}, nil
	}

	var lines []string
	for _, e := range entries {
		suffix := ""
		if e.IsDir() {
			suffix = "/"
		}
		lines = append(lines, e.Name()+suffix)
	}

	return Result{Content: strings.Join(lines, "\n")}, nil
}

func readFile(path string, input map[string]any) (Result, error) {
	offset := 1
	if o, ok := input["offset"].(float64); ok && o > 0 {
		offset = int(o)
	}
	limit := 500
	if l, ok := input["limit"].(float64); ok && l > 0 {
		limit = int(l)
	}

	f, err := os.Open(path)
	if err != nil {
		return Result{Content: fmt.Sprintf("error: %v", err), IsError: true}, nil
	}
	defer f.Close()

	var lines []string
	lineNum := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lineNum++
		if lineNum < offset {
			continue
		}
		if len(lines) >= limit {
			break
		}
		lines = append(lines, fmt.Sprintf("%d|%s", lineNum, scanner.Text()))
	}

	return Result{Content: strings.Join(lines, "\n")}, nil
}

// WriteTool writes content to a file.
var WriteTool = Tool{
	Name:        "write",
	Description: "Write content to a file (creates or overwrites)",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":    map[string]any{"type": "string", "description": "File path"},
			"content": map[string]any{"type": "string", "description": "Content to write"},
		},
		"required": []string{"path", "content"},
	},
	Permission: PermWrite,
	Execute: func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error) {
		path, _ := input["path"].(string)
		content, _ := input["content"].(string)
		if path == "" {
			return Result{Content: "path is required", IsError: true}, nil
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(execCtx.CWD, path)
		}

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return Result{Content: fmt.Sprintf("error creating dir: %v", err), IsError: true}, nil
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return Result{Content: fmt.Sprintf("error writing file: %v", err), IsError: true}, nil
		}
		return Result{Content: fmt.Sprintf("wrote %d bytes to %s", len(content), path)}, nil
	},
}

// EditTool edits a file by replacing old_string with new_string.
var EditTool = Tool{
	Name:        "edit",
	Description: "Edit a file by replacing old_string with new_string",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":       map[string]any{"type": "string", "description": "File path"},
			"old_string": map[string]any{"type": "string", "description": "Exact text to find"},
			"new_string": map[string]any{"type": "string", "description": "Replacement text"},
		},
		"required": []string{"path", "old_string", "new_string"},
	},
	Permission: PermWrite,
	Execute: func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error) {
		path, _ := input["path"].(string)
		oldStr, _ := input["old_string"].(string)
		newStr, _ := input["new_string"].(string)

		if !filepath.IsAbs(path) {
			path = filepath.Join(execCtx.CWD, path)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return Result{Content: fmt.Sprintf("error reading file: %v", err), IsError: true}, nil
		}

		content := string(data)
		if !strings.Contains(content, oldStr) {
			return Result{Content: "old_string not found in file", IsError: true}, nil
		}

		// Replace first occurrence
		updated := strings.Replace(content, oldStr, newStr, 1)
		if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
			return Result{Content: fmt.Sprintf("error writing file: %v", err), IsError: true}, nil
		}

		return Result{Content: fmt.Sprintf("edited %s", path)}, nil
	},
}

// GlobTool finds files matching a glob pattern.
var GlobTool = Tool{
	Name:        "glob",
	Description: "Find files matching a glob pattern",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"pattern": map[string]any{"type": "string", "description": "Glob pattern"},
			"path":    map[string]any{"type": "string", "description": "Search root (default CWD)"},
		},
		"required": []string{"pattern"},
	},
	Permission: PermRead,
	Execute: func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error) {
		pattern, _ := input["pattern"].(string)
		root := execCtx.CWD
		if p, ok := input["path"].(string); ok && p != "" {
			root = p
		}

		fullPattern := filepath.Join(root, pattern)
		matches, err := filepath.Glob(fullPattern)
		if err != nil {
			return Result{Content: fmt.Sprintf("invalid pattern: %v", err), IsError: true}, nil
		}

		// Trim root prefix for cleaner output
		var results []string
		for _, m := range matches {
			rel, err := filepath.Rel(root, m)
			if err == nil {
				results = append(results, rel)
			} else {
				results = append(results, m)
			}
		}

		if len(results) == 0 {
			return Result{Content: "no matches found"}, nil
		}
		return Result{Content: strings.Join(results, "\n")}, nil
	},
}

// GrepTool searches file contents with regex.
var GrepTool = Tool{
	Name:        "grep",
	Description: "Search file contents with regex",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"pattern": map[string]any{"type": "string", "description": "Regex pattern"},
			"path":    map[string]any{"type": "string", "description": "Search root (default CWD)"},
			"include": map[string]any{"type": "string", "description": "File glob filter (e.g. *.go)"},
		},
		"required": []string{"pattern"},
	},
	Permission: PermRead,
	Execute: func(ctx context.Context, input map[string]any, execCtx ExecContext) (Result, error) {
		pattern, _ := input["pattern"].(string)
		root := execCtx.CWD
		if p, ok := input["path"].(string); ok && p != "" {
			root = p
		}
		include, _ := input["include"].(string)

		re, err := regexp.Compile(pattern)
		if err != nil {
			return Result{Content: fmt.Sprintf("invalid regex: %v", err), IsError: true}, nil
		}

		var matches []string
		err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			if include != "" {
				matched, _ := filepath.Match(include, info.Name())
				if !matched {
					return nil
				}
			}

			data, err := os.ReadFile(path)
			if err != nil {
				return nil
			}

			scanner := bufio.NewScanner(strings.NewReader(string(data)))
			lineNum := 0
			for scanner.Scan() {
				lineNum++
				if re.MatchString(scanner.Text()) {
					rel, _ := filepath.Rel(root, path)
					matches = append(matches, fmt.Sprintf("%s:%d:%s", rel, lineNum, scanner.Text()))
				}
			}

			if len(matches) > 200 {
				return filepath.SkipDir
			}
			return nil
		})

		if err != nil {
			return Result{Content: fmt.Sprintf("error: %v", err), IsError: true}, nil
		}

		if len(matches) == 0 {
			return Result{Content: "no matches found"}, nil
		}
		return Result{Content: strings.Join(matches, "\n")}, nil
	},
}
