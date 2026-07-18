package installer

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Screen identifies the current installer screen.
type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenISO
	ScreenDevice
	ScreenModel
	ScreenConfig
	ScreenConfirm
	ScreenProgress
	ScreenDone
)

// InstallerModel is the main TUI model for the USB installer.
type InstallerModel struct {
	screen      Screen
	width       int
	height      int
	cursor      int
	ready       bool

	// ISO selection
	isoLocal    bool
	isoPath     string

	// Device selection
	devices     []Device
	filteredDev []Device
	devCursor   int

	// Model selection
	models      []ModelEntry
	modelCursor int
	customModel string

	// Config
	persistGB   int
	autoLogin   bool
	sshEnabled  bool

	// State
	err         error
	installing  bool
	done        bool
}

// NewInstaller creates a new installer model.
func NewInstaller() *InstallerModel {
	return &InstallerModel{
		screen:    ScreenWelcome,
		models:    DefaultModels,
		persistGB: 4,
		autoLogin: true,
	}
}

// Init implements tea.Model.
func (m *InstallerModel) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m *InstallerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m *InstallerModel) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	}

	switch m.screen {
	case ScreenWelcome:
		return m.handleWelcome(msg)
	case ScreenISO:
		return m.handleISO(msg)
	case ScreenDevice:
		return m.handleDevice(msg)
	case ScreenModel:
		return m.handleModel(msg)
	case ScreenConfig:
		return m.handleConfig(msg)
	case ScreenConfirm:
		return m.handleConfirm(msg)
	case ScreenDone:
		return m.handleDone(msg)
	}
	return m, nil
}

func (m *InstallerModel) handleWelcome(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.screen = ScreenISO
		m.cursor = 0
	}
	return m, nil
}

func (m *InstallerModel) handleISO(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < 1 {
			m.cursor++
		}
	case "enter":
		m.isoLocal = m.cursor == 1
		if m.isoLocal {
			m.isoPath = "think-thumb-x86_64.iso"
		} else {
			m.isoPath = "download"
		}
		m.screen = ScreenDevice
		m.cursor = 0
		// Detect devices
		devs, _, _ := DetectDevices()
		m.devices = devs
	case "esc":
		m.screen = ScreenWelcome
	}
	return m, nil
}

func (m *InstallerModel) handleDevice(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.devices)-1 {
			m.cursor++
		}
	case "enter":
		if len(m.devices) > 0 {
			m.screen = ScreenModel
			m.cursor = 0
		}
	case "esc":
		m.screen = ScreenISO
		m.cursor = 0
	}
	return m, nil
}

func (m *InstallerModel) handleModel(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.models)-1 {
			m.cursor++
		}
	case "enter":
		m.screen = ScreenConfig
		m.cursor = 0
	case "esc":
		m.screen = ScreenDevice
		m.cursor = 0
	}
	return m, nil
}

func (m *InstallerModel) handleConfig(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < 2 {
			m.cursor++
		}
	case "left", "h":
		if m.cursor == 0 && m.persistGB > 2 {
			m.persistGB--
		}
	case "right", "l":
		if m.cursor == 0 && m.persistGB < 16 {
			m.persistGB++
		}
	case " ":
		if m.cursor == 1 {
			m.autoLogin = !m.autoLogin
		} else if m.cursor == 2 {
			m.sshEnabled = !m.sshEnabled
		}
	case "enter":
		m.screen = ScreenConfirm
		m.cursor = 0
	case "esc":
		m.screen = ScreenModel
		m.cursor = 0
	}
	return m, nil
}

func (m *InstallerModel) handleConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.screen = ScreenProgress
		m.installing = true
	case "esc":
		m.screen = ScreenConfig
		m.cursor = 0
	}
	return m, nil
}

func (m *InstallerModel) handleDone(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		return m, tea.Quit
	}
	return m, nil
}

// View implements tea.Model.
func (m *InstallerModel) View() string {
	if !m.ready {
		return "Initializing..."
	}

	switch m.screen {
	case ScreenWelcome:
		return m.viewWelcome()
	case ScreenISO:
		return m.viewISO()
	case ScreenDevice:
		return m.viewDevice()
	case ScreenModel:
		return m.viewModel()
	case ScreenConfig:
		return m.viewConfig()
	case ScreenConfirm:
		return m.viewConfirm()
	case ScreenProgress:
		return m.viewProgress()
	case ScreenDone:
		return m.viewDone()
	}
	return ""
}

func (m *InstallerModel) viewWelcome() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12")).Render("Think-Thumb USB Installer v0.1.0")
	return fmt.Sprintf(`
%s

Create a bootable AI workstation USB drive.

Prerequisites:
  ✓ USB drive ≥ 8 GB inserted
  ✓ Internet connection (for ISO/model download)
  ✓ Root/sudo access

  ⚠ This will ERASE all data on the target USB.

         [ Enter to Continue ]        [ q to Quit ]
`, title)
}

func (m *InstallerModel) viewISO() string {
	title := lipgloss.NewStyle().Bold(true).Render("Select ISO Source [2/6]")
	options := []string{"Download latest from GitHub", "Use local ISO file"}
	selected := ""
	for i, opt := range options {
		if i == m.cursor {
			selected += lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render(" > " + opt + "\n")
		} else {
			selected += "   " + opt + "\n"
		}
	}
	return fmt.Sprintf("\n%s\n\n%s\n         [ Enter ]  [ Esc Back ]  [ q Quit ]\n", title, selected)
}

func (m *InstallerModel) viewDevice() string {
	title := lipgloss.NewStyle().Bold(true).Render("Select Target USB Device [3/6]")
	list := ""
	if len(m.devices) == 0 {
		list = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Render("  No USB devices found. Insert a USB drive and press Enter to refresh.")
	}
	for i, dev := range m.devices {
		line := fmt.Sprintf("  %-10s %6.1f GB  %-20s", dev.Path, dev.SizeGB, dev.Model)
		if i == m.cursor {
			list += lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render(" >"+line[1:]) + "\n"
		} else {
			list += line + "\n"
		}
	}
	return fmt.Sprintf("\n%s\n\n%s\n         [ Enter ]  [ Esc Back ]  [ q Quit ]\n", title, list)
}

func (m *InstallerModel) viewModel() string {
	title := lipgloss.NewStyle().Bold(true).Render("Select AI Model [4/6]")
	list := ""
	for i, model := range m.models {
		line := fmt.Sprintf("  %-18s %8s  %-6s  %s", model.Name, FormatSizeMB(model.SizeMB), model.Quant, SpeedStars(model.SpeedRating))
		if i == m.cursor {
			list += lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render(" >"+line[1:]) + "\n"
		} else {
			list += line + "\n"
		}
	}
	return fmt.Sprintf("\n%s\n\n%s\n         [ Enter ]  [ Esc Back ]  [ q Quit ]\n", title, list)
}

func (m *InstallerModel) viewConfig() string {
	title := lipgloss.NewStyle().Bold(true).Render("Configuration [5/6]")
	checkbox := func(b bool) string {
		if b {
			return "[✓]"
		}
		return "[ ]"
	}

	lines := []string{
		fmt.Sprintf("  Persistence size: %d GB", m.persistGB),
		fmt.Sprintf("  Auto-login:       %s", checkbox(m.autoLogin)),
		fmt.Sprintf("  SSH server:       %s", checkbox(m.sshEnabled)),
	}

	content := ""
	for i, line := range lines {
		if i == m.cursor {
			content += lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Render(" >"+line[1:]) + "\n"
		} else {
			content += line + "\n"
		}
	}

	return fmt.Sprintf("\n%s\n\n%s\n  Use ←→ to change, Space to toggle\n         [ Enter ]  [ Esc Back ]  [ q Quit ]\n", title, content)
}

func (m *InstallerModel) viewConfirm() string {
	title := lipgloss.NewStyle().Bold(true).Render("Review & Confirm [6/6]")

	var selected ModelEntry
	if m.modelCursor < len(m.models) {
		selected = m.models[m.modelCursor]
	}

	var selectedDev Device
	if m.cursor < len(m.devices) {
		selectedDev = m.devices[m.cursor]
	}

	summary := fmt.Sprintf(`  ISO:         %s
  Device:      %s (%.1f GB %s)
  Model:       %s (%s)
  Persistence: %d GB
  Auto-login:  %v

  ⚠ This will DESTROY all data on %s

         [ Enter to Install ]  [ Esc Back ]  [ q Quit ]`,
		m.isoPath,
		selectedDev.Path, selectedDev.SizeGB, selectedDev.Model,
		selected.Name, FormatSizeMB(selected.SizeMB),
		m.persistGB,
		m.autoLogin,
		selectedDev.Path)

	return fmt.Sprintf("\n%s\n\n%s\n", title, summary)
}

func (m *InstallerModel) viewProgress() string {
	title := lipgloss.NewStyle().Bold(true).Render("Installing Think-Thumb...")
	return fmt.Sprintf("\n%s\n\n  Installation in progress...\n  (not yet implemented)\n", title)
}

func (m *InstallerModel) viewDone() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10")).Render("✓ Installation Complete!")
	return fmt.Sprintf(`
%s

  Think-Thumb has been installed successfully.

  Next steps:
    1. Safely eject USB drive
    2. Boot target machine from USB
    3. Think-Thumb TUI starts automatically

         [ Enter to Finish ]  [ q to Quit ]
`, title)
}

// Screen returns the current screen.
func (m *InstallerModel) Screen() Screen {
	return m.screen
}
