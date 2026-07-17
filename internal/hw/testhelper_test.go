package hw

import (
	"os"
	"path/filepath"
	"testing"
)

// setupMockFS creates a mock filesystem structure for testing.
func setupMockFS(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	// Mock /proc/cpuinfo
	procDir := filepath.Join(root, "proc")
	if err := os.MkdirAll(procDir, 0o755); err != nil {
		t.Fatal(err)
	}

	cpuinfo := `processor	: 0
vendor_id	: GenuineIntel
model name	: Intel(R) Core(TM) i7-8750H CPU @ 2.20GHz
cpu MHz		: 2200.000
cpu cores	: 6
siblings	: 12
flags		: fpu vme de pse tsc msr pae mce cx8 apic sep mtrr pge mca cmov pat pse36 clflush dts acpi mmx fxsr sse sse2 ss ht tm pbe syscall nx rdtscp lm constant_tsc arch_perfmon pebs bts rep_good nopl xtopology nonstop_tsc cpuid aperfmperf pni pclmulqdq dtes64 monitor ds_cpl vmx est tm2 ssse3 sdbg fma cx16 xtpr pdcm pcid sse4_1 sse4_2 x2apic movbe popcnt tsc_deadline_timer aes xsave avx f16c rdrand lahf_lm abm 3dnowprefetch cpuid_fault epb invpcid_single ssbd ibrs ibpb stibp tpr_shadow vnmi flexpriority ept vpid ept_ad fsgsbase tsc_adjust bmi1 avx2 smep bmi2 erms invpcid xsaveopt dtherm ida arat pln pts md_clear flush_lmd

processor	: 1
vendor_id	: GenuineIntel
model name	: Intel(R) Core(TM) i7-8750H CPU @ 2.20GHz
cpu MHz		: 2200.000
cpu cores	: 6
siblings	: 12
`
	if err := os.WriteFile(filepath.Join(procDir, "cpuinfo"), []byte(cpuinfo), 0o644); err != nil {
		t.Fatal(err)
	}

	// Mock /proc/meminfo
	meminfo := `MemTotal:       16384000 kB
MemFree:         2048000 kB
MemAvailable:    8192000 kB
SwapTotal:       2048000 kB
SwapFree:        2048000 kB
Buffers:          512000 kB
Cached:          4096000 kB
`
	if err := os.WriteFile(filepath.Join(procDir, "meminfo"), []byte(meminfo), 0o644); err != nil {
		t.Fatal(err)
	}

	// Mock /sys/bus/pci/devices (NVIDIA GPU)
	pciDev := filepath.Join(root, "sys", "bus", "pci", "devices", "0000:01:00.0")
	if err := os.MkdirAll(pciDev, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(pciDev, "vendor"), "0x10de\n")
	writeFile(t, filepath.Join(pciDev, "device"), "0x1c20\n")
	writeFile(t, filepath.Join(pciDev, "class"), "0x030000\n")
	writeFile(t, filepath.Join(pciDev, "subsystem_device"), "0x11c0\n")

	// Mock /sys/class/drm (no driver loaded)
	drmDir := filepath.Join(root, "sys", "class", "drm")
	if err := os.MkdirAll(filepath.Join(drmDir, "card0", "device"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(drmDir, "card0", "device", "vendor"), "0x10de\n")

	// Mock /sys/block (no removable devices)
	blockDir := filepath.Join(root, "sys", "block", "sda")
	if err := os.MkdirAll(blockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(blockDir, "removable"), "0\n")
	writeFile(t, filepath.Join(blockDir, "size"), "1000000000\n")

	// Mock /sys/class/net
	netDir := filepath.Join(root, "sys", "class", "net")
	if err := os.MkdirAll(filepath.Join(netDir, "eth0", "device", "driver"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(netDir, "eth0", "address"), "aa:bb:cc:dd:ee:ff\n")

	if err := os.MkdirAll(filepath.Join(netDir, "wlan0", "wireless"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(netDir, "wlan0", "address"), "11:22:33:44:55:66\n")

	return root
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
