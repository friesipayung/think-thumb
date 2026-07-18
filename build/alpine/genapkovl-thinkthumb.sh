#!/bin/sh
# Think-Thumb Alpine Linux overlay generation script
# Creates filesystem overlay for the live ISO
#
# Usage: genapkovl-thinkthumb.sh | gzip > think-thumb.apkovl.tar.gz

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
    printf '%s\n' "$content" > "$tmpdir/$path"
    chmod "$mode" "$tmpdir/$path"
}

make_dir() {
    local path="$1"
    local mode="${2:-0755}"
    mkdir -p "$tmpdir/$path"
    chmod "$mode" "$tmpdir/$path"
}

# --- Hostname ---
make_file "etc/hostname" "$HOSTNAME"

# --- APK world (package list) ---
make_file "etc/apk/world" "alpine-base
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
syslinux"

# --- Think-Thumb user ---
make_file "etc/passwd" "root:x:0:0:root:/root:/bin/ash
thumb:x:1000:1000:Think-Thumb User:/home/thumb:/bin/bash
ollama:x:1001:1001:Ollama Service:/var/lib/ollama:/sbin/nologin"
make_file "etc/shadow" "root::19000:0:99999:7:::
thumb::19000:0:99999:7:::
ollama:!:19000::::::"
make_file "etc/group" "root:x:0:root
thumb:x:1000:
ollama:x:1001:"

# --- Home directory ---
make_dir "home/thumb" 0700
make_file "home/thumb/.bashrc" '# Think-Thumb startup
if [ -z "$THUMB_STARTED" ]; then
    export THUMB_STARTED=1
    exec thumbtui
fi'

# --- Auto-login on tty1 ---
make_file "etc/inittab" '# /etc/inittab - Think-Thumb auto-login
::sysinit:/sbin/openrc sysinit
::sysinit:/sbin/openrc boot
::wait:/sbin/openrc default
tty1::respawn:/sbin/agetty --autologin thumb --noclear tty1 linux'

# --- OpenRC init scripts (directly in overlay) ---
make_file "etc/init.d/ollama" '#!/sbin/openrc-run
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
}' 0755

make_file "etc/init.d/think-thumb" '#!/sbin/openrc-run
name="think-thumb"
description="Think-Thumb AI Workstation"
command="/usr/bin/thumbtui"
command_args=""
command_user="thumb"
pidfile="/run/${RC_SVCNAME}.pid"
respawn_delay=3
depend() {
    need ollama net
    after bootmisc logger
}
start_pre() {
    if [ ! -f /etc/think-thumb/model.conf ]; then
        einfo "Running hardware detection..."
        /usr/bin/thumbcli hw-detect --json > /tmp/hw-specs.json 2>/dev/null
        /usr/bin/thumbcli config-gen --input /tmp/hw-specs.json --output /etc/think-thumb/model.conf 2>/dev/null
        einfo "Hardware detection complete."
    fi
    checkpath --directory --owner thumb:thumb --mode 0755 /etc/think-thumb
    checkpath --directory --owner thumb:thumb --mode 0755 /var/lib/think-thumb
}' 0755

# --- Runlevel symlinks ---
make_dir "etc/runlevels/boot"
make_dir "etc/runlevels/default"
ln -sf /etc/init.d/ollama "$tmpdir/etc/runlevels/boot/ollama"
ln -sf /etc/init.d/think-thumb "$tmpdir/etc/runlevels/default/think-thumb"

# --- Configuration directories ---
make_dir "etc/think-thumb"
make_dir "opt/models"
make_dir "var/lib/think-thumb"

# --- NetworkManager ---
make_dir "etc/NetworkManager/conf.d"
make_file "etc/NetworkManager/conf.d/think-thumb.conf" '[main]
plugins=keyfile
dns=auto

[device]
wifi.scan-rand-mac-address=yes'

# --- Create overlay archive ---
cd "$tmpdir"
tar czf - .
