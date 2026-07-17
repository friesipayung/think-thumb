package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/friesipayung/think-thumb/internal/hw"
)

func TestGenerateLowRAMNoGPU(t *testing.T) {
	spec := &hw.Spec{
		RAM: hw.RAMSpec{TotalGB: 4.0},
		CPU: hw.CPUSpec{Score: "low"},
	}

	cfg := Generate(spec, nil)

	if cfg.Model.Name != "gemma4:e2b-it-qat" {
		t.Errorf("Model.Name = %q, want %q", cfg.Model.Name, "gemma4:e2b-it-qat")
	}
	if cfg.Model.GPULayers != "0" {
		t.Errorf("GPULayers = %q, want %q", cfg.Model.GPULayers, "0")
	}
	if cfg.Model.ContextLength != 2048 {
		t.Errorf("ContextLength = %d, want 2048", cfg.Model.ContextLength)
	}
	if cfg.Hardware.RAMGB != 4.0 {
		t.Errorf("Hardware.RAMGB = %.1f, want 4.0", cfg.Hardware.RAMGB)
	}
}

func TestGenerateMediumRAM(t *testing.T) {
	spec := &hw.Spec{
		RAM: hw.RAMSpec{TotalGB: 7.5},
		CPU: hw.CPUSpec{Score: "medium"},
	}

	cfg := Generate(spec, nil)

	if cfg.Model.Name != "gemma4:e2b-it-qat" {
		t.Errorf("Model.Name = %q, want %q", cfg.Model.Name, "gemma4:e2b-it-qat")
	}
	if cfg.Model.ContextLength != 4096 {
		t.Errorf("ContextLength = %d, want 4096", cfg.Model.ContextLength)
	}
}

func TestGenerateGoodRAMWithGPU(t *testing.T) {
	spec := &hw.Spec{
		RAM: hw.RAMSpec{TotalGB: 9.0},
		CPU: hw.CPUSpec{Score: "medium"},
		GPU: []hw.GPUSpec{
			{Vendor: "NVIDIA", VRAMGB: 6.0, VRAMKnown: true, DriverLoaded: true},
		},
	}

	cfg := Generate(spec, nil)

	if cfg.Model.Name != "gemma4:e2b" {
		t.Errorf("Model.Name = %q, want %q", cfg.Model.Name, "gemma4:e2b")
	}
	if cfg.Model.GPULayers != "all" {
		t.Errorf("GPULayers = %q, want %q", cfg.Model.GPULayers, "all")
	}
	if cfg.Model.ContextLength != 8192 {
		t.Errorf("ContextLength = %d, want 8192", cfg.Model.ContextLength)
	}
	if !cfg.Ollama.FlashAttention {
		t.Error("FlashAttention should be true when GPU driver loaded")
	}
}

func TestGenerateHighRAM(t *testing.T) {
	spec := &hw.Spec{
		RAM: hw.RAMSpec{TotalGB: 16.0},
		CPU: hw.CPUSpec{Score: "high"},
	}

	cfg := Generate(spec, nil)

	if cfg.Model.Name != "gemma4:12b" {
		t.Errorf("Model.Name = %q, want %q", cfg.Model.Name, "gemma4:12b")
	}
	if cfg.Model.ContextLength != 32768 {
		t.Errorf("ContextLength = %d, want 32768", cfg.Model.ContextLength)
	}
}

func TestGenerate12GBRAM(t *testing.T) {
	spec := &hw.Spec{
		RAM: hw.RAMSpec{TotalGB: 12.0},
		CPU: hw.CPUSpec{Score: "high"},
	}

	cfg := Generate(spec, nil)

	if cfg.Model.Name != "gemma4:e2b" {
		t.Errorf("Model.Name = %q, want %q", cfg.Model.Name, "gemma4:e2b")
	}
	if cfg.Model.ContextLength != 32768 {
		t.Errorf("ContextLength = %d, want 32768", cfg.Model.ContextLength)
	}
}

func TestGenerateDefaults(t *testing.T) {
	spec := &hw.Spec{RAM: hw.RAMSpec{TotalGB: 8.0}}
	cfg := Generate(spec, nil)

	if cfg.Ollama.Host != "127.0.0.1" {
		t.Errorf("Ollama.Host = %q, want %q", cfg.Ollama.Host, "127.0.0.1")
	}
	if cfg.Ollama.Port != 11434 {
		t.Errorf("Ollama.Port = %d, want 11434", cfg.Ollama.Port)
	}
	if cfg.Sampling.Temperature != 1.0 {
		t.Errorf("Temperature = %.1f, want 1.0", cfg.Sampling.Temperature)
	}
	if cfg.Sampling.TopP != 0.95 {
		t.Errorf("TopP = %.2f, want 0.95", cfg.Sampling.TopP)
	}
	if !cfg.Model.Thinking {
		t.Error("Thinking should be true by default")
	}
	if !cfg.Model.Multimodal {
		t.Error("Multimodal should be true by default")
	}
}

func TestPickBestGPU(t *testing.T) {
	tests := []struct {
		name    string
		gpus    []hw.GPUSpec
		wantNil bool
		wantVRAM float64
	}{
		{"no GPUs", nil, true, 0},
		{"single", []hw.GPUSpec{{VRAMGB: 6.0}}, false, 6.0},
		{"pick best", []hw.GPUSpec{{VRAMGB: 4.0}, {VRAMGB: 8.0}}, false, 8.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pickBestGPU(tt.gpus)
			if tt.wantNil {
				if got != nil {
					t.Error("expected nil, got non-nil")
				}
				return
			}
			if got == nil {
				t.Fatal("expected non-nil, got nil")
			}
			if got.VRAMGB != tt.wantVRAM {
				t.Errorf("VRAMGB = %.1f, want %.1f", got.VRAMGB, tt.wantVRAM)
			}
		})
	}
}

func TestWriteAndReadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "model.conf")

	cfg := &GeneratedConfig{
		Hardware: HardwareReport{
			DetectedAt: "2026-01-01T00:00:00Z",
			CPUScore:   "medium",
			RAMGB:      8.0,
		},
		Model: ModelConfig{
			Name:          "gemma4:e2b",
			Quantization:  "Q4_K_M",
			ContextLength: 8192,
			GPULayers:     "0",
		},
		Ollama: OllamaRuntimeConfig{
			Host: "127.0.0.1",
			Port: 11434,
		},
	}

	// Write
	if err := WriteConfig(cfg, path); err != nil {
		t.Fatalf("WriteConfig() error: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}

	// Read back
	got, err := ReadConfig(path)
	if err != nil {
		t.Fatalf("ReadConfig() error: %v", err)
	}

	if got.Model.Name != "gemma4:e2b" {
		t.Errorf("Model.Name = %q, want %q", got.Model.Name, "gemma4:e2b")
	}
	if got.Model.ContextLength != 8192 {
		t.Errorf("ContextLength = %d, want 8192", got.Model.ContextLength)
	}
	if got.Hardware.RAMGB != 8.0 {
		t.Errorf("RAMGB = %.1f, want 8.0", got.Hardware.RAMGB)
	}
}

func TestReadConfigBadPath(t *testing.T) {
	_, err := ReadConfig("/nonexistent/path/model.conf")
	if err == nil {
		t.Error("ReadConfig() should error on nonexistent path")
	}
}

func TestValidateValid(t *testing.T) {
	cfg := &GeneratedConfig{
		Model: ModelConfig{
			Name:          "gemma4:e2b",
			ContextLength: 8192,
			GPULayers:     "0",
		},
		Hardware: HardwareReport{RAMGB: 8.0},
		Ollama:   OllamaRuntimeConfig{Port: 11434},
		Sampling:  SamplingConfig{Temperature: 0.7},
	}

	warnings := Validate(cfg)
	if len(warnings) != 0 {
		t.Errorf("Validate() returned %d warnings for valid config: %v", len(warnings), warnings)
	}
}

func TestValidateMissingModel(t *testing.T) {
	cfg := &GeneratedConfig{
		Model:    ModelConfig{ContextLength: 2048},
		Ollama:   OllamaRuntimeConfig{Port: 11434},
		Sampling:  SamplingConfig{Temperature: 0.7},
	}

	warnings := Validate(cfg)
	found := false
	for _, w := range warnings {
		if w == "model name is empty" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'model name is empty' warning, got: %v", warnings)
	}
}

func TestValidateLowRAM(t *testing.T) {
	cfg := &GeneratedConfig{
		Model:    ModelConfig{Name: "gemma4:e2b", ContextLength: 2048},
		Hardware: HardwareReport{RAMGB: 1.5},
		Ollama:   OllamaRuntimeConfig{Port: 11434},
		Sampling:  SamplingConfig{Temperature: 0.7},
	}

	warnings := Validate(cfg)
	found := false
	for _, w := range warnings {
		if w == "RAM < 2GB, performance will be poor" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected low RAM warning, got: %v", warnings)
	}
}

func TestValidateGPUMismatch(t *testing.T) {
	cfg := &GeneratedConfig{
		Model:    ModelConfig{Name: "gemma4:e2b", ContextLength: 2048, GPULayers: "all"},
		Hardware: HardwareReport{RAMGB: 8.0, GPUVRAMGB: 0},
		Ollama:   OllamaRuntimeConfig{Port: 11434},
		Sampling:  SamplingConfig{Temperature: 0.7},
	}

	warnings := Validate(cfg)
	found := false
	for _, w := range warnings {
		if w == "gpu_layers=all but no GPU VRAM detected" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected GPU mismatch warning, got: %v", warnings)
	}
}
