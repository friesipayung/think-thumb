# Specification: Hardware Detection

> Component: `internal/hw/`
> Phase: 1
> Responsible for detecting machine specs at boot

## Purpose

Detect hardware capabilities on the target machine to auto-configure optimal LLM settings.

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
    Vendor  string  `json:"vendor"`   // "nvidia", "amd", "intel"
    Model   string  `json:"model"`    // "GTX 1060"
    VRAMGB  float64 `json:"vram_gb"`  // 6.0
    Driver  string  `json:"driver"`   // "nouveau", "nvidia", "amdgpu"
    Vulkan  bool    `json:"vulkan"`
    OpenCL  bool    `json:"opencl"`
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

### CPU
- **Source**: `/proc/cpuinfo`
- Parse: model name, cpu cores, siblings, flags
- Score heuristic: cores × clock_speed → low/medium/high

### RAM
- **Source**: `/proc/meminfo`
- Parse: MemTotal, MemAvailable, SwapTotal

### GPU
- **NVIDIA**: `/proc/driver/nvidia/version` + `nvidia-smi --query-gpu=name,memory.total --format=csv`
- **AMD**: `/sys/class/drm/card*/device/vendor` (0x1002) + `/sys/class/drm/card*/device/mem_info_vram_total`
- **Intel iGPU**: PCI scan `/sys/bus/pci/devices/*/vendor` (0x8086) + class 0x0300xx
- **Vulkan**: `vulkaninfo --summary` availability
- **OpenCL**: `clinfo` availability

### Storage
- **Source**: `lsblk -o NAME,SIZE,MOUNTPOINT,RM,TRAN`
- USB detection: `TRAN=usb` or `/sys/block/sdX/removable=1`
- Speed: check `/sys/bus/usb/devices/*/speed`

### Network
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
```

## Error Handling

- Missing files → skip detection, log warning, return zero value
- nvidia-smi not found → GPU list empty (not an error)
- All detection is best-effort; never fail the boot

## Testing

- Mock `/proc/cpuinfo`, `/proc/meminfo` files
- Mock `/sys/class/drm/` entries
- Table-driven tests for GPU detection heuristics
