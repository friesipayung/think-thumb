#!/bin/bash
# Think-Thumb ISO Build Script
# Builds Go binaries, packages as APK, and creates bootable Alpine ISO.
#
# Prerequisites:
#   - Alpine Linux (or Docker with alpine image)
#   - Packages: abuild alpine-conf syslinux xorriso squashfs-tools grub mtools go
#   - Aports: git clone --depth=1 https://github.com/alpinelinux/aports.git
#   - Signing key: abuild-keygen -a
#
# Usage:
#   ./scripts/mkiso.sh [--arch x86_64] [--outdir dist/]
#
# Environment:
#   ALPINE_APORTS  — path to alpine aports checkout (default: /aports or ~/aports)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"
BUILD_DIR="$ROOT_DIR/build/alpine"
OUTPUT_DIR="${OUTPUT_DIR:-$ROOT_DIR/dist}"
ARCH="${ARCH:-x86_64}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log()  { echo -e "${GREEN}==>${NC} $*"; }
warn() { echo -e "${YELLOW}==> WARNING:${NC} $*"; }
err()  { echo -e "${RED}==> ERROR:${NC} $*" >&2; exit 1; }

# --- Check prerequisites ---
check_prereqs() {
    local missing=()
    for cmd in go abuild xorriso mtools; do
        if ! command -v "$cmd" &>/dev/null; then
            missing+=("$cmd")
        fi
    done

    if [ ${#missing[@]} -gt 0 ]; then
        warn "Missing commands: ${missing[*]}"
        warn "Some steps may fail. Install missing packages first."
    fi

    if [ -z "${ALPINE_APORTS:-}" ]; then
        ALPINE_APORTS="$HOME/aports"
        # Also check common container paths
        if [ ! -d "$ALPINE_APORTS" ] && [ -d "/aports" ]; then
            ALPINE_APORTS="/aports"
        fi
        if [ ! -d "$ALPINE_APORTS" ]; then
            warn "ALPINE_APORTS not set and no aports found."
            warn "Run: git clone --depth=1 https://github.com/alpinelinux/aports.git ~/aports"
        fi
    fi
}

# --- Step 1: Build Go binaries ---
build_binaries() {
    log "Building Go binaries..."
    mkdir -p "$ROOT_DIR/bin"
    make -C "$ROOT_DIR" build-alpine
    log "Binaries built: $(ls "$ROOT_DIR"/bin/)"
}

# --- Step 2: Build APK package ---
build_apk() {
    log "Building APK package..."

    local apk_dir="$BUILD_DIR/apk/think-thumb"
    if [ ! -f "$apk_dir/APKBUILD" ]; then
        err "APKBUILD not found at $apk_dir/APKBUILD"
    fi

    cd "$apk_dir"
    mkdir -p "$ROOT_DIR/dist/repo"

    if command -v abuild &>/dev/null; then
        # Check for signing key
        if ! ls "${HOME}/.abuild/"*.rsa &>/dev/null 2>&1; then
            warn "No signing key found. Generating..."
            abuild-keygen -a -n
        fi

        # Create source tarball for abuild
        local src_dir="$BUILD_DIR/apk/think-thumb"
        local tarball="$src_dir/think-thumb-0.1.0.tar.gz"
        log "Creating source tarball..."
        cd "$ROOT_DIR"
        tar czf "$tarball" \
            --transform 's,^,think-thumb-0.1.0/,' \
            cmd/ internal/ pkg/ configs/ go.mod go.sum Makefile

        # Generate checksums for abuild
        cd "$src_dir"
        abuild checksum 2>/dev/null || true

        cd "$src_dir"

        # Run as builder user if available, otherwise as current user
        if id builder &>/dev/null && [ "$(id -u)" = "0" ]; then
            su builder -c "PACKAGER_PRIVKEY=/home/builder/.abuild/*.rsa abuild -F -d -P $ROOT_DIR/dist/repo"
        else
            abuild -F -d -P "$ROOT_DIR/dist/repo"
        fi
        log "APK package built."
    else
        warn "abuild not found, skipping APK build."
    fi
}

# --- Step 3: Build ISO ---
build_iso() {
    log "Building ISO for $ARCH..."

    mkdir -p "$OUTPUT_DIR"

    local mkimage="$ALPINE_APORTS/scripts/mkimage.sh"
    if [ ! -f "$mkimage" ]; then
        err "mkimage.sh not found at $mkimage (ALPINE_APORTS=$ALPINE_APORTS)"
    fi

    local extra_repo="https://dl-cdn.alpinelinux.org/alpine/edge/community"
    local repo_args=""
    if [ -d "$ROOT_DIR/dist/repo" ]; then
        repo_args="--repository $ROOT_DIR/dist/repo"
    fi

    "$mkimage" \
        --tag edge \
        --outdir "$OUTPUT_DIR" \
        --arch "$ARCH" \
        --profile thinkthumb \
        $repo_args \
        --extra-repository "$extra_repo"

    log "ISO built successfully!"
}

# --- Step 4: Report ---
report() {
    echo ""
    log "Build complete!"
    echo ""
    echo "  ISO location: $OUTPUT_DIR/think-thumb-*.iso"
    if ls "$OUTPUT_DIR"/think-thumb-*.iso &>/dev/null; then
        echo "  Size: $(du -h "$OUTPUT_DIR"/think-thumb-*.iso | cut -f1)"
    fi
    echo ""
    echo "  Test in QEMU:"
    echo "    qemu-system-x86_64 -m 4096 -cdrom $OUTPUT_DIR/think-thumb-*.iso -boot d -enable-kvm"
    echo ""
    echo "  Write to USB:"
    echo "    sudo dd if=$OUTPUT_DIR/think-thumb-*.iso of=/dev/sdX bs=4M status=progress"
    echo ""
}

# --- Main ---
main() {
    log "Think-Thumb ISO Builder"
    echo ""

    check_prereqs
    build_binaries
    build_apk
    build_iso
    report
}

# Parse arguments
while [[ $# -gt 0 ]]; do
    case "$1" in
        --arch)
            ARCH="$2"
            shift 2
            ;;
        --outdir)
            OUTPUT_DIR="$2"
            shift 2
            ;;
        --help|-h)
            echo "Usage: $0 [--arch x86_64|aarch64] [--outdir dist/]"
            exit 0
            ;;
        *)
            err "Unknown argument: $1"
            ;;
    esac
done

main
