# INSTALL.md — Creating a Think-Thumb USB Drive

## Quick Start

### Option 1: Download Pre-built ISO

1. Download the latest ISO from [GitHub Releases](https://github.com/friesipayung/think-thumb/releases)
2. Flash to USB drive:

```bash
# Linux
sudo dd if=think-thumb-x86_64.iso of=/dev/sdX bs=4M status=progress

# macOS
sudo dd if=think-thumb-x86_64.iso of=/dev/rdiskX bs=4m
```

3. Boot from USB (enable USB boot in BIOS/UEFI)

### Option 2: Use USB Installer (Recommended)

```bash
# Download installer
chmod +x thumbinstall

# Run interactive installer
sudo ./thumbinstall
```

The installer will:
- Download the latest ISO
- Create optimized partition layout
- Pre-download your chosen AI model
- Configure persistence

### Option 3: Build from Source

```bash
# Clone repo
git clone https://github.com/friesipayung/think-thumb.git
cd think-thumb

# Build binaries
make build

# Build ISO (requires Docker)
docker build -t think-thumb-builder -f Dockerfile.builder .
docker run --rm --privileged -v $(pwd):/build think-thumb-builder \
    scripts/mkiso.sh --outdir dist

# Flash to USB
sudo dd if=dist/think-thumb-x86_64.iso of=/dev/sdX bs=4M status=progress
```

## USB Partition Layout

```
/dev/sdX
├── /dev/sdX1  EFI      FAT32   50 MB   (GRUB bootloader)
├── /dev/sdX2  Boot     FAT32   300 MB  (kernel + initramfs)
├── /dev/sdX3  Persist  ext4    4 GB    (settings, history)
└── /dev/sdX4  Models   ext4    rest    (AI model files)
```

## Requirements

**Target machine (boot from USB):**
- x86_64 CPU (Intel/AMD)
- 2 GB RAM minimum (4 GB recommended)
- UEFI or Legacy BIOS boot
- USB 2.0+ port

**Host machine (create USB):**
- Linux (primary), macOS (future), Windows (future)
- 8 GB+ USB drive
- Root/sudo access

## Troubleshooting

**USB doesn't boot:**
- Enable USB boot in BIOS/UEFI settings
- Disable Secure Boot
- Try different USB port (USB 2.0 fallback)
- Re-flash the ISO

**Slow boot:**
- Use USB 3.0 port + drive
- First boot is slower (initialization)

**No WiFi:**
- WiFi requires NetworkManager
- Some adapters need firmware packages
- Use Ethernet as fallback

**Model not loading:**
- Check if model files exist on Models partition
- Re-download model via USB installer
- Minimum 2 GB RAM for smallest model
