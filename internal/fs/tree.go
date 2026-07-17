package fs

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SortField defines sorting criteria.
type SortField int

const (
	SortName SortField = iota
	SortSize
	SortModTime
	SortType
)

// FileEntry represents a file or directory.
type FileEntry struct {
	Name     string
	Path     string
	IsDir    bool
	Size     int64
	Mode     os.FileMode
	ModTime  time.Time
	MimeType string
}

// FileTree manages a browsable file listing.
type FileTree struct {
	Root       string
	Entries    []FileEntry
	Cursor     int
	Selected   map[string]bool
	Filter     string
	SortBy     SortField
	ShowHidden bool
}

// NewFileTree creates a file tree at the given root directory.
func NewFileTree(root string) *FileTree {
	ft := &FileTree{
		Root:     root,
		Selected: make(map[string]bool),
		SortBy:   SortName,
	}
	ft.Refresh()
	return ft
}

// Refresh reloads the directory listing.
func (ft *FileTree) Refresh() error {
	entries, err := ft.listEntries()
	if err != nil {
		return err
	}
	ft.Entries = entries
	ft.Cursor = 0

	// Clamp cursor
	if ft.Cursor >= len(ft.Entries) {
		ft.Cursor = len(ft.Entries) - 1
	}
	if ft.Cursor < 0 {
		ft.Cursor = 0
	}
	return nil
}

func (ft *FileTree) listEntries() ([]FileEntry, error) {
	dirEntries, err := os.ReadDir(ft.Root)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", ft.Root, err)
	}

	var result []FileEntry
	for _, de := range dirEntries {
		name := de.Name()

		// Hidden file filter
		if !ft.ShowHidden && strings.HasPrefix(name, ".") {
			continue
		}

		// Name filter
		if ft.Filter != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(ft.Filter)) {
			continue
		}

		info, err := de.Info()
		if err != nil {
			continue
		}

		entry := FileEntry{
			Name:    name,
			Path:    filepath.Join(ft.Root, name),
			IsDir:   de.IsDir(),
			Size:    info.Size(),
			Mode:    info.Mode(),
			ModTime: info.ModTime(),
		}
		result = append(result, entry)
	}

	ft.sortEntries(result)
	return result, nil
}

func (ft *FileTree) sortEntries(entries []FileEntry) {
	sort.Slice(entries, func(i, j int) bool {
		// Directories always first
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}

		switch ft.SortBy {
		case SortSize:
			return entries[i].Size < entries[j].Size
		case SortModTime:
			return entries[i].ModTime.After(entries[j].ModTime)
		case SortType:
			extI := filepath.Ext(entries[i].Name)
			extJ := filepath.Ext(entries[j].Name)
			if extI != extJ {
				return extI < extJ
			}
			return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
		default: // SortName
			return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
		}
	})
}

// CurrentEntry returns the entry at cursor, or nil if empty.
func (ft *FileTree) CurrentEntry() *FileEntry {
	if ft.Cursor >= 0 && ft.Cursor < len(ft.Entries) {
		return &ft.Entries[ft.Cursor]
	}
	return nil
}

// CursorDown moves cursor down.
func (ft *FileTree) CursorDown() {
	if ft.Cursor < len(ft.Entries)-1 {
		ft.Cursor++
	}
}

// CursorUp moves cursor up.
func (ft *FileTree) CursorUp() {
	if ft.Cursor > 0 {
		ft.Cursor--
	}
}

// CursorTop moves cursor to first entry.
func (ft *FileTree) CursorTop() {
	ft.Cursor = 0
}

// CursorBottom moves cursor to last entry.
func (ft *FileTree) CursorBottom() {
	if len(ft.Entries) > 0 {
		ft.Cursor = len(ft.Entries) - 1
	}
}

// ToggleSelect toggles selection on current entry.
func (ft *FileTree) ToggleSelect() {
	entry := ft.CurrentEntry()
	if entry == nil {
		return
	}
	if ft.Selected[entry.Path] {
		delete(ft.Selected, entry.Path)
	} else {
		ft.Selected[entry.Path] = true
	}
}

// ToggleHidden toggles showing hidden files.
func (ft *FileTree) ToggleHidden() {
	ft.ShowHidden = !ft.ShowHidden
	ft.Refresh()
}

// CycleSort cycles through sort modes.
func (ft *FileTree) CycleSort() {
	ft.SortBy = (ft.SortBy + 1) % 4
	ft.Refresh()
}

// SetFilter sets the name filter and refreshes.
func (ft *FileTree) SetFilter(filter string) {
	ft.Filter = filter
	ft.Refresh()
}

// NavigateInto enters the directory at cursor.
func (ft *FileTree) NavigateInto() error {
	entry := ft.CurrentEntry()
	if entry == nil || !entry.IsDir {
		return fmt.Errorf("not a directory")
	}
	ft.Root = entry.Path
	ft.Filter = ""
	ft.Selected = make(map[string]bool)
	return ft.Refresh()
}

// NavigateParent goes to the parent directory.
func (ft *FileTree) NavigateParent() error {
	parent := filepath.Dir(ft.Root)
	if parent == ft.Root {
		return fmt.Errorf("already at root")
	}
	ft.Root = parent
	ft.Filter = ""
	ft.Selected = make(map[string]bool)
	return ft.Refresh()
}

// SelectedPaths returns all selected paths (or current entry if none selected).
func (ft *FileTree) SelectedPaths() []string {
	if len(ft.Selected) > 0 {
		paths := make([]string, 0, len(ft.Selected))
		for p := range ft.Selected {
			paths = append(paths, p)
		}
		return paths
	}
	entry := ft.CurrentEntry()
	if entry != nil {
		return []string{entry.Path}
	}
	return nil
}

// Icon returns an icon for a file entry.
func Icon(entry FileEntry) string {
	if entry.IsDir {
		return "📁"
	}
	ext := strings.ToLower(filepath.Ext(entry.Name))
	switch ext {
	case ".py":
		return "🐍"
	case ".go":
		return "🔵"
	case ".js", ".ts":
		return "🟡"
	case ".rs":
		return "🦀"
	case ".md":
		return "📝"
	case ".txt", ".log":
		return "📄"
	case ".pdf":
		return "📕"
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		return "🖼"
	case ".mp4", ".mkv", ".avi", ".mov":
		return "🎬"
	case ".mp3", ".wav", ".flac", ".ogg":
		return "🎵"
	case ".zip", ".tar", ".gz", ".xz", ".7z":
		return "📦"
	case ".toml", ".yaml", ".yml":
		return "⚙"
	case ".json":
		return "📋"
	case ".sh", ".bash":
		return "💻"
	default:
		return "📄"
	}
}

// FormatSize formats bytes as human-readable size.
func FormatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1fGB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1fMB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1fKB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%dB", bytes)
	}
}
