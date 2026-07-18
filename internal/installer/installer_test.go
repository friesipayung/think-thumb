package installer

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDefaultModels(t *testing.T) {
	if len(DefaultModels) == 0 {
		t.Fatal("DefaultModels is empty")
	}
	for _, m := range DefaultModels {
		if m.Name == "" {
			t.Error("model name is empty")
		}
		if m.SizeMB <= 0 {
			t.Errorf("model %s has invalid size: %d", m.Name, m.SizeMB)
		}
		if m.Quant == "" {
			t.Errorf("model %s has empty quant", m.Name)
		}
		if m.SpeedRating < 1 || m.SpeedRating > 5 {
			t.Errorf("model %s has invalid speed rating: %d", m.Name, m.SpeedRating)
		}
	}
}

func TestSpeedStars(t *testing.T) {
	tests := []struct {
		rating int
		want   string
	}{
		{5, "★★★★★"},
		{3, "★★★☆☆"},
		{1, "★☆☆☆☆"},
		{0, "☆☆☆☆☆"},
	}
	for _, tt := range tests {
		got := SpeedStars(tt.rating)
		if got != tt.want {
			t.Errorf("SpeedStars(%d) = %q, want %q", tt.rating, got, tt.want)
		}
	}
}

func TestFormatSizeMB(t *testing.T) {
	tests := []struct {
		mb   int
		want string
	}{
		{500, "500 MB"},
		{1400, "1.4 GB"},
		{100, "100 MB"},
		{2500, "2.5 GB"},
	}
	for _, tt := range tests {
		got := FormatSizeMB(tt.mb)
		if got != tt.want {
			t.Errorf("FormatSizeMB(%d) = %q, want %q", tt.mb, got, tt.want)
		}
	}
}

func TestRecommendModel(t *testing.T) {
	tests := []struct {
		ramGB  float64
		expect string
	}{
		{16, "gemma4:e2b"},
		{8, "gemma4:e2b"},
		{4, "gemma4:e2b"},
		{2, "gemma4:e2b"},
		{1, "qwen3:1.7b"},
	}
	for _, tt := range tests {
		got := RecommendModel(tt.ramGB)
		if got.Name != tt.expect {
			t.Errorf("RecommendModel(%.0f) = %q, want %q", tt.ramGB, got.Name, tt.expect)
		}
	}
}

func TestValidateDeviceNonexistent(t *testing.T) {
	checks := ValidateDevice("/dev/nonexistent999")
	// is_block_device and is_removable should fail
	// not_system_disk and min_size may pass (device doesn't exist = not system disk, size 0)
	for _, c := range checks {
		if c.Name == "is_block_device" && c.Passed {
			t.Error("is_block_device should fail for nonexistent device")
		}
		if c.Name == "is_removable" && c.Passed {
			t.Error("is_removable should fail for nonexistent device")
		}
	}
}

func TestAllPassed(t *testing.T) {
	allPass := []SafetyCheck{
		{Name: "a", Passed: true},
		{Name: "b", Passed: true},
	}
	if !AllPassed(allPass) {
		t.Error("AllPassed should return true when all pass")
	}

	oneFail := []SafetyCheck{
		{Name: "a", Passed: true},
		{Name: "b", Passed: false},
	}
	if AllPassed(oneFail) {
		t.Error("AllPassed should return false when one fails")
	}
}

func TestFormatPartitionLayout(t *testing.T) {
	layout := FormatPartitionLayout("/dev/sdb", 4, 32)
	if layout == "" {
		t.Fatal("FormatPartitionLayout returned empty")
	}
	if !contains(layout, "sdb1") {
		t.Error("layout should contain sdb1")
	}
	if !contains(layout, "4 GB") {
		t.Error("layout should contain 4 GB persistence")
	}
}

func TestInstallerModelInit(t *testing.T) {
	m := NewInstaller()
	if m.Screen() != ScreenWelcome {
		t.Errorf("initial screen = %d, want ScreenWelcome(%d)", m.Screen(), ScreenWelcome)
	}
}

func TestInstallerWindowSize(t *testing.T) {
	m := NewInstaller()
	model, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	inst := model.(*InstallerModel)
	if !inst.ready {
		t.Error("should be ready after WindowSize")
	}
}

func TestInstallerScreenFlow(t *testing.T) {
	m := NewInstaller()
	m.width = 80
	m.height = 24
	m.ready = true

	// Welcome → ISO
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = model.(*InstallerModel)
	if m.Screen() != ScreenISO {
		t.Errorf("after enter: screen = %d, want ScreenISO(%d)", m.Screen(), ScreenISO)
	}

	// ISO → Device (select first option)
	model, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = model.(*InstallerModel)
	if m.Screen() != ScreenDevice {
		t.Errorf("after iso enter: screen = %d, want ScreenDevice(%d)", m.Screen(), ScreenDevice)
	}

	// Back to ISO
	model, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = model.(*InstallerModel)
	if m.Screen() != ScreenISO {
		t.Errorf("after esc: screen = %d, want ScreenISO(%d)", m.Screen(), ScreenISO)
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
