package config

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}
	if cfg.Ollama.Host == "" {
		t.Error("default Ollama host is empty")
	}
	if cfg.Model.Name == "" {
		t.Error("default model name is empty")
	}
	if cfg.Agent.Temperature == 0 {
		t.Error("default temperature is 0")
	}
}
