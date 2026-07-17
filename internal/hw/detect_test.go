package hw

import "testing"

func TestDetectReturnsSpec(t *testing.T) {
	spec, warnings, err := Detect()
	if err != nil {
		t.Fatalf("Detect() error: %v", err)
	}
	if spec == nil {
		t.Fatal("Detect() returned nil spec")
	}
	// warnings may be nil or populated depending on environment
	_ = warnings
}

func TestDetectCPU(t *testing.T) {
	cpu, err := DetectCPU()
	if err != nil {
		t.Fatalf("DetectCPU() error: %v", err)
	}
	if cpu == nil {
		t.Fatal("DetectCPU() returned nil")
	}
}

func TestDetectRAM(t *testing.T) {
	ram, err := DetectRAM()
	if err != nil {
		t.Fatalf("DetectRAM() error: %v", err)
	}
	if ram == nil {
		t.Fatal("DetectRAM() returned nil")
	}
}
