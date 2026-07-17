package hw

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Known PCI GPU vendor IDs.
const (
	PCIVendorNVIDIA = "0x10de"
	PCIVendorAMD    = "0x1002"
	PCIVendorIntel  = "0x8086"
)

// VGA compatible controller PCI class code prefix.
const pciClassVGA = "0x0300"

// DetectGPU detects GPUs using the 3-tier strategy.
func (d *Detector) DetectGPU() ([]GPUSpec, []DetectionWarning, error) {
	var warnings []DetectionWarning

	// Tier 1: PCI scan (always available)
	gpus, err := d.detectGPUPCI()
	if err != nil {
		return nil, nil, fmt.Errorf("tier1 pci scan: %w", err)
	}

	// Tier 2: Driver sysfs
	d.detectGPUDriver(gpus)

	// Tier 3: Userspace tools
	warns := d.detectGPUTools(gpus)
	warnings = append(warnings, warns...)

	return gpus, warnings, nil
}

// detectGPUPCI scans /sys/bus/pci/devices for VGA controllers (Tier 1).
func (d *Detector) detectGPUPCI() ([]GPUSpec, error) {
	pciDir := filepath.Join(d.Root, "sys", "bus", "pci", "devices")
	entries, err := os.ReadDir(pciDir)
	if err != nil {
		// No PCI bus — not an error (e.g. ARM without PCI)
		return nil, nil
	}

	var gpus []GPUSpec
	for _, entry := range entries {
		devPath := filepath.Join(pciDir, entry.Name())

		vendorID := readFileTrimmed(filepath.Join(devPath, "vendor"))
		classID := readFileTrimmed(filepath.Join(devPath, "class"))

		// Filter: VGA compatible controller (class 0x0300xx)
		if !strings.HasPrefix(classID, pciClassVGA) {
			continue
		}

		deviceID := readFileTrimmed(filepath.Join(devPath, "device"))

		gpu := GPUSpec{
			PCIVendorID:   vendorID,
			PCIDeviceID:   deviceID,
			Vendor:        pciVendorToName(vendorID),
			Model:         "Unknown GPU",
			VRAMGB:        0,
			VRAMKnown:     false,
			Vulkan:        "unknown",
			OpenCL:        "unknown",
			DetectionTier: 1,
		}

		// Try to get model name from subsystem or uevent
		gpu.Model = d.lookupGPUModel(devPath, vendorID, deviceID)

		gpus = append(gpus, gpu)
	}

	return gpus, nil
}

// detectGPUDriver checks driver sysfs entries (Tier 2).
func (d *Detector) detectGPUDriver(gpus []GPUSpec) {
	drmDir := filepath.Join(d.Root, "sys", "class", "drm")
	entries, err := os.ReadDir(drmDir)
	if err != nil {
		return
	}

	for i := range gpus {
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "card") || strings.Contains(entry.Name(), "-") {
				continue
			}

			cardPath := filepath.Join(drmDir, entry.Name(), "device")
			vendor := readFileTrimmed(filepath.Join(cardPath, "vendor"))
			if vendor != gpus[i].PCIVendorID {
				continue
			}

			// Driver link
			driverLink := filepath.Join(cardPath, "driver")
			if target, err := os.Readlink(driverLink); err == nil {
				gpus[i].Driver = filepath.Base(target)
				gpus[i].DriverLoaded = true
				gpus[i].DetectionTier = 2
			}

			// AMD VRAM from sysfs
			if gpus[i].PCIVendorID == PCIVendorAMD {
				vramStr := readFileTrimmed(filepath.Join(cardPath, "mem_info_vram_total"))
				if vramBytes, err := strconv.ParseInt(vramStr, 10, 64); err == nil && vramBytes > 0 {
					gpus[i].VRAMGB = float64(vramBytes) / (1024 * 1024 * 1024)
					gpus[i].VRAMGB = float64(int(gpus[i].VRAMGB*10)) / 10
					gpus[i].VRAMKnown = true
				}
			}

			// NVIDIA driver version file
			if gpus[i].PCIVendorID == PCIVendorNVIDIA {
				nvidiaVersionPath := filepath.Join(d.Root, "proc", "driver", "nvidia", "version")
				if _, err := os.Stat(nvidiaVersionPath); err == nil {
					gpus[i].Driver = "nvidia"
					gpus[i].DriverLoaded = true
					gpus[i].DetectionTier = 2
				}
			}

			break
		}
	}
}

// detectGPUTools checks for nvidia-smi, vulkaninfo, clinfo (Tier 3).
func (d *Detector) detectGPUTools(gpus []GPUSpec) []DetectionWarning {
	var warnings []DetectionWarning

	for i := range gpus {
		// NVIDIA: nvidia-smi
		if gpus[i].PCIVendorID == PCIVendorNVIDIA {
			if output, err := exec.Command("nvidia-smi", "--query-gpu=name,memory.total", "--format=csv,noheader,nounits").Output(); err == nil {
				parts := strings.SplitN(strings.TrimSpace(string(output)), ",", 2)
				if len(parts) >= 1 {
					gpus[i].Model = strings.TrimSpace(parts[0])
				}
				if len(parts) >= 2 {
					if mb, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64); err == nil {
						gpus[i].VRAMGB = float64(int(mb/1024*10)) / 10
						gpus[i].VRAMKnown = true
					}
				}
				gpus[i].DetectionTier = 3
			} else {
				warnings = append(warnings, DetectionWarning{
					Component: "gpu:nvidia",
					Message:   "nvidia-smi not found, VRAM unknown",
					Tier:      3,
					Package:   "nvidia-tools",
				})
			}
		}

		// Vulkan check
		vulkanStatus := checkCapability("vulkaninfo", "libvulkan.so")
		gpus[i].Vulkan = vulkanStatus
		if vulkanStatus == "unknown" {
			warnings = append(warnings, DetectionWarning{
				Component: "gpu:vulkan",
				Message:   "vulkaninfo not found, install vulkan-tools",
				Tier:      3,
				Package:   "vulkan-tools",
			})
		}

		// OpenCL check
		openclStatus := checkCapability("clinfo", "libOpenCL.so")
		gpus[i].OpenCL = openclStatus
		if openclStatus == "unknown" {
			warnings = append(warnings, DetectionWarning{
				Component: "gpu:opencl",
				Message:   "clinfo not found, install clinfo",
				Tier:      3,
				Package:   "clinfo",
			})
		}
	}

	return warnings
}

// lookupGPUModel tries to determine the GPU model from sysfs.
func (d *Detector) lookupGPUModel(devPath, vendorID, deviceID string) string {
	// Try subsystem/device for product name
	product := readFileTrimmed(filepath.Join(devPath, "subsystem_device"))
	if product != "" && product != "0x0000" {
		return pciVendorToName(vendorID) + " GPU (" + deviceID + ")"
	}
	return pciVendorToName(vendorID) + " GPU"
}

// pciVendorToName maps PCI vendor ID to human-readable name.
func pciVendorToName(vendorID string) string {
	switch vendorID {
	case PCIVendorNVIDIA:
		return "NVIDIA"
	case PCIVendorAMD:
		return "AMD"
	case PCIVendorIntel:
		return "Intel"
	default:
		return vendorID
	}
}

// checkCapability checks if a command exists or a .so library exists.
func checkCapability(command, libName string) string {
	if _, err := exec.LookPath(command); err == nil {
		return "true"
	}
	// Check for .so in standard paths
	libPaths := []string{"/usr/lib", "/usr/lib64", "/lib", "/lib64"}
	for _, p := range libPaths {
		matches, _ := filepath.Glob(filepath.Join(p, libName+"*"))
		if len(matches) > 0 {
			return "true"
		}
	}
	return "unknown"
}

// readFileTrimmed reads a single-line sysfs file and trims whitespace.
func readFileTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
