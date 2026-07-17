package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// SidebarItem is a single item in the sidebar.
type SidebarItem struct {
	Icon  string
	Label string
	View  ViewState
}

// SidebarModel renders the navigation sidebar.
type SidebarModel struct {
	Items  []SidebarItem
	Active int
	Width  int
	Height int
	Theme  Theme
}

// DefaultSidebarItems returns the default sidebar navigation items.
func DefaultSidebarItems() []SidebarItem {
	return []SidebarItem{
		{Icon: "🤖", Label: "Agent", View: ViewAgent},
		{Icon: "📁", Label: "Files", View: ViewFiles},
		{Icon: "⚙", Label: "Config", View: ViewConfig},
		{Icon: "📶", Label: "WiFi", View: ViewWifi},
	}
}

// View renders the sidebar.
func (s SidebarModel) View() string {
	var lines []string

	for i, item := range s.Items {
		line := fmt.Sprintf(" %s %s", item.Icon, item.Label)
		if i == s.Active {
			style := lipgloss.NewStyle().
				Foreground(s.Theme.BG).
				Background(s.Theme.Accent).
				Width(s.Width - 2).
				Padding(0, 1)
			line = style.Render(line)
		} else {
			style := lipgloss.NewStyle().
				Foreground(s.Theme.Muted).
				Width(s.Width - 2).
				Padding(0, 1)
			line = style.Render(line)
		}
		lines = append(lines, line)
	}

	// Fill remaining height
	for len(lines) < s.Height {
		lines = append(lines, "")
	}

	style := lipgloss.NewStyle().
		Width(s.Width).
		Height(s.Height).
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(s.Theme.Border)

	return style.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// SetActiveByView sets the active item by ViewState.
func (s *SidebarModel) SetActiveByView(view ViewState) {
	for i, item := range s.Items {
		if item.View == view {
			s.Active = i
			return
		}
	}
}

// ActiveView returns the ViewState of the active item.
func (s SidebarModel) ActiveView() ViewState {
	if s.Active >= 0 && s.Active < len(s.Items) {
		return s.Items[s.Active].View
	}
	return ViewAgent
}

// CycleNext moves to the next sidebar item.
func (s *SidebarModel) CycleNext() {
	if len(s.Items) > 0 {
		s.Active = (s.Active + 1) % len(s.Items)
	}
}

// CyclePrev moves to the previous sidebar item.
func (s *SidebarModel) CyclePrev() {
	if len(s.Items) > 0 {
		s.Active = (s.Active - 1 + len(s.Items)) % len(s.Items)
	}
}
