package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	sidebarWidth = 20
	statusHeight = 1
)

// App is the main Bubbletea model that hosts all views.
type App struct {
	state   ViewState
	width   int
	height  int
	sidebar SidebarModel
	status  StatusModel
	theme   Theme
	ready   bool
}

// NewApp creates a new TUI application.
func NewApp(theme Theme) *App {
	return &App{
		state: ViewAgent,
		theme: theme,
		sidebar: SidebarModel{
			Items: DefaultSidebarItems(),
			Theme: theme,
			Width: sidebarWidth,
		},
		status: StatusModel{
			Theme: theme,
			WiFi:  "disconnected",
		},
	}
}

// Init implements tea.Model.
func (a *App) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.ready = true
		a.resize(msg.Width, msg.Height)
		return a, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "1":
			a.switchView(ViewAgent)
		case "2":
			a.switchView(ViewFiles)
		case "3":
			a.switchView(ViewConfig)
		case "4":
			a.switchView(ViewWifi)
		case "tab":
			a.sidebar.CycleNext()
			a.state = a.sidebar.ActiveView()
		case "shift+tab":
			a.sidebar.CyclePrev()
			a.state = a.sidebar.ActiveView()
		}
	}

	return a, nil
}

// View implements tea.Model.
func (a *App) View() string {
	if !a.ready {
		return "Initializing..."
	}

	mainWidth := a.width - sidebarWidth - 2
	mainHeight := a.height - statusHeight - 1

	if mainWidth < 1 {
		mainWidth = 1
	}
	if mainHeight < 1 {
		mainHeight = 1
	}

	// Main panel placeholder
	mainStyle := lipgloss.NewStyle().
		Width(mainWidth).
		Height(mainHeight).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(a.theme.Border).
		Padding(1)

	mainContent := a.viewTitle(a.state) + "\n\n" + a.viewPlaceholder(a.state)
	main := mainStyle.Render(mainContent)

	// Sidebar
	a.sidebar.Height = mainHeight + statusHeight
	sidebar := a.sidebar.View()

	// Status
	a.status.Width = a.width
	status := a.status.View()

	// Layout: sidebar + main on top, status on bottom
	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
	return lipgloss.JoinVertical(lipgloss.Left, body, status)
}

func (a *App) switchView(view ViewState) {
	a.state = view
	a.sidebar.SetActiveByView(view)
}

func (a *App) resize(w, h int) {
	mainWidth := w - sidebarWidth - 2
	if mainWidth < 1 {
		mainWidth = 1
	}
	mainHeight := h - statusHeight - 1
	if mainHeight < 1 {
		mainHeight = 1
	}
	a.sidebar.Height = mainHeight + statusHeight
	a.status.Width = w
}

func (a *App) viewTitle(view ViewState) string {
 titles := map[ViewState]string{
		ViewLogin:  "Login",
		ViewAgent:  "Agent",
		ViewFiles:  "Files",
		ViewConfig: "Configuration",
		ViewWifi:   "WiFi",
	}
	title := titles[view]
	style := lipgloss.NewStyle().
		Foreground(a.theme.Primary).
		Bold(true).
		MarginBottom(1)
	return style.Render(title)
}

func (a *App) viewPlaceholder(view ViewState) string {
	placeholders := map[ViewState]string{
		ViewLogin:  "Login form will appear here",
		ViewAgent:  "Chat with your AI assistant",
		ViewFiles:  "Browse and manage files",
		ViewConfig: "Configure Think-Thumb settings",
		ViewWifi:   "Connect to WiFi networks",
	}
	return placeholders[view]
}

// State returns the current view state.
func (a *App) State() ViewState {
	return a.state
}

// Theme returns the app theme.
func (a *App) Theme() Theme {
	return a.theme
}
