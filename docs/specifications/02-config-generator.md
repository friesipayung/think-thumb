# Specification: Config Generator

> Component: `internal/config/`
> Phase: 1
> Generates optimal LLM config from detected hardware

## Purpose

Take hardware `Spec` and produce optimal Ollama + model configuration.

## Decision Matrix

```go
type ConfigRule struct {
    MinRAMGB    float64
    MaxRAMGB    float64
    MinVRAMGB   float64  // 0 = any/no GPU
    Model       string
    Quant       string
    GPULayers   string   // "all", "0", "N"
    Context     int
    Description string
}

var Rules = []ConfigRule{
    {0, 6, 0, "gemma4:e2b-it-qat", "QAT", "0", 2048, "Low RAM, CPU only"},
    {6, 8, 0, "gmma4:e2b-it-qat", "QAT", "0", 4096, "Medium RAM, CPU only"},
    {8, 10, 4, "gemma4:e2b", "Q4_K_M", "all", 8192, "Good RAM + GPU"},
    {8, 10, 0, "gemma4:e2b", "Q4_K_M", "0", 8192, "Good RAM, CPU only"},
    {10, 12, 0, "gemma4:e2b", "Q4_K_M", "all", 32768, "10GB+ with GPU offload"},
    {12, 16, 0, "gmma4:e4b-it-qat", "QAT", "all", 32768, "12GB+ can use larger model"},
    {16, 999, 0, "gemma4:12b", "Q4_K_M", "all", 32768, "16GB+ best quality"},
}
```

## Output Config Format

```toml
# /etc/think-thumb/model.conf
[hardware]
detected_at = "2026-07-18T01:00:00Z"
cpu_score = "medium"
ram_gb = 16.0
gpu_vram_gb = 6.0

[model]
name = "gemma4:e2b"
quantization = "Q4_K_M"
context_length = 8192
gpu_layers = "all"
thinking = true
multimodal = true

[ollama]
host = "127.0.0.1"
port = 11434
num_parallel = 1
flash_attention = true
keep_alive = "5m"

[sampling]
temperature = 1.0
top_p = 0.95
top_k = 64

[tui]
theme = "catppuccin"
auto_login = false
default_view = "agent"
```

## Interface

```go
func Generate(hw *hw.Spec) *Config
func WriteConfig(cfg *Config, path string) error
func ReadConfig(path string) (*Config, error)
func Validate(cfg *Config) []string  // returns warnings
```

## Edge Cases

- RAM between rule boundaries → use lower tier (conservative)
- Multiple GPUs → use best one (highest VRAM)
- No GPU → set gpu_layers = "0", skip Vulkan
- ARM CPU → disable AVX-dependent optimizations
- Swap available → don't count swap as RAM
