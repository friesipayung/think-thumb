# Phase 8: USB Installer Tool (TUI)

> `thumbinstall` TUI wizard to write ISO to USB, create partitions, pre-download models.

## Goals

- Interactive TUI installer (Bubbletea) for creating bootable Think-Thumb USB
- Step-by-step wizard: ISO → Device → Model → Config → Confirm → Install
- Non-interactive mode for scripting/CI
- Pre-download selected model to USB
- Verify written USB integrity
- Cross-platform (Linux host, future: macOS/Windows)

## Tasks

### 8.1 TUI Framework (`cmd/thumbinstall/tui/`)

- [ ] `installer.go` — Main Bubbletea model with screen state machine:

```go
type Screen int
const (
    ScreenWelcome Screen = iota
    ScreenISO
    ScreenDevice
    ScreenModel
    ScreenConfig
    ScreenConfirm
    ScreenProgress
    ScreenDone
)

type InstallerModel struct {
    screen    Screen
    iso       ISOChoice
    device    DeviceChoice
    model     ModelChoice
    config    InstallConfig
    progress  ProgressState
    width     int
    height    int
    err       error
}
```

- [ ] `screens/welcome.go` — Welcome screen + prerequisite checks
- [ ] `screens/iso.go` — ISO source selection (download from GitHub releases / local path)
- [ ] `screens/device.go` — USB device list with safety filtering
- [ ] `screens/model.go` — Model selection from registry + custom input
- [ ] `screens/config.go` — Persistence size, auto-login, SSH toggle
- [ ] `screens/confirm.go` — Review summary + partition layout preview
- [ ] `screens/progress.go` — Multi-step progress with cancel support
- [ ] `screens/done.go` — Success screen with next-steps instructions

### 8.2 Reusable Components (`cmd/thumbinstall/tui/components/`)

- [ ] `table.go` — Selectable table (↑↓ navigate, Enter select)
- [ ] `progress.go` — Progress bar with percentage, speed, ETA
- [ ] `spinner.go` — Spinner for indeterminate operations
- [ ] `input.go` — Text input with validation

### 8.3 Actions — Backend (`cmd/thumbinstall/actions/`)

- [ ] `flash.go` — ISO writer:

```go
func FlashISO(ctx context.Context, isoPath string, device string, progress chan<- Progress) error
```

- dd-based with progress parsing from stderr
- Verify: checksum first/last 1MB after write

- [ ] `partition.go` — Partition manager:

```go
func CreatePartitions(ctx context.Context, device string, persistSizeGB int) error
```

- parted/sfdisk for GPT + 4 partitions (EFI, Boot, Persist, Models)
- format with mkfs.vfat + mkfs.ext4

- [ ] `grub.go` — GRUB installer:

```go
func InstallGRUB(ctx context.Context, device string, efiMount string, bootMount string) error
```

- UEFI: `grub-install --target=x86_64-efi`
- BIOS fallback: `grub-install --target=i386-pc`
- Generate grub.cfg with Think-Thumb entries

- [ ] `model.go` — Model downloader + copier:

```go
func DownloadModel(ctx context.Context, tag string, destDir string, progress chan<- Progress) error
func CopyModelToUSB(ctx context.Context, modelDir string, device string) error
```

- Download from Ollama registry API
- Or use local cache if already pulled
- Copy to USB models partition

- [ ] `verify.go` — Post-install verification:

```go
func Verify(ctx context.Context, device string) (*VerifyResult, error)
```

- Check partition table, partition types, GRUB presence, model files

### 8.4 Model Registry (`cmd/thumbinstall/registry/`)

- [ ] `models.go` — Hardcoded popular models with metadata:

```go
type ModelEntry struct {
    Name        string  // "gemma4:e2b"
    DisplayName string  // "Gemma 4 E2B"
    SizeMB      int     // 1400
    Quant       string  // "Q4_K_M"
    MinRAMGB    int     // 2
    SpeedRating int     // 1-5 stars
}
```

- [ ] `releases.go` — GitHub Releases API client for ISO download:

```go
func FetchLatestRelease(ctx context.Context) (*Release, error)
func DownloadISO(ctx context.Context, release *Release, destDir string, progress chan<- Progress) (string, error)
```

### 8.5 Safety (`cmd/thumbinstall/actions/safety.go`)

- [ ] Device validation before any destructive operation:
  - Is block device (`stat.Mode() & os.ModeDevice`)
  - Is removable (`/sys/block/<dev>/removable == "1"` or `TRAN=usb`)
  - Not system disk (no partition mounted as `/` or `/boot`)
  - Minimum 8 GB
  - User explicit confirmation (TUI confirm screen)

### 8.6 Non-Interactive Mode

- [ ] `main.go` — `--noninteractive` flag support:

```bash
thumbinstall install \
  --iso think-thumb-0.1.0.iso \
  --device /dev/sdb \
  --model gemma4:e2b \
  --persist-size 4G \
  --noninteractive
```

- When `--noninteractive`: skip TUI, validate all required flags, run actions directly
- Missing flags → error with usage message
- Progress still prints to stderr (one line per step)

### 8.7 Key Bindings

- [ ] Vim-style navigation (j/k + arrows)
- [ ] Enter to select/confirm
- [ ] Esc to go back
- [ ] q to quit with confirmation
- [ ] / to filter in device/model lists

## Dependencies

- `github.com/charmbracelet/bubbletea` — TUI framework
- `github.com/charmbracelet/lipgloss` — Styling
- `github.com/charmbracelet/bubbles` — Progress bar, text input, spinner

## Acceptance Criteria

- TUI launches and shows all 6 screens in correct order
- USB devices listed with safety filtering (no system disks)
- Model registry shows popular models with size/recommendation
- ISO download works from GitHub releases
- Flash + partition + GRUB + model copy works end-to-end
- Progress bars show real-time speed + ETA
- Cancel works at any point (graceful abort)
- Written USB boots on real hardware (UEFI + BIOS)
- `--noninteractive` mode works for scripting
- Safety checks prevent writing to system disk

## Dependencies on Other Phases

- Phase 7 (ISO must exist to flash, or download from releases)

## Estimated Effort

~5-6 days (up from 4-5 due to TUI complexity)
