package tui

import tea "github.com/charmbracelet/bubbletea"

// ViewState identifies which view is active.
type ViewState int

const (
	ViewLogin ViewState = iota
	ViewAgent
	ViewFiles
	ViewConfig
	ViewWifi
)

// View is the interface every TUI view must implement.
type View interface {
	tea.Model
	Title() string
	Icon() string
	Resize(width, height int)
}
