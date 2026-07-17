package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestThemeByName(t *testing.T) {
	tests := []struct {
		name     string
		wantName string
	}{
		{"catppuccin", "catppuccin"},
		{"dracula", "dracula"},
		{"unknown", "catppuccin"}, // defaults to catppuccin
	}
	for _, tt := range tests {
		got := ThemeByName(tt.name)
		if got.Name != tt.wantName {
			t.Errorf("ThemeByName(%q).Name = %q, want %q", tt.name, got.Name, tt.wantName)
		}
	}
}

func TestThemeColors(t *testing.T) {
	th := CatppuccinMocha
	if th.Primary == "" {
		t.Error("Primary is empty")
	}
	if th.BG == "" {
		t.Error("BG is empty")
	}
	if th.Error == "" {
		t.Error("Error is empty")
	}
}

func TestSidebarCycleNext(t *testing.T) {
	s := SidebarModel{
		Items:  DefaultSidebarItems(),
		Active: 0,
	}

	s.CycleNext()
	if s.Active != 1 {
		t.Errorf("After CycleNext: Active = %d, want 1", s.Active)
	}

	s.CycleNext()
	if s.Active != 2 {
		t.Errorf("After 2nd CycleNext: Active = %d, want 2", s.Active)
	}

	// Wrap around
	s.Active = len(s.Items) - 1
	s.CycleNext()
	if s.Active != 0 {
		t.Errorf("After wrap: Active = %d, want 0", s.Active)
	}
}

func TestSidebarCyclePrev(t *testing.T) {
	s := SidebarModel{
		Items:  DefaultSidebarItems(),
		Active: 0,
	}

	s.CyclePrev()
	if s.Active != len(s.Items)-1 {
		t.Errorf("After CyclePrev from 0: Active = %d, want %d", s.Active, len(s.Items)-1)
	}
}

func TestSidebarSetActiveByView(t *testing.T) {
	s := SidebarModel{Items: DefaultSidebarItems()}

	s.SetActiveByView(ViewFiles)
	if s.Active != 1 {
		t.Errorf("SetActiveByView(ViewFiles): Active = %d, want 1", s.Active)
	}

	s.SetActiveByView(ViewWifi)
	if s.Active != 3 {
		t.Errorf("SetActiveByView(ViewWifi): Active = %d, want 3", s.Active)
	}
}

func TestSidebarActiveView(t *testing.T) {
	s := SidebarModel{Items: DefaultSidebarItems(), Active: 2}
	if s.ActiveView() != ViewConfig {
		t.Errorf("ActiveView() = %d, want %d", s.ActiveView(), ViewConfig)
	}
}

func TestSidebarViewRenders(t *testing.T) {
	s := SidebarModel{
		Items:  DefaultSidebarItems(),
		Active: 0,
		Width:  20,
		Height: 10,
		Theme:  CatppuccinMocha,
	}

	rendered := s.View()
	if rendered == "" {
		t.Error("Sidebar View() is empty")
	}
	// Should contain "Agent" text
	if !strings.Contains(rendered, "Agent") {
		t.Error("Sidebar should contain 'Agent'")
	}
}

func TestStatusBarView(t *testing.T) {
	s := StatusModel{
		CPU:     45.0,
		RAMUsed: 6.2,
		RAMMax:  16.0,
		GPU:     "GTX 1060",
		WiFi:    "MyNetwork",
		Model:   "gemma4:e2b",
		Theme:   CatppuccinMocha,
		Width:   80,
	}

	rendered := s.View()
	if rendered == "" {
		t.Error("Status View() is empty")
	}
	if !strings.Contains(rendered, "45%") {
		t.Error("Status should contain CPU percentage")
	}
	if !strings.Contains(rendered, "6.2/16GB") {
		t.Error("Status should contain RAM info")
	}
	if !strings.Contains(rendered, "gemma4:e2b") {
		t.Error("Status should contain model name")
	}
}

func TestStatusBarDisconnected(t *testing.T) {
	s := StatusModel{
		Theme: CatppuccinMocha,
		Width: 80,
		WiFi:  "",
	}

	rendered := s.View()
	if !strings.Contains(rendered, "disconnected") {
		t.Error("Status should show 'disconnected' when WiFi is empty")
	}
}

func TestAppInit(t *testing.T) {
	app := NewApp(CatppuccinMocha)
	cmd := app.Init()
	if cmd != nil {
		t.Error("Init() should return nil cmd")
	}
}

func TestAppWindowSize(t *testing.T) {
	app := NewApp(CatppuccinMocha)

	model, cmd := app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if cmd != nil {
		t.Error("WindowSize should not return a cmd")
	}

	a := model.(*App)
	if !a.ready {
		t.Error("App should be ready after WindowSize")
	}
}

func TestAppViewSwitching(t *testing.T) {
	app := NewApp(CatppuccinMocha)
	app.width = 120
	app.height = 40
	app.ready = true

	// Switch to Files via key "2"
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	a := model.(*App)
	if a.State() != ViewFiles {
		t.Errorf("State = %d, want ViewFiles(%d)", a.State(), ViewFiles)
	}

	// Switch to WiFi via key "4"
	model, _ = a.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	a = model.(*App)
	if a.State() != ViewWifi {
		t.Errorf("State = %d, want ViewWifi(%d)", a.State(), ViewWifi)
	}
}

func TestAppTabCycle(t *testing.T) {
	app := NewApp(CatppuccinMocha)
	app.width = 120
	app.height = 40
	app.ready = true

	// Start at Agent (0), Tab → Files (1)
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyTab})
	a := model.(*App)
	if a.State() != ViewFiles {
		t.Errorf("After Tab: State = %d, want ViewFiles(%d)", a.State(), ViewFiles)
	}

	// Shift+Tab → back to Agent
	model, _ = a.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	a = model.(*App)
	if a.State() != ViewAgent {
		t.Errorf("After Shift+Tab: State = %d, want ViewAgent(%d)", a.State(), ViewAgent)
	}
}

func TestAppQuit(t *testing.T) {
	app := NewApp(CatppuccinMocha)
	app.width = 120
	app.height = 40
	app.ready = true

	_, cmd := app.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("Ctrl+C should return a quit cmd")
	}
}

func TestAppViewRendering(t *testing.T) {
	app := NewApp(CatppuccinMocha)
	app.width = 120
	app.height = 40
	app.ready = true

	rendered := app.View()
	if rendered == "" {
		t.Error("View() is empty")
	}
	if !strings.Contains(rendered, "Agent") {
		t.Error("View() should contain 'Agent'")
	}
}

func TestAppViewNotReady(t *testing.T) {
	app := NewApp(CatppuccinMocha)
	rendered := app.View()
	if rendered != "Initializing..." {
		t.Errorf("View() = %q, want %q", rendered, "Initializing...")
	}
}

func TestDefaultSidebarItems(t *testing.T) {
	items := DefaultSidebarItems()
	if len(items) != 4 {
		t.Errorf("len = %d, want 4", len(items))
	}
	views := map[ViewState]bool{
		ViewAgent: false, ViewFiles: false, ViewConfig: false, ViewWifi: false,
	}
	for _, item := range items {
		views[item.View] = true
	}
	for v, found := range views {
		if !found {
			t.Errorf("Missing view %d in sidebar items", v)
		}
	}
}
