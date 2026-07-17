package hw

// Package-level convenience functions using the default detector.

// Detect runs full hardware detection on the real filesystem.
func Detect() (*Spec, []DetectionWarning, error) {
	return NewDetector().Detect()
}

// DetectCPU detects CPU specifications.
func DetectCPU() (*CPUSpec, error) {
	return NewDetector().DetectCPU()
}

// DetectRAM detects memory specifications.
func DetectRAM() (*RAMSpec, error) {
	return NewDetector().DetectRAM()
}

// DetectGPU detects GPUs using the 3-tier strategy.
func DetectGPU() ([]GPUSpec, []DetectionWarning, error) {
	return NewDetector().DetectGPU()
}

// DetectStorage detects storage devices.
func DetectStorage() (*StorageSpec, error) {
	return NewDetector().DetectStorage()
}

// DetectNetwork detects network interfaces.
func DetectNetwork() (*NetworkSpec, error) {
	return NewDetector().DetectNetwork()
}
