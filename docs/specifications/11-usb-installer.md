# Specification: USB Installer Tool (TUI)

> Component: `cmd/thumbinstall/`
> Phase: 8
> Interactive TUI to flash ISO, partition USB, and pre-download models

## Purpose

Interactive TUI installer that guides user through creating a bootable Think-Thumb USB drive. Replaces raw CLI flags with step-by-step wizard for better UX.

## Architecture

```
cmd/thumbinstall/
├── main.go              # entry point, --noninteractive flag
├── tui/
│   ├── installer.go     # main Bubbletea model, state machine
│   ├── screens/
│   │   ├── welcome.go   # welcome + prerequisites check
│   │   ├── iso.go       # ISO source selection (download/local)
│   │   ├── device.go    # USB device selection
│   │   ├── model.go     # AI model selection
│   │   ├── config.go    # persistence, options
│   │   ├── confirm.go   # review + confirm
│   │   └── progress.go  # flashing progress
│   └── components/
│       ├── table.go     # reusable table component
│       ├── progress.go  # progress bar component
│       └── spinner.go   # spinner component
├── actions/
│   ├── flash.go         # dd-based ISO writer
│   ├── partition.go     # parted/sfdisk partition manager
│   ├── format.go        # mkfs wrapper
│   ├── grub.go          # GRUB installer
│   ├── model.go         # model downloader + copier
│   └── verify.go        # post-install verification
└── registry/
    ├── models.go         # model registry (available models)
    └── releases.go       # ISO release fetcher (GitHub API)
```

## TUI Flow

### Screen 1: Welcome

```
╔══════════════════════════════════════════════════╗
║           Think-Thumb USB Installer              ║
║                  v0.1.0                           ║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  Create a bootable AI workstation USB drive.     ║
║                                                  ║
║  Prerequisites:                                  ║
║    ✓ USB drive ≥ 8 GB inserted                  ║
║    ✓ Internet connection (for ISO/model download)║
║    ✓ Root/sudo access                            ║
║                                                  ║
║  This will ERASE all data on the target USB.     ║
║                                                  ║
║         [ Continue ]        [ Quit ]             ║
╚══════════════════════════════════════════════════╝
```

Prerequisite checks:
- `lsblk -d -o RM,TRAN` → at least one removable/USB device
- `curl -s --max-time 3 https://api.github.com` → internet
- `id -u == 0` or `sudo -n true` → root access

### Screen 2: ISO Source

```
╔══════════════════════════════════════════════════╗
║  Select ISO Source                          [2/6]║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  > Download latest from GitHub                   ║
║    v0.1.0 (240 MB) — 2026-07-15                 ║
║                                                  ║
║    Use local ISO file                            ║
║    Enter path: ~/Downloads/                      ║
║                                                  ║
║         [ Next ]     [ Back ]     [ Quit ]       ║
╚══════════════════════════════════════════════════╝
```

**Download logic**:
- Fetch releases from `https://api.github.com/repos/friesipayung/think-thumb/releases`
- Show: version, date, size, changelog summary
- Download to `~/.cache/think-thumb/iso/`
- Checksum verify after download (SHA256 from release)

**Local file**:
- User enters path, validate file exists + is valid ISO (`file --mime-type`)

### Screen 3: Device Selection

```
╔══════════════════════════════════════════════════╗
║  Select Target USB Device                  [3/6]║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  DEVICE      SIZE     MODEL              SPEED   ║
║  ──────────  ───────  ─────────────────  ──────  ║
║ > /dev/sdb   32 GB    SanDisk Ultra      USB3    ║
║   /dev/sdc   64 GB    Kingston Traveler  USB3    ║
║                                                  ║
║  ⚠ Filtered out (system disk):                  ║
║    /dev/sda   500 GB   Samsung SSD 870           ║
║                                                  ║
║  Selected: /dev/sdb (32 GB SanDisk Ultra)        ║
║                                                  ║
║         [ Next ]     [ Back ]     [ Quit ]       ║
╚══════════════════════════════════════════════════╝
```

**Device filtering**:
- Only show: `RM=1` or `TRAN=usb` from `lsblk`
- Never show: device containing `/` mount or `/boot`
- Never show: device < 8 GB
- Refresh on keypress (hot-plug USB)

**Safety checks** (displayed as warnings):
- System disk → hidden entirely
- Mounted partitions → warn "will be unmounted"
- Device < 16 GB → warn "may not fit model + persistence"

### Screen 4: Model Selection

```
╔══════════════════════════════════════════════════╗
║  Select AI Model                           [4/6]║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  MODEL             SIZE      QUANT    SPEED      ║
║  ────────────────  ────────  ───────  ─────────  ║
║ > gemma4:e2b       1.4 GB    Q4_K_M   ★★★★★     ║
║   gemma4:2b        1.7 GB    Q4_K_M   ★★★★      ║
║   llama3.2:1b      1.3 GB    Q4_K_M   ★★★★★     ║
║   phi-4-mini       2.5 GB    Q4_K_M   ★★★       ║
║   qwen3:1.7b       1.3 GB    Q4_K_M   ★★★★      ║
║                                                  ║
║   ── Custom model tag ──                         ║
║   Enter: [                              ]        ║
║                                                  ║
║  Recommended for your hardware (4 GB RAM):       ║
║    → gemma4:e2b (1.4 GB, fastest)               ║
║                                                  ║
║         [ Next ]     [ Back ]     [ Quit ]       ║
╚══════════════════════════════════════════════════╝
```

**Model registry** (`registry/models.go`):
- Hardcoded popular models with metadata (name, size, quant, speed rating)
- Tag format: `model:variant` (Ollama-compatible)
- Custom input: any valid Ollama tag, validate via `https://registry.ollama.ai/v2/library/<model>/manifests/<tag>`
- **Hardware recommendation**: if host HW detection available, suggest model based on RAM/VRAM

**Speed rating**:
```
★★★★★  < 1.5 GB  (runs on anything)
★★★★   1.5-3 GB  (4 GB RAM minimum)
★★★    3-5 GB    (8 GB RAM minimum)
★★     5-8 GB    (16 GB RAM minimum)
★      > 8 GB    (GPU recommended)
```

### Screen 5: Configuration

```
╔══════════════════════════════════════════════════╗
║  Configuration                             [5/6]║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  Persistence size:                               ║
║    [ 4 GB ▼ ]  (saves settings, history, files)  ║
║    Options: 2 GB / 4 GB / 8 GB / Custom          ║
║                                                  ║
║  Auto-login:        [✓]                          ║
║  SSH server:        [ ]                          ║
║  Pre-download model: [✓] (copy to USB)           ║
║                                                  ║
║  Remaining for models: 23 GB                     ║
║                                                  ║
║         [ Next ]     [ Back ]     [ Quit ]       ║
╚══════════════════════════════════════════════════╝
```

**Persistence options**:
- 2 GB: minimal (config + sessions)
- 4 GB: recommended (config + sessions + some files)
- 8 GB: heavy use (lots of history, file manager usage)
- Custom: user enters value

**Dynamic space calculation**:
```
models_partition = device_size - 50MB(efi) - 300MB(boot) - persistence - iso_size
If models_partition < model_size → warn "not enough space for model"
If models_partition < 0 → error "device too small, reduce persistence"
```

### Screen 6: Confirmation

```
╔══════════════════════════════════════════════════╗
║  Review & Confirm                          [6/6]║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  Summary:                                        ║
║                                                  ║
║  ISO:         think-thumb-0.1.0.iso (240 MB)     ║
║  Device:      /dev/sdb (32 GB SanDisk Ultra)     ║
║  Model:       gemma4:e2b (1.4 GB, Q4_K_M)       ║
║  Persistence:  4 GB                              ║
║  Auto-login:  yes                                ║
║                                                  ║
║  Partition Layout:                               ║
║  ┌──────┬────────┬───────┬─────────────────────┐ ║
║  │ Part │ Type   │ Size  │ Purpose             │ ║
║  ├──────┼────────┼───────┼─────────────────────┤ ║
║  │ sdb1 │ FAT32  │ 50 MB │ EFI bootloader      │ ║
║  │ sdb2 │ FAT32  │ 300MB │ Boot (kernel+iso)   │ ║
║  │ sdb3 │ ext4   │ 4 GB  │ Persistence         │ ║
║  │ sdb4 │ ext4   │ 27 GB │ Models              │ ║
║  └──────┴────────┴───────┴─────────────────────┘ ║
║                                                  ║
║  ⚠ This will DESTROY all data on /dev/sdb        ║
║                                                  ║
║         [ Install ]    [ Back ]     [ Quit ]      ║
╚══════════════════════════════════════════════════╝
```

### Screen 7: Progress

```
╔══════════════════════════════════════════════════╗
║  Installing Think-Thumb...                       ║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  [1/6] Downloading ISO...                        ║
║  ████████████████████████████████ 100%           ║
║  240 MB / 240 MB — 12 MB/s                       ║
║                                                  ║
║  [2/6] Flashing ISO to /dev/sdb...               ║
║  ████████████████████████████████ 100%           ║
║  240 MB — 45 MB/s                                ║
║                                                  ║
║  [3/6] Creating partition layout...              ║
║  ████████████████████████████████ 100%           ║
║                                                  ║
║  [4/6] Installing GRUB bootloader...             ║
║  ████████████████████████████████ 100%           ║
║                                                  ║
║  [5/6] Downloading model (gemma4:e2b)...         ║
║  ████████████████████░░░░░░░░░░░░  63%          ║
║  882 MB / 1.4 GB — 28 MB/s                      ║
║                                                  ║
║  [6/6] Verifying installation...                 ║
║  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░   0%           ║
║                                                  ║
║  Elapsed: 3m 42s              ETA: 2m 15s        ║
║                                                  ║
║                [ Cancel ]                        ║
╚══════════════════════════════════════════════════╝
```

### Screen 8: Done

```
╔══════════════════════════════════════════════════╗
║  ✓ Installation Complete!                        ║
╠══════════════════════════════════════════════════╣
║                                                  ║
║  Think-Thumb has been installed on /dev/sdb      ║
║                                                  ║
║  Total time: 5m 57s                              ║
║  USB device: 32 GB SanDisk Ultra                 ║
║  Model: gemma4:e2b (1.4 GB)                     ║
║                                                  ║
║  Next steps:                                     ║
║    1. Safely eject USB: sudo eject /dev/sdb      ║
║    2. Boot target machine from USB               ║
║    3. Think-Thumb TUI starts automatically       ║
║                                                  ║
║  Troubleshooting:                                ║
║    - Enable USB boot in BIOS/UEFI settings       ║
║    - Disable Secure Boot if needed               ║
║    - Try different USB port (USB 2.0 fallback)   ║
║                                                  ║
║         [ Finish ]      [ Flash Another ]        ║
╚══════════════════════════════════════════════════╝
```

## Non-Interactive Mode

For scripting/CI, all TUI screens skippable via flags:

```bash
thumbinstall install \
  --iso think-thumb-0.1.0.iso \
  --device /dev/sdb \
  --model gemma4:e2b \
  --quant Q4_K_M \
  --persist-size 4G \
  --auto-login \
  --no-confirm \
  --noninteractive
```

Missing required flags in non-interactive mode → error with usage hint.

## Actions (Backend)

### Flash ISO

```go
func FlashISO(ctx context.Context, isoPath string, device string, progress chan<- Progress) error
```

- `dd if=<iso> of=<device> bs=4M status=progress conv=fsync`
- Parse dd stderr for progress (bytes written)
- Send progress to TUI via channel
- Verify: read back first/last 1MB, compare checksums

### Create Partitions

```go
func CreatePartitions(ctx context.Context, device string, persistSizeGB int) error
```

1. `wipefs -a <device>`
2. `parted -s <device> mklabel gpt`
3. Create 4 partitions (EFI, Boot, Persist, Models)
4. `mkfs.vfat -F 32 <device>1`
5. `mkfs.vfat -F 32 <device>2`
6. `mkfs.ext4 -L persistence <device>3`
7. `mkfs.ext4 -L models <device>4`

### Install GRUB

```go
func InstallGRUB(ctx context.Context, device string, mountPoint string) error
```

1. Mount boot + EFI partitions
2. Copy kernel + initramfs
3. Generate grub.cfg
4. `grub-install --target=x86_64-efi --efi-directory=<efi> --boot-directory=<boot>`
5. `grub-install --target=i386-pc --boot-directory=<boot> <device>` (BIOS fallback)

### Download Model

```go
func DownloadModel(ctx context.Context, model string, destPath string, progress chan<- Progress) error
```

- Query `https://registry.ollama.ai/v2/library/<model>/manifests/<tag>`
- Download blob layers to dest path
- Progress: bytes downloaded / total

Alternative: if Ollama running locally, `ollama pull <model>` then copy from `~/.ollama/models/`

### Copy Model to USB

```go
func CopyModelToUSB(ctx context.Context, modelPath string, device string) error
```

1. Mount models partition (`/dev/sdX4`)
2. Create `/models/<model>/` directory
3. Copy GGUF files
4. Write metadata JSON (model name, size, quant, date)
5. Sync + unmount

### Verify

```go
func Verify(ctx context.Context, device string) (*VerifyResult, error)
```

Checks:
- GPT partition table valid
- All 4 partitions present + correct types
- GRUB EFI binary exists on EFI partition
- Boot partition has kernel + initramfs
- Models partition has model files (if pre-installed)
- Partition sizes match expected layout

## Model Registry

```go
// registry/models.go

type ModelEntry struct {
    Name        string  `json:"name"`         // "gemma4:e2b"
    DisplayName string  `json:"display_name"` // "Gemma 4 E2B"
    SizeMB      int     `json:"size_mb"`      // 1400
    Quant       string  `json:"quant"`        // "Q4_K_M"
    MinRAMGB    int     `json:"min_ram_gb"`   // 2
    SpeedRating int     `json:"speed_rating"` // 5 (1-5 stars)
    Tags        []string `json:"tags"`         // ["recommended", "fast", "small"]
}

var DefaultModels = []ModelEntry{
    {Name: "gemma4:e2b", DisplayName: "Gemma 4 E2B", SizeMB: 1400, Quant: "Q4_K_M", MinRAMGB: 2, SpeedRating: 5, Tags: ["recommended"]},
    {Name: "gemma4:2b", DisplayName: "Gemma 4 2B", SizeMB: 1700, Quant: "Q4_K_M", MinRAMGB: 4, SpeedRating: 4},
    {Name: "llama3.2:1b", DisplayName: "Llama 3.2 1B", SizeMB: 1300, Quant: "Q4_K_M", MinRAMGB: 2, SpeedRating: 5, Tags: ["fast"]},
    {Name: "phi-4-mini", DisplayName: "Phi-4 Mini", SizeMB: 2500, Quant: "Q4_K_M", MinRAMGB: 4, SpeedRating: 3},
    {Name: "qwen3:1.7b", DisplayName: "Qwen 3 1.7B", SizeMB: 1300, Quant: "Q4_K_M", MinRAMGB: 2, SpeedRating: 4},
}

// FetchDynamicModels queries Ollama registry for latest models
func FetchDynamicModels(ctx context.Context) ([]ModelEntry, error)
```

## ISO Release Fetcher

```go
// registry/releases.go

type Release struct {
    Tag      string    `json:"tag"`       // "v0.1.0"
    Date     time.Time `json:"date"`
    SizeMB   int       `json:"size_mb"`
    SHA256   string    `json:"sha256"`
    URL      string    `json:"url"`
    Notes    string    `json:"notes"`
}

func FetchLatestRelease(ctx context.Context) (*Release, error)
func FetchReleases(ctx context.Context, limit int) ([]Release, error)
func DownloadISO(ctx context.Context, release *Release, destDir string, progress chan<- Progress) (string, error)
```

Source: GitHub Releases API for `friesipayung/think-thumb`.

## Key Bindings

| Key | Action |
|---|---|
| `↑`/`k` | Move up |
| `↓`/`j` | Move down |
| `Enter` | Select / Confirm |
| `Tab` | Next field |
| `Esc` | Back / Cancel |
| `q` | Quit (with confirmation) |
| `/` | Filter/search in lists |

## Safety Rules

```go
var SafetyChecks = []SafetyCheck{
    {"is_block_device", "Target must be a block device"},
    {"is_removable", "Target must be a removable device"},
    {"not_system_disk", "Cannot write to disk containing /"},
    {"not_root_partition", "Cannot write to mounted root partition"},
    {"min_size", "Device must be at least 8 GB"},
    {"user_confirmation", "User must explicitly confirm"},
}

func ValidateDevice(device string) []SafetyCheck {
    // Returns list of failed checks (empty = safe)
}
```

- System disk detection: check `/proc/mounts` for any partition of device mounted as `/` or `/boot`
- Removable: `/sys/block/<dev>/removable == "1"` or `TRAN=usb`
- Minimum 8 GB (EFI 50MB + Boot 300MB + Persist 2GB + Models 5GB + ISO 240MB)

## Platform Support

| Platform | Status | Notes |
|---|---|---|
| Linux | Primary | Full support, direct device access, sudo |
| macOS | Future | Need `diskutil` + `dd` path differences |
| Windows | Future | Need WMI/diskpart + different UX |

## Error Recovery

- Flash interrupted → re-flash (idempotent)
- Partition fails → wipe and retry
- Model download fails → can retry separately (skip flash/partition)
- GRUB install fails → retry with `--force` flag
- All operations are idempotent (safe to re-run)
- Cancel button → graceful abort, partial cleanup, warn about state
