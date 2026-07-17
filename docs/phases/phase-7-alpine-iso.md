# Phase 7: Alpine Linux ISO Builder

> Build custom Alpine ISO with Think-Thumb pre-installed. mkimage tooling.

## Goals

- Custom Alpine ISO with Think-Thumb binaries baked in
- OpenRC services for Ollama + Think-Thumb auto-start
- Firmware packages for broad hardware support
- Overlay filesystem for persistence
- UEFI + Legacy BIOS boot support

## Tasks

### 7.1 Alpine Profile (`build/alpine/`)

- [ ] `mkimg.thinkthumb.sh` — mkimage profile script:

```bash
profile_thinkthumb() {
    profile_standard
    kernel_cmdline="unionfs_size=512M console=tty0"
    apks="$apks
        think-thumb
        ollama
        linux-firmware
        networkmanager
        networkmanager-wifi
        mesa-dri-gallium
        vulkan-loader
        vulkan-tools
        clinfo
        pciutils
        chafa
        bat
        fzf
        sqlite
        curl
        "
    for _k in $kernel_flavors; do
        apks="$apks linux-$_k linux-$_k-dev"
    done
    grub_mods="$grub_mods all_video efi_gop efi_ugop"
}
```

### 7.2 APK Package Build (`build/alpine/apk/`)

- [ ] `think-thumb/APKBUILD` — Alpine package definition:

```bash
# Maintainer: friesipayung
pkgname=think-thumb
pkgver=0.1.0
pkgrel=0
pkgdesc="AI-powered TUI workstation"
url="https://github.com/friesipayung/think-thumb"
arch="x86_64 aarch64"
license="MIT"
depends="ollama networkmanager"
makedepends="go"
source=""

build() {
    go build -o bin/thumbtui ./cmd/thumbtui
    go build -o bin/thumbcli ./cmd/thumbcli
}

package() {
    install -Dm755 bin/thumbtui "$pkgdir/usr/bin/thumbtui"
    install -Dm755 bin/thumbcli "$pkgdir/usr/bin/thumbcli"
    install -Dm644 configs/default.toml "$pkgdir/etc/think-thumb/config.toml"
}
```

### 7.3 OpenRC Services (`build/openrc/`)

- [ ] `think-thumb.initd` — OpenRC init script for TUI autostart:

```bash
#!/sbin/openrc-run
name="think-thumb"
description="Think-Thumb AI Workstation"
command="/usr/bin/thumbtui"
command_args=""
pidfile="/run/think-thumb.pid"
respawn_delay=3

depend() {
    need net ollama
    after bootmisc
}
```

- [ ] `ollama.initd` — OpenRC init script for Ollama:

```bash
#!/sbin/openrc-run
name="ollama"
description="Ollama LLM Server"
command="/usr/bin/ollama"
command_args="serve"
command_user="ollama:ollama"
pidfile="/run/ollama.pid"
export OLLAMA_HOST="127.0.0.1:11434"
export OLLAMA_MODELS="/opt/models"

depend() {
    need net
    after bootmisc
}
```

### 7.4 Overlay Script (`build/alpine/genapkovl-thinkthumb.sh`)

- [ ] Generate overlay with:
  - OpenRC service symlinks
  - Default user creation (`thumb`)
  - Auto-login on tty1
  - `/etc/think-thumb/` config directory
  - `/opt/models/` mount point for model storage

### 7.5 Bootloader Config

- [ ] GRUB config for UEFI:
  - Default entry: Think-Thumb (persistent)
  - Fallback: Think-Thumb (live, no persistence)
  - Memory test option

- [ ] syslinux config for Legacy BIOS:
  - Same entries as GRUB

### 7.6 Build Script (`scripts/mkiso.sh`)

```bash
#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"
BUILD_DIR="$ROOT_DIR/build/alpine"
OUTPUT_DIR="$ROOT_DIR/dist"

# 1. Build Go binaries
make -C "$ROOT_DIR" build

# 2. Build APK package
cd "$BUILD_DIR/apk/think-thumb"
abuild -F -d

# 3. Build ISO
"$ALPINE_APORTS/scripts/mkimage.sh"     --tag edge     --outdir "$OUTPUT_DIR"     --arch x86_64     --profile thinkthumb     --repository /path/to/local/repo

echo "ISO built: $OUTPUT_DIR/think-thumb-*.iso"
```

### 7.7 USB Partition Layout

```
/dev/sdX
├── /dev/sdX1  EFI      FAT32   50MB    (GRUB EFI)
├── /dev/sdX2  Boot     FAT32   300MB   (kernel + squashfs)
├── /dev/sdX3  Persist  ext4    4GB     (overlayfs upper, home)
└── /dev/sdX4  Models   ext4    rest    (Gemma GGUF files)
```

## Acceptance Criteria

- `scripts/mkiso.sh` builds a bootable ISO
- ISO boots in QEMU to login screen
- Ollama service starts automatically
- Think-Thumb TUI launches after login
- UEFI and Legacy BIOS both boot
- Persistence partition works (reboot preserves changes)
- WiFi works out of box (NetworkManager)

## Dependencies

- Phase 0-6 (all software components)
- Alpine Linux build environment

## Estimated Effort

~5-7 days
