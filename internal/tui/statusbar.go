package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// StatusModel renders the bottom status bar.
type StatusModel struct {
	CPU     float64 // percentage
	RAMUsed float64 // GB
	RAMMax  float64 // GB
	GPU     string  // model name or ""
	WiFi    string  // SSID or "disconnected"
	Model   string  // active LLM model name
	Theme   Theme
	Width   int
}

// View renders the status bar.
func (s StatusModel) View() string {
	cpuStr := fmt.Sprintf(" CPU %.0f%%", s.CPU)
	ramStr := fmt.Sprintf(" RAM %.1f/%.0fGB", s.RAMUsed, s.RAMMax)

	gpuStr := " GPU: none"
	if s.GPU != "" {
		gpuStr = " " + s.GPU
	}

	wifiStr := " WiFi: disconnected"
	if s.WiFi != "" {
		wifiStr = " " + s.WiFi
	}

	modelStr := ""
	if s.Model != "" {
		modelStr = " " + s.Model
	}

	sep := lipgloss.NewStyle().Foreground(s.Theme.Muted).Render(" │")

	content := cpuStr + sep + ramStr + sep + gpuStr + sep + wifiStr
	if modelStr != "" {
		content += sep + modelStr
	}

	style := lipgloss.NewStyle().
		Foreground(s.Theme.FG).
		Background(s.Theme.BG).
		Width(s.Width).
		Padding(0, 1)

	return style.Render(content)
}
