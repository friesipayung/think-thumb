package hw

import "fmt"

// Detector performs hardware detection with configurable root paths for testing.
type Detector struct {
	// Root is the filesystem root ("/" in production, mock dir in tests).
	Root string
}

// NewDetector creates a detector that reads from the real filesystem.
func NewDetector() *Detector {
	return &Detector{Root: "/"}
}

// NewDetectorWithRoot creates a detector reading from a custom root (for testing).
func NewDetectorWithRoot(root string) *Detector {
	return &Detector{Root: root}
}

// Detect runs all detection and returns the full spec plus warnings.
func (d *Detector) Detect() (*Spec, []DetectionWarning, error) {
	spec := &Spec{}
	var warnings []DetectionWarning

	cpu, err := d.DetectCPU()
	if err != nil {
		return nil, nil, fmt.Errorf("cpu detection: %w", err)
	}
	spec.CPU = *cpu

	ram, err := d.DetectRAM()
	if err != nil {
		return nil, nil, fmt.Errorf("ram detection: %w", err)
	}
	spec.RAM = *ram

	gpu, warns, err := d.DetectGPU()
	if err != nil {
		return nil, nil, fmt.Errorf("gpu detection: %w", err)
	}
	spec.GPU = gpu
	warnings = append(warnings, warns...)

	storage, err := d.DetectStorage()
	if err != nil {
		return nil, nil, fmt.Errorf("storage detection: %w", err)
	}
	spec.Storage = *storage

	network, err := d.DetectNetwork()
	if err != nil {
		return nil, nil, fmt.Errorf("network detection: %w", err)
	}
	spec.Network = *network

	return spec, warnings, nil
}
