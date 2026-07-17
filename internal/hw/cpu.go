package hw

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// DetectCPU parses /proc/cpuinfo to detect CPU specifications.
func (d *Detector) DetectCPU() (*CPUSpec, error) {
	path := filepath.Join(d.Root, "proc", "cpuinfo")
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	cpu := &CPUSpec{
		Arch: runtime.GOARCH,
	}

	var cpuFreqMHz float64
	seenProcessors := make(map[int]bool)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch {
		case key == "model name" || key == "Hardware":
			if cpu.Model == "" {
				cpu.Model = val
			}
		case key == "vendor_id":
			if cpu.Vendor == "" {
				cpu.Vendor = parseCPUVendor(val)
			}
		case key == "cpu cores":
			if v, err := strconv.Atoi(val); err == nil {
				cpu.Cores = v
			}
		case key == "siblings":
			if v, err := strconv.Atoi(val); err == nil {
				cpu.Threads = v
			}
		case key == "flags":
			cpu.Flags = parseCPUFlags(val)
		case key == "cpu MHz":
			if v, err := strconv.ParseFloat(val, 64); err == nil {
				cpuFreqMHz = v
			}
		case key == "processor":
			if v, err := strconv.Atoi(val); err == nil {
				seenProcessors[v] = true
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading cpuinfo: %w", err)
	}

	// Fallback: if cores/siblings not parsed, use processor count
	if cpu.Threads == 0 {
		cpu.Threads = len(seenProcessors)
	}
	if cpu.Cores == 0 {
		cpu.Cores = cpu.Threads
	}

	cpu.Score = scoreCPU(cpu.Cores, cpuFreqMHz)

	return cpu, nil
}

// parseCPUVendor normalizes vendor strings.
func parseCPUVendor(raw string) string {
	switch {
	case strings.Contains(raw, "Intel"):
		return "Intel"
	case strings.Contains(raw, "AMD"):
		return "AMD"
	case strings.Contains(raw, "ARM"):
		return "ARM"
	default:
		return raw
	}
}

// parseCPUFlags extracts relevant CPU flags.
func parseCPUFlags(flagsStr string) []string {
	relevant := []string{
		"avx", "avx2", "avx512f",
		"sse4_1", "sse4_2",
		"fma", "f16c",
		"neon", "asimd",
	}
	allFlags := strings.Fields(flagsStr)
	flagSet := make(map[string]bool)
	for _, f := range allFlags {
		flagSet[f] = true
	}

	var result []string
	for _, r := range relevant {
		if flagSet[r] {
			result = append(result, r)
		}
	}
	return result
}

// scoreCPU rates CPU capability based on cores and clock speed.
func scoreCPU(cores int, freqMHz float64) string {
	// If freq unknown, estimate from cores alone
	if freqMHz <= 0 {
		switch {
		case cores >= 8:
			return "high"
		case cores >= 4:
			return "medium"
		default:
			return "low"
		}
	}

	score := float64(cores) * freqMHz / 1000 // GHz×cores
	switch {
	case score >= 20:
		return "high"
	case score >= 8:
		return "medium"
	default:
		return "low"
	}
}
