# Phase 8: USB Installer Tool

> `thumbinstall` CLI to write ISO to USB drive, create partitions, pre-download models.

## Goals

- CLI tool to flash Think-Thumb ISO to USB
- Partition USB with correct layout
- Pre-download selected Gemma model to USB
- Verify written USB (checksum)
- Cross-platform (Linux host, future: macOS/Windows)

## Tasks

### 8.1 Installer CLI (`cmd/thumbinstall/`)

- [ ] `main.go` — CLI entry point with subcommands
- [ ] `list.go` — List available USB devices (`lsblk -d -o NAME,SIZE,MODEL`)
- [ ] `flash.go` — Write ISO to USB device
- [ ] `partition.go` — Create partition layout
- [ ] `model.go` — Download and copy Gemma model to USB
- [ ] `verify.go` — Verify written USB (read back + checksum)

### 8.2 Commands

```bash
# List USB devices
thumbinstall list-devices

# Flash ISO to USB (interactive device selection)
thumbinstall flash --iso think-thumb-0.1.0.iso --device /dev/sdb

# Full install (flash + partition + model)
thumbinstall install     --iso think-thumb-0.1.0.iso     --device /dev/sdb     --model gemma4:e2b     --quant Q4_K_M

# Pre-download model to local cache
thumbinstall pull-model gemma4:e2b

# Verify USB
thumbinstall verify --device /dev/sdb
```

### 8.3 Partition Manager

- [ ] `partition.go` — Create 4 partitions via `sfdisk` or `parted`:
  1. EFI (FAT32, 50MB)
  2. Boot (FAT32, 300MB, ISO contents)
  3. Persistence (ext4, 4GB)
  4. Models (ext4, remaining)
- [ ] `format.go` — Format partitions (mkfs.vfat, mkfs.ext4)
- [ ] `grub.go` — Install GRUB bootloader (grub-install --target=x86_64-efi)

### 8.4 ISO Writer

- [ ] `write.go` — Write ISO to boot partition:
  - Use `dd` or direct syscalls for writing
  - Progress bar via `mpb` or custom
  - Sync + verify after write

### 8.5 Model Manager

- [ ] `pull.go` — Download model from Ollama library or HuggingFace
- [ ] `copy.go` — Copy GGUF to USB models partition
- [ ] `registry.go` — Available models list with sizes

### 8.6 Safety

- [ ] `safety.go` — Device validation:
  - Never write to system disk
  - Check device is removable (check `/sys/block/sdX/removable`)
  - Confirm with user before destructive operations
  - Show device info (size, model, partitions) before proceeding

## Partition Layout Diagram

```
thumbinstall install --device /dev/sdb

Creating partition layout on /dev/sdb (32 GB SanDisk Ultra):

  Partition  Type     Size    Mount
  ─────────  ─────    ────    ─────
  sdb1       EFI      50 MB   /boot/efi
  sdb2       Boot     300 MB  /boot
  sdb3       Persist  4 GB    / (overlayfs upper)
  sdb4       Models   27 GB   /opt/models

⚠️  This will ERASE all data on /dev/sdb. Continue? [y/N]: y

Writing ISO...        [████████████████████] 100%
Creating partitions... [████████████████████] 100%
Installing GRUB...     [████████████████████] 100%
Copying model...       [████████████████████] 100% (4.3 GB)
Verifying...           [████████████████████] 100%

✓ Think-Thumb installed successfully on /dev/sdb
```

## Acceptance Criteria

- `thumbinstall list-devices` shows USB drives only
- Flash + partition + model copy works end-to-end
- Written USB boots on real hardware
- Safety checks prevent writing to system disk
- Progress bars for all long operations
- Verify command confirms integrity

## Dependencies

- Phase 7 (ISO must exist to flash)

## Estimated Effort

~4-5 days
