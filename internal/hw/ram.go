package hw

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DetectRAM parses /proc/meminfo to detect memory specifications.
func (d *Detector) DetectRAM() (*RAMSpec, error) {
	path := filepath.Join(d.Root, "proc", "meminfo")
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	ram := &RAMSpec{}
	fields := make(map[string]float64)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		valStr := strings.TrimSpace(parts[1])

		// Value is in kB, parse the number
		valParts := strings.Fields(valStr)
		if len(valParts) == 0 {
			continue
		}
		kb, err := strconv.ParseFloat(valParts[0], 64)
		if err != nil {
			continue
		}
		fields[key] = kb
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading meminfo: %w", err)
	}

	if v, ok := fields["MemTotal"]; ok {
		ram.TotalGB = kBToGB(v)
	}
	if v, ok := fields["MemAvailable"]; ok {
		ram.AvailableGB = kBToGB(v)
	}
	if v, ok := fields["SwapTotal"]; ok {
		ram.SwapGB = kBToGB(v)
	}

	return ram, nil
}

// kBToGB converts kilobytes to gigabytes (rounded to 2 decimal places).
func kBToGB(kb float64) float64 {
	gb := kb / 1024 / 1024
	return float64(int(gb*100)) / 100
}
