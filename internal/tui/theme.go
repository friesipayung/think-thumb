package tui

import "github.com/charmbracelet/lipgloss"

// Theme defines the color palette for the TUI.
type Theme struct {
	Name      string
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Accent    lipgloss.Color
	Error     lipgloss.Color
	Success   lipgloss.Color
	Warning   lipgloss.Color
	Muted     lipgloss.Color
	BG        lipgloss.Color
	FG        lipgloss.Color
	Border    lipgloss.Color
}

// CatppuccinMocha is the default Catppuccin Mocha theme.
var CatppuccinMocha = Theme{
	Name:      "catppuccin",
	Primary:   lipgloss.Color("#cba6f7"),
	Secondary: lipgloss.Color("#94e2d5"),
	Accent:    lipgloss.Color("#f5c2e7"),
	Error:     lipgloss.Color("#f38ba8"),
	Success:   lipgloss.Color("#a6e3a1"),
	Warning:   lipgloss.Color("#fab387"),
	Muted:     lipgloss.Color("#6c7086"),
	BG:        lipgloss.Color("#1e1e2e"),
	FG:        lipgloss.Color("#cdd6f4"),
	Border:    lipgloss.Color("#45475a"),
}

// Dracula theme.
var Dracula = Theme{
	Name:      "dracula",
	Primary:   lipgloss.Color("#bd93f9"),
	Secondary: lipgloss.Color("#8be9fd"),
	Accent:    lipgloss.Color("#ff79c6"),
	Error:     lipgloss.Color("#ff5555"),
	Success:   lipgloss.Color("#50fa7b"),
	Warning:   lipgloss.Color("#f1fa8c"),
	Muted:     lipgloss.Color("#6272a4"),
	BG:        lipgloss.Color("#282a36"),
	FG:        lipgloss.Color("#f8f8f2"),
	Border:    lipgloss.Color("#44475a"),
}

// ThemeByName returns a theme by name, defaulting to CatppuccinMocha.
func ThemeByName(name string) Theme {
	switch name {
	case "dracula":
		return Dracula
	default:
		return CatppuccinMocha
	}
}
