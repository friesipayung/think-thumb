// Package hw provides hardware detection for Think-Thumb.
//
// Uses a 3-tier detection strategy:
//   - Tier 1: Kernel-only (PCI scan, /proc, /sys) — always available
//   - Tier 2: Kernel modules (driver sysfs) — optional
//   - Tier 3: Userspace tools (nvidia-smi, vulkaninfo, clinfo) — optional
//
// Detection never fails; missing capabilities are reported as "unknown".
package hw

// Spec holds the full hardware specification of a machine.
type Spec struct {
	CPU     CPUSpec     `json:"cpu"`
	RAM     RAMSpec     `json:"ram"`
	GPU     []GPUSpec   `json:"gpu"`
	Storage StorageSpec `json:"storage"`
	Network NetworkSpec `json:"network"`
}

// CPUSpec describes CPU capabilities.
type CPUSpec struct {
	Model   string   `json:"model"`
	Vendor  string   `json:"vendor"`
	Cores   int      `json:"cores"`
	Threads int      `json:"threads"`
	Arch    string   `json:"arch"`
	Flags   []string `json:"flags"`
	Score   string   `json:"score"`
}

// RAMSpec describes memory availability.
type RAMSpec struct {
	TotalGB     float64 `json:"total_gb"`
	AvailableGB float64 `json:"available_gb"`
	SwapGB      float64 `json:"swap_gb"`
}

// GPUSpec describes a detected GPU with tier-aware fields.
type GPUSpec struct {
	Vendor        string  `json:"vendor"`
	Model         string  `json:"model"`
	PCIVendorID   string  `json:"pci_vendor_id"`
	PCIDeviceID   string  `json:"pci_device_id"`
	VRAMGB        float64 `json:"vram_gb"`
	VRAMKnown     bool    `json:"vram_known"`
	Driver        string  `json:"driver"`
	DriverLoaded  bool    `json:"driver_loaded"`
	Vulkan        string  `json:"vulkan"`
	OpenCL        string  `json:"opencl"`
	DetectionTier int     `json:"detection_tier"`
}

// StorageSpec describes storage device.
type StorageSpec struct {
	Device  string  `json:"device"`
	TotalGB float64 `json:"total_gb"`
	FreeGB  float64 `json:"free_gb"`
	Mount   string  `json:"mount"`
	IsUSB   bool    `json:"is_usb"`
	Speed   string  `json:"speed"`
}

// NetworkSpec describes network interfaces.
type NetworkSpec struct {
	WiFiAdapters []Adapter `json:"wifi_adapters"`
	Ethernet     []Adapter `json:"ethernet"`
	Connected    bool      `json:"connected"`
}

// Adapter describes a network adapter.
type Adapter struct {
	Name   string `json:"name"`
	MAC    string `json:"mac"`
	Driver string `json:"driver"`
}

// DetectionWarning reports a missing tool or capability.
type DetectionWarning struct {
	Component string `json:"component"`
	Message   string `json:"message"`
	Tier      int    `json:"tier"`
	Package   string `json:"package"`
}

// Detect runs full hardware detection using all available tiers.
func Detect() (*Spec, []DetectionWarning, error) {
	// TODO: implement
	return &Spec{}, nil, nil
}

// DetectCPU detects CPU specifications from /proc/cpuinfo.
func DetectCPU() (*CPUSpec, error) {
	// TODO: implement
	return &CPUSpec{}, nil
}

// DetectRAM detects memory from /proc/meminfo.
func DetectRAM() (*RAMSpec, error) {
	// TODO: implement
	return &RAMSpec{}, nil
}

// DetectGPU detects GPUs using the 3-tier strategy.
func DetectGPU() ([]GPUSpec, []DetectionWarning, error) {
	// TODO: implement
	return nil, nil, nil
}

// DetectStorage detects storage devices from lsblk.
func DetectStorage() (*StorageSpec, error) {
	// TODO: implement
	return &StorageSpec{}, nil
}

// DetectNetwork detects network interfaces from /sys/class/net.
func DetectNetwork() (*NetworkSpec, error) {
	// TODO: implement
	return &NetworkSpec{}, nil
}
