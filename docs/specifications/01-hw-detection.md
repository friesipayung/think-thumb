# Specification: Hardware Detection

> Component: `internal/hw/`
> Phase: 1
> Responsible for detecting machine specs at boot

## Purpose

Detect hardware capabilities on the target machine to auto-configure optimal LLM settings.

## Detection Strategy: Layered Detection

All detection uses 3 tiers based on dependency availability. Higher tiers override lower tier data when available.

```
Tier 1 — Kernel Only (always available, zero deps)
  ├── /proc/cpuinfo, /proc/meminfo
  ├── /sys/bus/pci/devices/*/vendor + class
  ├── /sys/class/net/
  └── lsblk

Tier 2 — Kernel Modules (driver loaded, optional)
  ├── /sys/class/drm/card*/device/mem_info_vram_total  (amdgpu)
  ├── /proc/driver/nvidia/version                       (nvidia)
  └── readlink /sys/class/drm/card*/device/driver

Tier 3 — Userspace Tools (optional packages)
  ├── nvidia-smi        → NVIDIA VRAM, model, utilization
  ├── vulkaninfo        → Vulkan capability confirmation
  └── clinfo            → OpenCL capability confirmation
```

### Graceful Degradation Rules

| Scenario | Behavior |
|---|---|
| Tier 1 PCI scan finds GPU vendor | Report vendor + PCI device ID, model from PCI ID DB |
| Tier 2 driver sysfs not available | VRAM = 0, set `vram_known: false` |
| Tier 3 `nvidia-smi` not found | Use Tier 1 PCI data, set `detection_tier: 1` |
| Tier 3 `vulkaninfo` not found | Check `libvulkan.so` in standard paths, else `vulkan: unknown` |
| Tier 3 `clinfo` not found | Check `libOpenCL.so` in standard paths, else `opencl: unknown` |
| All tiers fail for GPU | GPU list empty, not an error |

**Key principle**: Detection never fails the boot. Missing tools = unknown capability, not false capability.

## Alpine ISO Package Dependencies

Packages required in `mkimg.thinkthumb.sh` for detection to work:

```
# Tier 1 — always installed (part of alpine-base)
procps              # /proc parsing utilities
util-linux          # lsblk
coreutils           # basic tools

# Tier 2 — kernel modules (loaded by default with linux-lts)
# amdgpu, i915, nouveau are in kernel — no extra packages

# Tier 3 — optional detection tools
vulkan-tools        # vulkaninfo
clinfo              # opencl info
pciutils            # lspci (backup PCI detection)
mesa-dri-gallium    # AMD/Intel DRI + OpenGL
vulkan-loader       # libvulkan.so (runtime)
```

### NVIDIA Note

NVIDIA proprietary drivers (`nvidia-smi`) are NOT bundled in the ISO. Detection falls back to Tier 1 PCI scan. Post-install, user can install drivers if GPU detected:

```
# After boot, if NVIDIA GPU detected via PCI:
apk add nvidia-driver nvidia-tools
# Then re-run: thumbcli hw-detect --refresh
```

## Data Model

```go
type Spec struct {
    CPU      CPUSpec      `json:"cpu"`
    RAM      RAMSpec      `json:"ram"`
    GPU      []GPUSpec    `json:"gpu"`
    Storage  StorageSpec  `json:"storage"`
    Network  NetworkSpec  `json:"network"`
}

type CPUSpec struct {
    Model      string   `json:"model"`        // "Intel i7-8750H"
    Vendor     string   `json:"vendor"`        // "Intel", "AMD", "ARM"
    Cores      int      `json:"cores"`         // physical cores
    Threads    int      `json:"threads"`       // logical cores
    Arch       string   `json:"arch"`          // "x86_64", "aarch64"
    Flags      []string `json:"flags"`         // ["avx2", "fma", "sse4_2"]
    Score      string   `json:"score"`         // "low", "medium", "high"
}

type RAMSpec struct {
    TotalGB     float64 `json:"total_gb"`
    AvailableGB float64 `json:"available_gb"`
    SwapGB      float64 `json:"swap_gb"`
}

type GPUSpec struct {
    Vendor        string  `json:"vendor"`         // "nvidia", "amd", "intel"
    Model         string  `json:"model"`          // "GTX 1060"
    PCIVendorID   string  `json:"pci_vendor_id"`  // "0x10de"
    PCIDeviceID   string  `json:"pci_device_id"`  // "0x1c20"
    VRAMGB        float64 `json:"vram_gb"`        // 6.0 (0 if unknown)
    VRAMKnown     bool    `json:"vram_known"`     // false = driver/tool not available
    Driver        string  `json:"driver"`         // "nouveau", "nvidia", "amdgpu", ""
    DriverLoaded  bool    `json:"driver_loaded"`  // kernel module loaded?
    Vulkan        string  `json:"vulkan"`         // "true", "false", "unknown"
    OpenCL        string  `json:"opencl"`         // "true", "false", "unknown"
    DetectionTier int     `json:"detection_tier"` // 1, 2, or 3
}

type StorageSpec struct {
    Device    string  `json:"device"`     // "/dev/sdb"
    TotalGB   float64 `json:"total_gb"`
    FreeGB    float64 `json:"free_gb"`
    Mount     string  `json:"mount"`      // "/media/usb"
    IsUSB     bool    `json:"is_usb"`
    Speed     string  `json:"speed"`      // "USB2", "USB3"
}

type NetworkSpec struct {
    WiFiAdapters []Adapter `json:"wifi_adapters"`
    Ethernet     []Adapter `json:"ethernet"`
    Connected    bool      `json:"connected"`
}

type Adapter struct {
    Name    string `json:"name"`    // "wlan0"
    MAC     string `json:"mac"`
    Driver  string `json:"driver"`
}
```

## Detection Methods

### CPU (Tier 1)
- **Source**: `/proc/cpuinfo`
- Parse: model name, cpu cores, siblings, flags
- Score heuristic: cores × clock_speed → low/medium/high

### RAM (Tier 1)
- **Source**: `/proc/meminfo`
- Parse: MemTotal, MemAvailable, SwapTotal

### GPU — Tier 1: PCI Scan (always available)

```
Scan: /sys/bus/pci/devices/*/vendor + class
Filter: class code 0x0300xx (VGA compatible controller)
Vendor map:
  0x10de → nvidia
  0x1002 → amd
  0x8086 → intel
Model: lookup PCI device ID in embedded PCI ID database
       (bundled pci.ids.gz from hwdata package)
```

Falls back to `lspci -nn -d ::0300` if sysfs parsing fails.

### GPU — Tier 2: Driver Sysfs (needs kernel module)

| Vendor | Method |
|---|---|
| NVIDIA | `/proc/driver/nvidia/version` exists → driver loaded |
| AMD | `/sys/class/drm/card*/device/mem_info_vram_total` → VRAM in bytes |
| Intel | `/sys/class/drm/card*/device/vendor` confirms 0x8086 (iGPU, no VRAM) |
| All | `readlink /sys/class/drm/card*/device/driver` → driver name |

### GPU — Tier 3: Userspace Tools (optional packages)

| Tool | Package | Detects |
|---|---|---|
| `nvidia-smi --query-gpu=name,memory.total --format=csv,noheader` | nvidia-tools | NVIDIA model + VRAM exact |
| `vulkaninfo --summary 2>/dev/null` | vulkan-tools | Vulkan ICD available |
| `clinfo --brief 2>/dev/null` | clinfo | OpenCL platforms available |

**Fallback when Tier 3 tool missing**:
- Check `find /usr/lib /usr/lib64 -name "libvulkan.so*" 2>/dev/null` → vulkan = "true"/"unknown"
- Check `find /usr/lib /usr/lib64 -name "libOpenCL.so*" 2>/dev/null` → opencl = "true"/"unknown"

### Storage (Tier 1)
- **Source**: `lsblk -o NAME,SIZE,MOUNTPOINT,RM,TRAN`
- USB detection: `TRAN=usb` or `/sys/block/sdX/removable=1`
- Speed: check `/sys/bus/usb/devices/*/speed`

### Network (Tier 1)
- **Source**: `/sys/class/net/` enumeration
- WiFi: check `/sys/class/net/wlan0/wireless` exists
- Driver: readlink `/sys/class/net/*/device/driver`

## Interface

```go
// Public API
func Detect() (*Spec, error)
func DetectCPU() (*CPUSpec, error)
func DetectRAM() (*RAMSpec, error)
func DetectGPU() ([]GPUSpec, error)
func DetectStorage() (*StorageSpec, error)
func DetectNetwork() (*NetworkSpec, error)

// Tier-aware detection
func DetectGPUWithTier() ([]GPUSpec, []DetectionWarning, error)

type DetectionWarning struct {
    Component string `json:"component"` // "gpu:vulkan"
    Message   string `json:"message"`   // "vulkaninfo not found, install vulkan-tools"
    Tier      int    `json:"tier"`      // which tier was missing
    Package   string `json:"package"`   // "vulkan-tools"
}
```

## Output Example

```json
{
  "gpu": [
    {
      "vendor": "nvidia",
      "model": "GTX 1060",
      "pci_vendor_id": "0x10de",
      "pci_device_id": "0x1c20",
      "vram_gb": 0,
      "vram_known": false,
      "driver": "",
      "driver_loaded": false,
      "vulkan": "unknown",
      "opencl": "unknown",
      "detection_tier": 1
    }
  ]
}
```

With warnings:
```json
{
  "warnings": [
    {"component": "gpu:nvidia", "message": "nvidia-smi not found, VRAM unknown", "tier": 3, "package": "nvidia-tools"},
    {"component": "gpu:vulkan", "message": "vulkaninfo not found", "tier": 3, "package": "vulkan-tools"},
    {"component": "gpu:opencl", "message": "clinfo not found", "tier": 3, "package": "clinfo"}
  ]
}
```

## Error Handling

- Missing sysfs entries → skip that tier, try next
- PCI ID not in database → model = "Unknown <vendor> GPU"
- nvidia-smi not found → use Tier 1 PCI data, VRAM unknown
- vulkaninfo/clinfo not found → check .so library existence, else "unknown"
- All detection is best-effort; never fail the boot
- Warnings list tells user what to install for full detection

## Config Generator Integration

When `detection_tier < 3` for any GPU:
- Config generator logs recommendation: "For optimal config, install: vulkan-tools clinfo"
- If VRAM unknown → conservative config (assume low VRAM, use Q4_K_M quant)
- If Vulkan unknown → don't enable Vulkan acceleration in Ollama config
- Post-install: `thumbcli hw-detect --refresh` re-runs with full Tier 3 if tools installed later

## Testing

- Mock `/proc/cpuinfo`, `/proc/meminfo` files
- Mock `/sys/bus/pci/devices/` entries with vendor + class
- Mock `/sys/class/drm/` entries
- Table-driven tests for each tier combination
- Test graceful degradation: Tier 1 only, Tier 1+2, all tiers
- Test PCI ID database lookup (known IDs + unknown IDs)
