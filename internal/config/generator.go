package config

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/friesipayung/think-thumb/internal/hw"
)

// ModelConfig is the generated model configuration.
type ModelConfig struct {
	Name          string `toml:"name"`
	Quantization  string `toml:"quantization"`
	ContextLength int    `toml:"context_length"`
	GPULayers     string `toml:"gpu_layers"`
	Thinking      bool   `toml:"thinking"`
	Multimodal    bool   `toml:"multimodal"`
}

// OllamaRuntimeConfig is the Ollama server configuration.
type OllamaRuntimeConfig struct {
	Host           string `toml:"host"`
	Port           int    `toml:"port"`
	NumParallel    int    `toml:"num_parallel"`
	FlashAttention bool   `toml:"flash_attention"`
	KeepAlive      string `toml:"keep_alive"`
}

// SamplingConfig is the LLM sampling configuration.
type SamplingConfig struct {
	Temperature float64 `toml:"temperature"`
	TopP        float64 `toml:"top_p"`
	TopK        int     `toml:"top_k"`
}

// HardwareReport is the detected hardware info stored in config.
type HardwareReport struct {
	DetectedAt string  `toml:"detected_at"`
	CPUScore   string  `toml:"cpu_score"`
	RAMGB      float64 `toml:"ram_gb"`
	GPUVRAMGB  float64 `toml:"gpu_vram_gb"`
}

// GeneratedConfig is the full generated configuration.
type GeneratedConfig struct {
	Hardware HardwareReport    `toml:"hardware"`
	Model    ModelConfig       `toml:"model"`
	Ollama   OllamaRuntimeConfig `toml:"ollama"`
	Sampling  SamplingConfig   `toml:"sampling"`
}

// ConfigRule defines a hardware-to-config mapping rule.
type ConfigRule struct {
	MinRAMGB    float64
	MaxRAMGB    float64
	MinVRAMGB   float64
	Model       string
	Quant       string
	GPULayers   string
	Context     int
	Description string
}

// Rules is the decision matrix for model configuration.
var Rules = []ConfigRule{
	{0, 6, 0, "gemma4:e2b-it-qat", "QAT", "0", 2048, "Low RAM, CPU only"},
	{6, 8, 0, "gemma4:e2b-it-qat", "QAT", "0", 4096, "Medium RAM, CPU only"},
	{8, 10, 4, "gemma4:e2b", "Q4_K_M", "all", 8192, "Good RAM + GPU"},
	{8, 10, 0, "gemma4:e2b", "Q4_K_M", "0", 8192, "Good RAM, CPU only"},
	{10, 12, 0, "gemma4:e2b", "Q4_K_M", "all", 32768, "10GB+ with GPU offload"},
	{12, 16, 0, "gemma4:e2b", "Q4_K_M", "all", 32768, "12GB+ can use larger context"},
	{16, 999, 0, "gemma4:12b", "Q4_K_M", "all", 32768, "16GB+ best quality"},
}

// Generate produces an optimal configuration from detected hardware.
func Generate(spec *hw.Spec, warnings []hw.DetectionWarning) *GeneratedConfig {
	bestGPU := pickBestGPU(spec.GPU)
	totalRAM := spec.RAM.TotalGB
	vramGB := 0.0
	if bestGPU != nil {
		vramGB = bestGPU.VRAMGB
	}

	rule := matchRule(totalRAM, vramGB, bestGPU)

	cfg := &GeneratedConfig{
		Hardware: HardwareReport{
			DetectedAt: time.Now().UTC().Format(time.RFC3339),
			CPUScore:   spec.CPU.Score,
			RAMGB:      totalRAM,
			GPUVRAMGB:  vramGB,
		},
		Model: ModelConfig{
			Name:          rule.Model,
			Quantization:  rule.Quant,
			ContextLength: rule.Context,
			GPULayers:     rule.GPULayers,
			Thinking:      true,
			Multimodal:    true,
		},
		Ollama: OllamaRuntimeConfig{
			Host:           "127.0.0.1",
			Port:           11434,
			NumParallel:    1,
			FlashAttention: bestGPU != nil && bestGPU.DriverLoaded,
			KeepAlive:      "5m",
		},
		Sampling: SamplingConfig{
			Temperature: 1.0,
			TopP:        0.95,
			TopK:        64,
		},
	}

	return cfg
}

// pickBestGPU returns the GPU with the most VRAM, or nil if none.
func pickBestGPU(gpus []hw.GPUSpec) *hw.GPUSpec {
	if len(gpus) == 0 {
		return nil
	}
	best := &gpus[0]
	for i := 1; i < len(gpus); i++ {
		if gpus[i].VRAMGB > best.VRAMGB {
			best = &gpus[i]
		}
	}
	return best
}

// matchRule finds the best matching config rule for the hardware.
func matchRule(ramGB, vramGB float64, gpu *hw.GPUSpec) ConfigRule {
	for _, rule := range Rules {
		if ramGB < rule.MinRAMGB || ramGB >= rule.MaxRAMGB {
			continue
		}
		// VRAM check: rule.MinVRAMGB == 0 means "any/no GPU"
		if rule.MinVRAMGB > 0 && vramGB < rule.MinVRAMGB {
			continue
		}
		return rule
	}
	// Fallback: lowest tier
	return Rules[0]
}

// WriteConfig writes a GeneratedConfig to a TOML file.
func WriteConfig(cfg *GeneratedConfig, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()
	return toml.NewEncoder(f).Encode(cfg)
}

// ReadConfig reads a GeneratedConfig from a TOML file.
func ReadConfig(path string) (*GeneratedConfig, error) {
	cfg := &GeneratedConfig{}
	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return cfg, nil
}

// Validate checks a generated config and returns warnings.
func Validate(cfg *GeneratedConfig) []string {
	var warnings []string

	if cfg.Model.Name == "" {
		warnings = append(warnings, "model name is empty")
	}
	if cfg.Model.ContextLength <= 0 {
		warnings = append(warnings, "context_length must be positive")
	}
	if cfg.Hardware.RAMGB > 0 && cfg.Hardware.RAMGB < 2 {
		warnings = append(warnings, "RAM < 2GB, performance will be poor")
	}
	if cfg.Model.GPULayers == "all" && cfg.Hardware.GPUVRAMGB == 0 {
		warnings = append(warnings, "gpu_layers=all but no GPU VRAM detected")
	}
	if cfg.Sampling.Temperature < 0 || cfg.Sampling.Temperature > 2 {
		warnings = append(warnings, "temperature should be between 0 and 2")
	}
	if cfg.Ollama.Port <= 0 {
		warnings = append(warnings, "ollama port is invalid")
	}

	return warnings
}
