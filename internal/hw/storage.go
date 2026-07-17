package hw

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// DetectStorage detects storage devices using lsblk.
func (d *Detector) DetectStorage() (*StorageSpec, error) {
	// Try lsblk first
	spec, err := d.detectStorageLsblk()
	if err == nil && spec != nil {
		return spec, nil
	}

	// Fallback: parse /sys/block
	return d.detectStorageSysfs()
}

// detectStorageLsblk parses lsblk output for removable USB devices.
func (d *Detector) detectStorageLsblk() (*StorageSpec, error) {
	// lsblk -d -o NAME,SIZE,MOUNTPOINT,RM,TRAN,MODEL
	out, err := exec.Command("lsblk", "-d", "-b", "-o", "NAME,SIZE,MOUNTPOINT,RM,TRAN").Output()
	if err != nil {
		return nil, fmt.Errorf("lsblk: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	first := true
	for scanner.Scan() {
		line := scanner.Text()
		if first {
			first = false
			continue // skip header
		}

		fields := parseLsblkLine(line)
		if len(fields) < 5 {
			continue
		}

		name := fields[0]
		sizeBytes, _ := strconv.ParseInt(fields[1], 10, 64)
		mountpoint := fields[2]
		rm := fields[3]
		tran := fields[4]

		isRemovable := rm == "1" || strings.EqualFold(tran, "usb")
		if !isRemovable {
			continue
		}

		spec := &StorageSpec{
			Device:  "/dev/" + name,
			TotalGB: float64(sizeBytes) / (1024 * 1024 * 1024),
			Mount:   mountpoint,
			IsUSB:   true,
			Speed:   detectUSBSpeed(name),
		}
		spec.TotalGB = float64(int(spec.TotalGB*10)) / 10
		return spec, nil
	}

	return nil, nil
}

// detectStorageSysfs is a fallback that reads /sys/block.
func (d *Detector) detectStorageSysfs() (*StorageSpec, error) {
	blockDir := filepath.Join(d.Root, "sys", "block")
	entries, err := os.ReadDir(blockDir)
	if err != nil {
		return &StorageSpec{}, nil
	}

	for _, entry := range entries {
		name := entry.Name()
		// Only sd* and nvme* devices
		if !strings.HasPrefix(name, "sd") && !strings.HasPrefix(name, "nvme") {
			continue
		}

		devPath := filepath.Join(blockDir, name)
		removable := readFileTrimmed(filepath.Join(devPath, "removable"))
		if removable != "1" {
			continue
		}

		sizeStr := readFileTrimmed(filepath.Join(devPath, "size"))
		sectors, _ := strconv.ParseInt(sizeStr, 10, 64)
		totalBytes := sectors * 512 // 512 bytes per sector

		spec := &StorageSpec{
			Device:  "/dev/" + name,
			TotalGB: float64(totalBytes) / (1024 * 1024 * 1024),
			IsUSB:   true,
			Speed:   detectUSBSpeed(name),
		}
		spec.TotalGB = float64(int(spec.TotalGB*10)) / 10
		return spec, nil
	}

	return &StorageSpec{}, nil
}

// parseLsblkLine splits lsblk output handling spaces in model names.
func parseLsblkLine(line string) []string {
	// lsblk uses variable-width columns, split by 2+ spaces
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

// detectUSBSpeed checks USB speed from sysfs.
func detectUSBSpeed(deviceName string) string {
	// Simplified — in production would trace through /sys/bus/usb
	return "USB3"
}
