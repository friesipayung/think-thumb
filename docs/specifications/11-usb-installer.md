# Specification: USB Installer Tool

> Component: `cmd/thumbinstall/`
> Phase: 8
> CLI tool to flash ISO and configure USB drive

## Purpose

Write Think-Thumb ISO to USB drive with correct partitioning and optional model pre-download.

## Commands

### thumbinstall list-devices

List removable USB storage devices.

```bash
$ thumbinstall list-devices

DEVICE    SIZE     MODEL                  REMOVABLE
/dev/sdb  32 GB    SanDisk Ultra USB 3.0  ✓
/dev/sdc  64 GB    Kingston DataTraveler   ✓
```

Implementation: `lsblk -d -o NAME,SIZE,MODEL,RM,TRAN` filtered by RM=1 or TRAN=usb

### thumbinstall flash

Write ISO to USB device.

```bash
$ thumbinstall flash --iso think-thumb.iso --device /dev/sdb
```

Steps:
1. Validate device is removable
2. Confirm with user (show device info + warning)
3. `dd if=think-thumb.iso of=/dev/sdb bs=4M status=progress`
4. Sync
5. Verify (md5sum check)

### thumbinstall partition

Create partition layout on USB.

```bash
$ thumbinstall partition --device /dev/sdb --persist-size 4G
```

Steps:
1. Wipe partition table: `wipefs -a /dev/sdb`
2. Create GPT: `parted /dev/sdb mklabel gpt`
3. Create partitions:
   - `parted /dev/sdb mkpart primary fat32 1MiB 51MiB` (EFI)
   - `parted /dev/sdb mkpart primary fat32 51MiB 351MiB` (Boot)
   - `parted /dev/sdb mkpart primary ext4 351MiB 4351MiB` (Persist)
   - `parted /dev/sdb mkpart primary ext4 4351MiB 100%` (Models)
4. Format:
   - `mkfs.vfat -F 32 /dev/sdb1`
   - `mkfs.vfat -F 32 /dev/sdb2`
   - `mkfs.ext4 -L persistence /dev/sdb3`
   - `mkfs.ext4 -L models /dev/sdb4`

### thumbinstall install (all-in-one)

```bash
$ thumbinstall install     --iso think-thumb.iso     --device /dev/sdb     --model gemma4:e2b     --quant Q4_K_M
```

Steps:
1. List devices (if --device not given, interactive selection)
2. Confirm
3. Flash ISO
4. Create partitions
5. Install GRUB bootloader
6. Pre-download model via Ollama
7. Copy model to models partition
8. Verify
9. Done

### thumbinstall pull-model

Pre-download model to local cache.

```bash
$ thumbinstall pull-model gemma4:e2b
# Downloads GGUF to ~/.cache/think-thumb/models/
```

### thumbinstall verify

Verify written USB integrity.

```bash
$ thumbinstall verify --device /dev/sdb
```

Checks:
- Partition table valid
- All partitions formatted
- GRUB installed
- Model files present (if pre-installed)
- ISO contents match

## Safety Rules

```go
var SafetyRules = []SafetyCheck{
    {"is_block_device", "Target must be a block device"},
    {"is_removable", "Target must be a removable device"},
    {"not_system_disk", "Cannot write to disk containing /"},
    {"not_root_partition", "Cannot write to mounted root partition"},
    {"user_confirmation", "User must explicitly confirm"},
    {"min_size", "Device must be at least 8 GB"},
}

func isRemovable(device string) bool {
    // Check /sys/block/<dev>/removable == "1"
    // Also check TRAN=usb from lsblk
}

func isSystemDisk(device string) bool {
    // Check if any partition of device is mounted as / or /boot
    // Read /proc/mounts
}
```

## Progress Display

```
Installing Think-Thumb on /dev/sdb (32 GB SanDisk Ultra)

[1/5] Flashing ISO...         ████████████████████ 100%  (240 MB, 45 MB/s)
[2/5] Creating partitions...  ████████████████████ 100%
[3/5] Installing GRUB...      ████████████████████ 100%
[4/5] Copying model...        ████████████████░░░░  80%  (3.4/4.3 GB, 28 MB/s)
[5/5] Verifying...            ░░░░░░░░░░░░░░░░░░░░   0%

ETA: 2m 15s
```

## Platform Support

| Platform | Status | Notes |
|---|---|---|
| Linux | Primary | Full support, direct device access |
| macOS | Future | Need `diskutil` integration |
| Windows | Future | Need WMI/diskpart integration |

## Error Recovery

- If flash interrupted → device may be unreadable → re-flash
- If partition fails → wipe and retry
- If model copy fails → can retry separately (skip flash/partition)
- All operations are idempotent (safe to re-run)
