package installer

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Device represents a USB storage device.
type Device struct {
	Name     string  // "sdb"
	Path     string  // "/dev/sdb"
	SizeGB   float64
	Model    string
	Removable bool
	USB      bool
}

// SafetyCheck represents a device safety validation.
type SafetyCheck struct {
	Name    string
	Message string
	Passed  bool
}

// DetectDevices returns available USB/removable devices.
func DetectDevices() ([]Device, []Device, error) {
	return detectDevicesFromLsblk()
}

func detectDevicesFromLsblk() ([]Device, []Device, error) {
	// Try lsblk first
	devices, filtered, err := detectFromLsblk()
	if err == nil {
		return devices, filtered, nil
	}
	// Fallback: /sys/block
	return detectFromSysfs()
}

func detectFromLsblk() ([]Device, []Device, error) {
	// Use lsblk -d -b -o NAME,SIZE,MODEL,RM,TRAN
	out, err := runCmd("lsblk", "-d", "-b", "-o", "NAME,SIZE,MODEL,RM,TRAN")
	if err != nil {
		return nil, nil, err
	}

	var devices, filtered []Device
	first := true
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if first {
			first = false
			continue
		}
		fields := parseLsblkLine(line)
		if len(fields) < 5 {
			continue
		}

		name := fields[0]
		if !strings.HasPrefix(name, "sd") && !strings.HasPrefix(name, "nvme") {
			continue
		}

		sizeBytes, _ := strconv.ParseInt(fields[1], 10, 64)
		sizeGB := float64(sizeBytes) / (1024 * 1024 * 1024)
		model := fields[2]
		rm := fields[3]
		tran := fields[4]

		isRemovable := rm == "1"
		isUSB := strings.EqualFold(tran, "usb") || isRemovable

		dev := Device{
			Name:      name,
			Path:      "/dev/" + name,
			SizeGB:    sizeGB,
			Model:     model,
			Removable: isRemovable,
			USB:       isUSB,
		}

		if isUSB && sizeGB >= 8 {
			devices = append(devices, dev)
		} else {
			filtered = append(filtered, dev)
		}
	}
	return devices, filtered, nil
}

func detectFromSysfs() ([]Device, []Device, error) {
	blockDir := "/sys/block"
	entries, err := os.ReadDir(blockDir)
	if err != nil {
		return nil, nil, err
	}

	var devices, filtered []Device
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, "sd") {
			continue
		}

		removable := readFileTrimmed(blockDir + "/" + name + "/removable")
		sizeStr := readFileTrimmed(blockDir + "/" + name + "/size")
		sectors, _ := strconv.ParseInt(sizeStr, 10, 64)
		sizeGB := float64(sectors*512) / (1024 * 1024 * 1024)

		dev := Device{
			Name:      name,
			Path:      "/dev/" + name,
			SizeGB:    sizeGB,
			Removable: removable == "1",
			USB:       removable == "1",
		}

		if dev.USB && sizeGB >= 8 {
			devices = append(devices, dev)
		} else {
			filtered = append(filtered, dev)
		}
	}
	return devices, filtered, nil
}

// ValidateDevice runs safety checks on a device.
func ValidateDevice(device string) []SafetyCheck {
	var checks []SafetyCheck

	// Is block device
	checks = append(checks, SafetyCheck{
		Name:    "is_block_device",
		Message: "Target must be a block device",
		Passed:  isBlockDevice(device),
	})

	// Is removable
	checks = append(checks, SafetyCheck{
		Name:    "is_removable",
		Message: "Target must be a removable device",
		Passed:  isRemovable(device),
	})

	// Not system disk
	checks = append(checks, SafetyCheck{
		Name:    "not_system_disk",
		Message: "Cannot write to disk containing /",
		Passed:  !isSystemDisk(device),
	})

	// Minimum size 8GB
	checks = append(checks, SafetyCheck{
		Name:    "min_size",
		Message: "Device must be at least 8 GB",
		Passed:  deviceSizeGB(device) >= 8,
	})

	return checks
}

// AllPassed returns true if all safety checks passed.
func AllPassed(checks []SafetyCheck) bool {
	for _, c := range checks {
		if !c.Passed {
			return false
		}
	}
	return true
}

func isBlockDevice(device string) bool {
	info, err := os.Stat(device)
	if err != nil {
		return false
	}
	return info.Mode().IsDir() == false
}

func isRemovable(device string) bool {
	name := device
	if idx := strings.LastIndex(device, "/"); idx >= 0 {
		name = device[idx+1:]
	}
	removable := readFileTrimmed("/sys/block/" + name + "/removable")
	return removable == "1"
}

func isSystemDisk(device string) bool {
	name := device
	if idx := strings.LastIndex(device, "/"); idx >= 0 {
		name = device[idx+1:]
	}

	f, err := os.Open("/proc/mounts")
	if err != nil {
		return false
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) < 2 {
			continue
		}
		mountPoint := parts[1]
		if (mountPoint == "/" || mountPoint == "/boot") && strings.Contains(parts[0], name) {
			return true
		}
	}
	return false
}

func deviceSizeGB(device string) float64 {
	name := device
	if idx := strings.LastIndex(device, "/"); idx >= 0 {
		name = device[idx+1:]
	}
	sizeStr := readFileTrimmed("/sys/block/" + name + "/size")
	sectors, _ := strconv.ParseInt(sizeStr, 10, 64)
	return float64(sectors*512) / (1024 * 1024 * 1024)
}

func readFileTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// parseLsblkLine splits lsblk output handling spaces in model names.
func parseLsblkLine(line string) []string {
	var fields []string
	current := ""
	spaceCount := 0

	for _, ch := range line {
		if ch == ' ' {
			spaceCount++
			if spaceCount >= 2 && current != "" {
				fields = append(fields, current)
				current = ""
			}
		} else {
			if spaceCount > 0 && spaceCount < 2 {
				current += strings.Repeat(" ", spaceCount)
			}
			spaceCount = 0
			current += string(ch)
		}
	}
	if current != "" {
		fields = append(fields, current)
	}
	return fields
}

func runCmd(name string, args ...string) (string, error) {
	// Stub — real implementation uses os/exec
	return "", fmt.Errorf("not implemented")
}

// FormatPartitionLayout returns a description of the partition layout.
func FormatPartitionLayout(device string, persistGB int, totalGB float64) string {
	modelsGB := totalGB - 0.05 - 0.3 - float64(persistGB)
	if modelsGB < 0 {
		modelsGB = 0
	}
	name := device
	if idx := strings.LastIndex(device, "/"); idx >= 0 {
		name = device[idx+1:]
	}
	return fmt.Sprintf(`  Partition  Type   Size     Purpose
  ─────────  ─────  ───────  ─────────────────────
  %s1    FAT32  50 MB    EFI bootloader
  %s2    FAT32  300 MB   Boot (kernel+iso)
  %s3    ext4   %d GB    Persistence
  %s4    ext4   %.0f GB   Models`, name, name, name, persistGB, name, modelsGB)
}
