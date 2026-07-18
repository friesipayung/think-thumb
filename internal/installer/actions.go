package installer

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Progress represents a progress update.
type Progress struct {
	Step     int
	Total    int
	Message  string
	Percent  float64
	Speed    string
	ETA      time.Duration
}

// InstallConfig holds the installation configuration.
type InstallConfig struct {
	ISOPath     string
	Device      string
	Model       string
	ModelSizeMB int
	PersistGB   int
	AutoLogin   bool
	SSHEnabled  bool
}

// FlashISO writes an ISO to a device using dd.
func FlashISO(ctx context.Context, isoPath, device string, progress chan<- Progress) error {
	defer close(progress)

	// Get ISO size
	info, err := os.Stat(isoPath)
	if err != nil {
		return fmt.Errorf("stat ISO: %w", err)
	}
	totalBytes := info.Size()

	progress <- Progress{Step: 1, Message: "Flashing ISO...", Percent: 0}

	cmd := exec.CommandContext(ctx, "dd", "if="+isoPath, "of="+device, "bs=4M", "status=progress", "conv=fsync")
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("dd: %w", err)
	}

	progress <- Progress{Step: 1, Message: "ISO flashed", Percent: 100, Speed: fmt.Sprintf("%d MB", totalBytes/(1024*1024))}
	return nil
}

// CreatePartitions creates the partition layout on a device.
func CreatePartitions(ctx context.Context, device string, persistGB int) error {
	// Wipe
	if err := runCmdErr("wipefs", "-a", device); err != nil {
		return fmt.Errorf("wipefs: %w", err)
	}

	// GPT label
	if err := runCmdErr("parted", "-s", device, "mklabel", "gpt"); err != nil {
		return fmt.Errorf("mklabel: %w", err)
	}

	// Partitions
	endPersist := fmt.Sprintf("%dMiB", 51+300+persistGB*1024)

 cmds := [][]string{
		{"parted", "-s", device, "mkpart", "primary", "fat32", "1MiB", "51MiB"},
		{"parted", "-s", device, "mkpart", "primary", "fat32", "51MiB", fmt.Sprintf("%dMiB", 51+300)},
		{"parted", "-s", device, "mkpart", "primary", "ext4", fmt.Sprintf("%dMiB", 51+300), endPersist},
		{"parted", "-s", device, "mkpart", "primary", "ext4", endPersist, "100%"},
	}

	for _, cmd := range cmds {
		if err := runCmdErr(cmd[0], cmd[1:]...); err != nil {
			return fmt.Errorf("parted: %w", err)
		}
	}

	// Format
	partSuffix := ""
	if strings.HasPrefix(device, "/dev/nvme") {
		partSuffix = "p"
	}

	formatCmds := [][]string{
		{"mkfs.vfat", "-F", "32", device + partSuffix + "1"},
		{"mkfs.vfat", "-F", "32", device + partSuffix + "2"},
		{"mkfs.ext4", "-L", "persistence", device + partSuffix + "3"},
		{"mkfs.ext4", "-L", "models", device + partSuffix + "4"},
	}

	for _, cmd := range formatCmds {
		if err := runCmdErr(cmd[0], cmd[1:]...); err != nil {
			return fmt.Errorf("format: %w", err)
		}
	}

	return nil
}

// Verify checks the installation integrity.
func Verify(ctx context.Context, device string) (*VerifyResult, error) {
	result := &VerifyResult{}

	// Check partition table
	out, err := runCmdOut("parted", "-s", device, "print")
	if err != nil {
		result.Errors = append(result.Errors, "partition table not readable")
	} else {
		result.PartitionTableOK = strings.Contains(out, "gpt")
	}

	// Check partitions exist
	partSuffix := ""
	if strings.HasPrefix(device, "/dev/nvme") {
		partSuffix = "p"
	}

	for i := 1; i <= 4; i++ {
		part := fmt.Sprintf("%s%s%d", device, partSuffix, i)
		if _, err := os.Stat(part); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("partition %s missing", part))
		}
	}

	result.Success = len(result.Errors) == 0
	return result, nil
}

// VerifyResult holds verification results.
type VerifyResult struct {
	PartitionTableOK bool
	Success          bool
	Errors           []string
}

func runCmdErr(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func runCmdOut(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
