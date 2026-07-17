# Phase 1: Hardware Detection & Auto-Configuration

> Detect machine specs at boot. Auto-select optimal Gemma 4 E2B config.

## Goals

- Detect CPU, RAM, GPU/VRAM, storage, network adapters
- Generate optimal LLM config based on detected specs
- Write config to `/etc/think-thumb/model.conf`
- Provide JSON + human-readable output

## Tasks

### 1.1 Hardware Detection (`internal/hw/`)

- [ ] `detect.go` — CPU detection (model, cores, threads, arch, flags like AVX2/FMA)
- [ ] `memory.go` — RAM detection (total, available via /proc/meminfo)
- [ ] `gpu.go` — GPU detection:
  - NVIDIA: parse `nvidia-smi` or `/proc/driver/nvidia/version` + PCI scan
  - AMD: parse `/sys/class/drm/card*/device/` + `radeontop`
  - Intel: PCI scan for iGPU
  - Vulkan: check `vulkaninfo` availability
  - VRAM: from sysfs or vendor tools
- [ ] `storage.go` — USB device detection (size, free space, mount point)
- [ ] `network.go` — WiFi/Ethernet adapter enumeration (via /sys/class/net)
- [ ] `spec.go` — `Spec` struct aggregating all detection results
- [ ] `detect_test.go` — Unit tests with mock /proc, /sys data

### 1.2 Config Generator (`internal/config/`)

- [ ] `generator.go` — Decision tree: RAM/GPU → model + quant + ctx + gpu_layers
- [ ] `model.go` — Model registry (available GGUF models, sizes, capabilities)
- [ ] `config.go` — Config struct + TOML serialization
- [ ] `writer.go` — Write `/etc/think-thumb/model.conf`
- [ ] `generator_test.go` — Table-driven tests for all RAM/GPU combos

### 1.3 CLI Interface (`cmd/thumbcli/`)

- [ ] `hw-detect` subcommand — run detection, print JSON + summary
- [ ] `config-gen` subcommand — generate model.conf from detected specs
- [ ] `--json` / `--human` output flags

## Config Decision Matrix (implemented in generator)

| RAM | GPU VRAM | Model | Quant | GPU Layers | Context |
|---|---|---|---|---|---|
| <6GB | any | gemma4:e2b-it-qat | QAT | 0 | 2048 |
| 6-8GB | any | gemma4:e2b-it-qat | QAT | 0 | 4096 |
| 8-10GB | <4GB | gemma4:e2b | Q4_K_M | 0 | 8192 |
| 8-10GB | ≥4GB | gemma4:e2b | Q4_K_M | all | 8192 |
| 10-12GB | any | gemma4:e2b | Q4_K_M | all | 32768 |
| 12-16GB | any | gemma4:e4b | QAT | all | 32768 |
| 16GB+ | any | gemma4:12b | Q4_K_M | all | 32768 |

## Output Format

```json
{
  "cpu": {"model": "Intel i7-8750H", "cores": 6, "threads": 12, "flags": ["avx2","fma"]},
  "ram": {"total_gb": 16.0, "available_gb": 14.2},
  "gpu": {"vendor": "nvidia", "model": "GTX 1060", "vram_gb": 6.0, "vulkan": true},
  "storage": {"usb_size_gb": 32.0, "usb_free_gb": 24.5},
  "network": {"wifi": ["wlan0"], "ethernet": ["eth0"]},
  "recommended_config": {
    "model": "gemma4:e2b",
    "quant": "Q4_K_M",
    "context": 8192,
    "gpu_layers": "all",
    "thinking": true,
    "multimodal": true
  }
}
```

## Acceptance Criteria

- `thumbcli hw-detect` runs on real hardware, outputs valid JSON
- Config generator covers all matrix rows with correct model/quant selection
- Unit tests pass with mock /proc, /sys data
- Config file is valid TOML, parseable by Ollama client

## Dependencies

- Phase 0 (scaffolding)

## Estimated Effort

~3-4 days
