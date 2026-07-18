#!/bin/sh
# Think-Thumb Alpine Linux overlay generation script
# Creates filesystem overlay for the live ISO
#
# Usage: genapkovl-thinkthumb.sh > think-thumb.apkovl.tar.gz

set -e

HOSTNAME="think-thumb"

tmpdir=$(mktemp -d)
trap "rm -rf $tmpdir" EXIT

# Helper to create files in overlay
make_file() {
    local path="$1"
    local content="$2"
    local mode="${3:-0644}"

    mkdir -p "$tmpdir/$(dirname "$path")"
    echo "$content" > "$tmpdir/$path"
    chmod "$mode" "$tmpdir/$path"
}

make_dir() {
    local path="$1"
    local mode="${2:-0755}"
    mkdir -p "$tmpdir/$path"
    chmod "$mode" "$tmpdir/$path"
}

make_link() {
    local target="$1"
    local link="$2"
    mkdir -p "$tmpdir/$(dirname "$link")"
    ln -sf "$target" "$tmpdir/$link"
}

# --- Hostname ---
make_file "etc/hostname" "$HOSTNAME"

# --- APK world (package list) ---
make_file "etc/apk/world" "$(cat <<EOF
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
grub
grub-efi
grub-bios
dosfstools
mtools
syslinux
EOF
)"

# --- Think-Thumb user ---
make_file "etc/passwd" "thumb:x:1000:1000:Think-Thumb User:/home/thumb:/bin/bash"
make_file "etc/shadow" "thumb::19000:0:99999:7:::"
make_file "etc/group" "$(cat <<EOF
root:x:0:root
thumb:x:1000:
ollama:x:1001:
EOF
)"

# --- Home directory ---
make_dir "home/thumb" 0700
make_file "home/thumb/.bashrc" "$(cat <<'EOF'
# Think-Thumb startup
if [ -z "$THUMB_STARTED" ]; then
    export THUMB_STARTED=1
    exec thumbtui
fi
EOF
)"

# --- Auto-login on tty1 ---
make_file "etc/inittab" "$(cat <<EOF
# /etc/inittab - Think-Thumb auto-login

::sysinit:/sbin/openrc sysinit
::sysinit:/sbin/openrc boot
::wait:/sbin/openrc default

# Auto-login thumb user on tty1
tty1::respawn:/sbin/agetty --autologin thumb --noclear tty1 linux

# Serial console (optional)
#ttyS0::respawn:/sbin/agetty -L ttyS0 115200 vt100
EOF
)"

# --- OpenRC service symlinks ---
make_dir "etc/init.d"
make_link "/etc/init.d/ollama" "etc/init.d/ollama"
make_link "/etc/init.d/think-thumb" "etc/init.d/think-thumb"
chmod 0755 "$tmpdir/etc/init.d/ollama"
chmod 0755 "$tmpdir/etc/init.d/think-thumb"

make_dir "etc/runlevels/boot"
make_dir "etc/runlevels/default"
make_link "/etc/init.d/ollama" "etc/runlevels/boot/ollama"
make_link "/etc/init.d/think-thumb" "etc/runlevels/default/think-thumb"

# --- Configuration directories ---
make_dir "etc/think-thumb"
make_dir "opt/models"
make_dir "var/lib/think-thumb"

# --- NetworkManager ---
make_dir "etc/NetworkManager/conf.d"
make_file "etc/NetworkManager/conf.d/think-thumb.conf" "$(cat <<EOF
[main]
plugins=keyfile
dns=auto

[device]
wifi.scan-rand-mac-address=yes
EOF
)"

# --- Create overlay archive ---
cd "$tmpdir"
tar czf - .
