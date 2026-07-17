package hw

import "testing"

func TestDetectCPU(t *testing.T) {
	root := setupMockFS(t)
	d := NewDetectorWithRoot(root)

	cpu, err := d.DetectCPU()
	if err != nil {
		t.Fatalf("DetectCPU() error: %v", err)
	}

	if cpu.Model != "Intel(R) Core(TM) i7-8750H CPU @ 2.20GHz" {
		t.Errorf("Model = %q, want %q", cpu.Model, "Intel(R) Core(TM) i7-8750H CPU @ 2.20GHz")
	}
	if cpu.Vendor != "Intel" {
		t.Errorf("Vendor = %q, want %q", cpu.Vendor, "Intel")
	}
	if cpu.Cores != 6 {
		t.Errorf("Cores = %d, want 6", cpu.Cores)
	}
	if cpu.Threads != 12 {
		t.Errorf("Threads = %d, want 12", cpu.Threads)
	}
	if cpu.Arch == "" {
		t.Error("Arch is empty")
	}
	if cpu.Score == "" {
		t.Error("Score is empty")
	}
	// i7-8750H @ 2.2GHz × 6 cores = 13.2 → medium
	if cpu.Score != "medium" {
		t.Errorf("Score = %q, want %q", cpu.Score, "medium")
	}
	// Should have avx2, fma, sse4_1, sse4_2
	hasAvx2 := false
	for _, f := range cpu.Flags {
		if f == "avx2" {
			hasAvx2 = true
		}
	}
	if !hasAvx2 {
		t.Errorf("Flags missing avx2, got: %v", cpu.Flags)
	}
}

func TestDetectRAM(t *testing.T) {
	root := setupMockFS(t)
	d := NewDetectorWithRoot(root)

	ram, err := d.DetectRAM()
	if err != nil {
		t.Fatalf("DetectRAM() error: %v", err)
	}

	// MemTotal: 16384000 kB → ~15.62 GB
	if ram.TotalGB < 15.0 || ram.TotalGB > 16.0 {
		t.Errorf("TotalGB = %.2f, want ~15.62", ram.TotalGB)
	}
	// MemAvailable: 8192000 kB → ~7.81 GB
	if ram.AvailableGB < 7.0 || ram.AvailableGB > 8.5 {
		t.Errorf("AvailableGB = %.2f, want ~7.81", ram.AvailableGB)
	}
	// SwapTotal: 2048000 kB → ~1.95 GB
	if ram.SwapGB < 1.5 || ram.SwapGB > 2.5 {
		t.Errorf("SwapGB = %.2f, want ~1.95", ram.SwapGB)
	}
}

func TestDetectGPUPCI(t *testing.T) {
	root := setupMockFS(t)
	d := NewDetectorWithRoot(root)

	gpus, warns, err := d.DetectGPU()
	if err != nil {
		t.Fatalf("DetectGPU() error: %v", err)
	}

	if len(gpus) == 0 {
		t.Fatal("DetectGPU() returned no GPUs, want at least 1")
	}

	gpu := gpus[0]
	if gpu.Vendor != "NVIDIA" {
		t.Errorf("Vendor = %q, want %q", gpu.Vendor, "NVIDIA")
	}
	if gpu.PCIVendorID != "0x10de" {
		t.Errorf("PCIVendorID = %q, want %q", gpu.PCIVendorID, "0x10de")
	}
	if gpu.PCIDeviceID != "0x1c20" {
		t.Errorf("PCIDeviceID = %q, want %q", gpu.PCIDeviceID, "0x1c20")
	}
	if gpu.DetectionTier < 1 {
		t.Errorf("DetectionTier = %d, want >= 1", gpu.DetectionTier)
	}
	if gpu.Vulkan == "" {
		t.Error("Vulkan is empty")
	}
	if gpu.OpenCL == "" {
		t.Error("OpenCL is empty")
	}

	// Expect warnings (nvidia-smi, vulkaninfo, clinfo not on test machine)
	if len(warns) == 0 {
		t.Log("No warnings (tools might be installed on this machine)")
	}
}

func TestDetectGPUNoPCI(t *testing.T) {
	root := t.TempDir()
	// No /sys/bus/pci — ARM system without PCI
	d := NewDetectorWithRoot(root)

	gpus, warns, err := d.DetectGPU()
	if err != nil {
		t.Fatalf("DetectGPU() error: %v", err)
	}
	if len(gpus) != 0 {
		t.Errorf("got %d GPUs, want 0 on non-PCI system", len(gpus))
	}
	_ = warns
}

func TestDetectNetwork(t *testing.T) {
	root := setupMockFS(t)
	d := NewDetectorWithRoot(root)

	net, err := d.DetectNetwork()
	if err != nil {
		t.Fatalf("DetectNetwork() error: %v", err)
	}

	if len(net.WiFiAdapters) != 1 {
		t.Errorf("WiFiAdapters = %d, want 1", len(net.WiFiAdapters))
	} else {
		if net.WiFiAdapters[0].Name != "wlan0" {
			t.Errorf("WiFi adapter name = %q, want %q", net.WiFiAdapters[0].Name, "wlan0")
		}
	}

	if len(net.Ethernet) != 1 {
		t.Errorf("Ethernet = %d, want 1", len(net.Ethernet))
	} else {
		if net.Ethernet[0].Name != "eth0" {
			t.Errorf("Ethernet name = %q, want %q", net.Ethernet[0].Name, "eth0")
		}
		if net.Ethernet[0].MAC != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("Ethernet MAC = %q, want %q", net.Ethernet[0].MAC, "aa:bb:cc:dd:ee:ff")
		}
	}
}

func TestDetectFull(t *testing.T) {
	root := setupMockFS(t)
	d := NewDetectorWithRoot(root)

	spec, warns, err := d.Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}
	if spec == nil {
		t.Fatal("Detect() returned nil spec")
	}

	if spec.CPU.Vendor == "" {
		t.Error("CPU Vendor is empty")
	}
	if spec.RAM.TotalGB == 0 {
		t.Error("RAM TotalGB is 0")
	}
	_ = warns
}

func TestScoreCPU(t *testing.T) {
	tests := []struct {
		cores   int
		freqMHz float64
		want    string
	}{
		{2, 1500, "low"},
		{4, 2500, "medium"},  // 4*2.5=10 → medium
		{8, 3000, "high"},    // 8*3=24 → high
		{4, 0, "medium"},     // freq unknown, 4 cores
		{8, 0, "high"},       // freq unknown, 8 cores
		{2, 0, "low"},        // freq unknown, 2 cores
		{16, 3500, "high"},   // 16*3.5=56 → high
	}

	for _, tt := range tests {
		got := scoreCPU(tt.cores, tt.freqMHz)
		if got != tt.want {
			t.Errorf("scoreCPU(%d, %.0f) = %q, want %q", tt.cores, tt.freqMHz, got, tt.want)
		}
	}
}

func TestParseCPUVendor(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"GenuineIntel", "Intel"},
		{"AuthenticAMD", "AMD"},
		{"ARM", "ARM"},
		{"Unknown", "Unknown"},
	}
	for _, tt := range tests {
		got := parseCPUVendor(tt.input)
		if got != tt.want {
			t.Errorf("parseCPUVendor(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParseCPUFlags(t *testing.T) {
	flags := "fpu vme avx2 sse4_2 fma neon"
	got := parseCPUFlags(flags)
	want := map[string]bool{"avx2": true, "sse4_2": true, "fma": true, "neon": true}

	gotMap := make(map[string]bool)
	for _, f := range got {
		gotMap[f] = true
	}
	for w := range want {
		if !gotMap[w] {
			t.Errorf("parseCPUFlags missing %q", w)
		}
	}
}

func TestKbToGB(t *testing.T) {
	tests := []struct {
		kb   float64
		want float64
	}{
		{1048576, 1.0},     // 1 GB
		{16384000, 15.62},  // ~15.62 GB
		{0, 0},
	}
	for _, tt := range tests {
		got := kBToGB(tt.kb)
		if got != tt.want {
			t.Errorf("kBToGB(%.0f) = %.2f, want %.2f", tt.kb, got, tt.want)
		}
	}
}
