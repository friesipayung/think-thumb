package tools

import "testing"

func TestRegistryRegisterAndGet(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry() returned nil")
	}

	// Register a mock tool
	r.Register(&mockTool{name: "test"})

	got, ok := r.Get("test")
	if !ok {
		t.Fatal("Get('test') not found")
	}
	if got.Name() != "test" {
		t.Errorf("Name() = %q, want %q", got.Name(), "test")
	}
}

func TestRegistryList(t *testing.T) {
	r := NewRegistry()
	r.Register(&mockTool{name: "a"})
	r.Register(&mockTool{name: "b"})

	list := r.List()
	if len(list) != 2 {
		t.Errorf("List() len = %d, want 2", len(list))
	}
}

func TestRegistryGetMissing(t *testing.T) {
	r := NewRegistry()
	_, ok := r.Get("nonexistent")
	if ok {
		t.Error("Get('nonexistent') should return false")
	}
}

type mockTool struct {
	name string
}

func (m *mockTool) Name() string             { return m.name }
func (m *mockTool) Description() string       { return "mock tool" }
func (m *mockTool) Parameters() map[string]any { return nil }
func (m *mockTool) Execute(args map[string]any) (string, error) { return "ok", nil }
