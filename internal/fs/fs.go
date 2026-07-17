// Package fs provides file manager operations.
package fs

import "os"

// Entry represents a filesystem entry.
type Entry struct {
	Name    string      `json:"name"`
	Path    string      `json:"path"`
	Size    int64       `json:"size"`
	Mode    os.FileMode `json:"mode"`
	IsDir   bool        `json:"is_dir"`
	ModTime string      `json:"mod_time"`
}

// Manager provides file browsing operations.
type Manager struct{}

// NewManager creates a file manager.
func NewManager() *Manager {
	return &Manager{}
}

// List returns entries in a directory.
func (m *Manager) List(path string) ([]Entry, error) {
	// TODO: implement
	return nil, nil
}

// ReadFile reads file contents.
func (m *Manager) ReadFile(path string) ([]byte, error) {
	// TODO: implement
	return nil, nil
}

// Delete removes a file or directory.
func (m *Manager) Delete(path string) error {
	// TODO: implement
	return nil
}

// Copy copies a file or directory.
func (m *Manager) Copy(src, dst string) error {
	// TODO: implement
	return nil
}

// Move moves a file or directory.
func (m *Manager) Move(src, dst string) error {
	// TODO: implement
	return nil
}
