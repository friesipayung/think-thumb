#!/bin/sh
# Think-Thumb Alpine Linux mkimage profile
# Usage: mkimage.sh --profile thinkthumb --arch x86_64 --outdir dist/

profile_thinkthumb() {
    profile_standard

    title="Think-Thumb AI Workstation"
    desc="Bootable AI-powered terminal workstation with local LLM"

    kernel_cmdline="unionfs_size=512M console=tty0"

    apks="$apks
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
    "

    # GRUB bootloader (UEFI + BIOS)
    apks="$apks
        grub
        grub-efi
        grub-bios
        dosfstools
        mtools
        syslinux
    "

    # Firmware for broad hardware support
    for _k in $kernel_flavors; do
        apks="$apks linux-firmware"
    done

    # GRUB modules
    grub_mods="$grub_mods all_video efi_gop efi_ugop boot linux ext2 fat part_msdos part_gpt normal search"
}
