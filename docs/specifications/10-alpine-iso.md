# Specification: Alpine Linux ISO Builder

> Component: `build/alpine/` + `scripts/mkiso.sh`
> Phase: 7
> Build custom Alpine ISO with Think-Thumb pre-installed

## Purpose

Create a bootable Alpine Linux ISO with Think-Thumb TUI, Ollama, and all dependencies baked in.

## ISO Structure

```
think-thumb.iso
├── boot/
│   ├── vmlinuz-lts          # Linux kernel
│   └── initramfs-lts        # Initramfs
├── apks/
│   └── x86_64/
│       ├── APKINDEX.tar.gz
│       ├── think-thumb-0.1.0-r0.apk
│       ├── ollama-*.apk
│       └── ... (all deps)
├── boot/
│   └── grub/
│       ├── grub.cfg
│       └── x86_64-efi/      # GRUB EFI modules
├── efi/
│   └── boot/
│       └── bootx64.efi      # EFI bootloader
└── .alpine-release
```

## Profile Script

`build/alpine/mkimg.thinkthumb.sh`:

```bash
#!/bin/sh

profile_thinkthumb() {
    profile_standard

    title="Think-Thumb AI Workstation"
    desc="Bootable AI-powered terminal workstation"

    kernel_cmdline="unionfs_size=512M console=tty0"
    apks="$(cat <<EOF
alpine-base
think-thumb
ollama
linux-firmware
linux-lts
networkmanager
networkmanager-wifi
networkmanager-cli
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
htop
neovim
tmux
EOF
)"

    # GRUB bootloader
    apk "$apks grub grub-efi grub-bios dosfstools mtools syslinux"

    # Firmware for broad hardware support
    for _k in $kernel_flavors; do
        apks="$apks linux-firmware"
    done

    # GRUB modules
    grub_mods="all_video efi_gop efi_ugop boot linux ext2 fat part_msdos part_gpt normal search"
}
```

## OpenRC Service Files

### ollama.initd

```bash
#!/sbin/openrc-run

name="ollama"
description="Ollama LLM Inference Server"
command="/usr/bin/ollama"
command_args="serve"
command_background=true
pidfile="/run/${RC_SVCNAME}.pid"
output_log="/var/log/ollama.log"
error_log="/var/log/ollama.err"

export OLLAMA_HOST="127.0.0.1:11434"
export OLLAMA_MODELS="/opt/models"
export OLLAMA_KEEP_ALIVE="5m"

depend() {
    need net
    after bootmisc logger
}

start_pre() {
    checkpath --directory --owner ollama:ollama --mode 0755 /opt/models
}
```

### think-thumb.initd

```bash
#!/sbin/openrc-run

name="think-thumb"
description="Think-Thumb TUI Workstation"
command="/usr/bin/thumbtui"
command_args=""
command_user="thumb"
pidfile="/run/${RC_SVCNAME}.pid"

depend() {
    need ollama net
    after bootmisc logger
}

start_pre() {
    # Run hardware detection if not already done
    if [ ! -f /etc/think-thumb/model.conf ]; then
        /usr/bin/thumbcli hw-detect --json > /tmp/hw-specs.json
        /usr/bin/thumbcli config-gen --input /tmp/hw-specs.json --output /etc/think-thumb/model.conf
    fi
}
```

## Overlay Generation

`build/alpine/genapkovl-thinkthumb.sh`:

Creates filesystem overlay with:
- `/etc/apk/world` — package list
- `/etc/init.d/ollama` → symlink
- `/etc/init.d/think-thumb` → symlink
- `/etc/runlevels/boot/ollama` → symlink
- `/etc/runlevels/default/think-thumb` → symlink
- `/etc/think-thumb/` — config directory
- `/opt/models/` — model storage mount point
- `/etc/passwd` — `thumb` user (uid 1000)
- `/etc/shadow` — default password
- `/etc/inittab` — auto-login on tty1

## Auto-Login

Modify `/etc/inittab`:

```
tty1::respawn:/sbin/agetty --autologin thumb --noclear tty1 linux
```

## Bootloader

### GRUB (UEFI + BIOS)

`grub.cfg`:

```bash
set timeout=3

menuentry "Think-Thumb (persistent)" {
    linux /boot/vmlinuz-lts modules=loop,squashfs,sd-mod,usb-storage quiet console=tty0
    initrd /boot/initramfs-lts
}

menuentry "Think-Thumb (live, no persistence)" {
    linux /boot/vmlinuz-lts modules=loop,squashfs,sd-mod,usb-storage quiet console=tty0 nopersistence
    initrd /boot/initramfs-lts
}

menuentry "Memory Test" {
    linux /boot/memtest86+
}
```

## Build Script

`scripts/mkiso.sh`:

```bash
#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

echo "==> Building Go binaries..."
make -C "$ROOT_DIR" build

echo "==> Building APK package..."
cd "$ROOT_DIR/build/alpine/apk/think-thumb"
abuild -F -d -P "$ROOT_DIR/dist/repo"

echo "==> Building ISO..."
"$ALPINE_APORTS/scripts/mkimage.sh"     --tag edge     --outdir "$ROOT_DIR/dist"     --arch x86_64     --profile thinkthumb     --repository "$ROOT_DIR/dist/repo"     --extra-repository "https://dl-cdn.alpinelinux.org/alpine/edge/community"

echo "==> ISO built: $ROOT_DIR/dist/think-thumb-*.iso"
echo "==> Size: $(du -h "$ROOT_DIR"/dist/think-thumb-*.iso | cut -f1)"
```

## Build Requirements

- Alpine Linux (or Docker with alpine image)
- Packages: `abuild alpine-conf syslinux xorriso squashfs-tools grub mtools`
- Aports: `git clone --depth=1 https://gitlab.alpinelinux.org/alpine/aports.git`
- Signing key: `abuild-keygen -a`

## Testing

```bash
# Test ISO in QEMU
qemu-system-x86_64     -m 4096     -cdrom dist/think-thumb-*.iso     -boot d     -enable-kvm     -vga virtio

# Test with persistence (USB emulation)
qemu-img create -f qcow2 /tmp/usb.img 16G
qemu-system-x86_64     -m 4096     -cdrom dist/think-thumb-*.iso     -drive file=/tmp/usb.img,format=qcow2     -boot d
```
