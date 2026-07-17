package fs

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ReadFile reads file contents with optional offset and limit.
func ReadFile(path string, offset, limit int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	if offset < 1 {
		offset = 1
	}
	if limit <= 0 {
		limit = 500
	}

	var lines []string
	lineNum := 0
	buf := make([]byte, 0, 4096)
	tmp := make([]byte, 1024)

	for {
		n, err := f.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			// Count lines in buffer
			for {
				idx := indexOf(buf, '\n')
				if idx < 0 {
					break
				}
				lineNum++
				if lineNum >= offset && lineNum < offset+limit {
					lines = append(lines, string(buf[:idx]))
				}
				buf = buf[idx+1:]
				if lineNum >= offset+limit {
					return joinLines(lines), nil
				}
			}
		}
		if err == io.EOF {
			// Remaining buffer
			if len(buf) > 0 {
				lineNum++
				if lineNum >= offset && lineNum < offset+limit {
					lines = append(lines, string(buf))
				}
			}
			break
		}
		if err != nil {
			return "", fmt.Errorf("read %s: %w", path, err)
		}
	}

	return joinLines(lines), nil
}

func indexOf(b []byte, c byte) int {
	for i, v := range b {
		if v == c {
			return i
		}
	}
	return -1
}

func joinLines(lines []string) string {
	result := ""
	for i, l := range lines {
		if i > 0 {
			result += "\n"
		}
		result += l
	}
	return result
}

// CopyFile copies a single file from src to dst.
func CopyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open src: %w", err)
	}
	defer srcFile.Close()

	info, err := srcFile.Stat()
	if err != nil {
		return fmt.Errorf("stat src: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|O_TRUNC, info.Mode())
	if err != nil {
		return fmt.Errorf("create dst: %w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return fmt.Errorf("copy: %w", err)
	}
	return nil
}

// O_TRUNC is re-exported for clarity.
const O_TRUNC = os.O_TRUNC

// CopyPath copies a file or directory recursively.
func CopyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}

	if info.IsDir() {
		return copyDir(src, dst, info.Mode())
	}
	return CopyFile(src, dst)
}

func copyDir(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(dst, mode); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			info, _ := entry.Info()
			dirMode := mode
			if info != nil {
				dirMode = info.Mode()
			}
			if err := copyDir(srcPath, dstPath, dirMode); err != nil {
				return err
			}
		} else {
			if err := CopyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}
	return nil
}

// MovePath moves a file or directory (rename if same filesystem).
func MovePath(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	// Cross-filesystem: copy + delete
	if err := CopyPath(src, dst); err != nil {
		return fmt.Errorf("copy for move: %w", err)
	}
	return os.RemoveAll(src)
}

// DeletePath deletes a file or directory.
func DeletePath(path string) error {
	return os.RemoveAll(path)
}

// RenamePath renames a file or directory.
func RenamePath(oldPath, newName string) error {
	dir := filepath.Dir(oldPath)
	newPath := filepath.Join(dir, newName)
	return os.Rename(oldPath, newPath)
}
