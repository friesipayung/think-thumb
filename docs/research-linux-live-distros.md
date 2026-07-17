# Minimal Linux Live Distros for TUI-Only Bootable USB
## Comparison for Running Local LLM (Gemma) via Bootable USB

---

## Distros Comparison

| Criteria | Alpine Linux | Void Linux | Debian Minimal | Arch Linux | Puppy Linux | Tiny Core | Slax | NixOS Minimal |
|---|---|---|---|---|---|---|---|---|
| **ISO Size** | ~240 MB (standard) | ~300 MB (base x86_64) | ~400 MB (netinst) / ~650 MB (standard) | ~800 MB | ~300-400 MB | **~20 MB** (Core) / ~200 MB (Plus) | ~300 MB | ~1.2 GB |
| **Boot Speed** | ★★★★★ Very fast | ★★★★ Fast | ★★★ Moderate | ★★★ Moderate | ★★★★ Fast (loads to RAM) | ★★★★★ Fastest | ★★★★ Fast | ★★ Slow (generational) |
| **Kernel** | 6.12.x (current) | 6.6.x LTS | 6.1 LTS (stable) | Latest (rolling) | 5.x-6.x (varies by build) | 6.6.x | 6.1 (Debian-based) | Latest |
| **HW Detection** | ★★★ Good (firmware separate) | ★★★★ Very good | ★★★★★ Excellent | ★★★★★ Excellent | ★★★★ Very good | ★★★ Basic | ★★★★ Good (Debian-based) | ★★★★ Good |
| **Remaster Ease** | ★★★★ `alpine-iso` / `mkimage` | ★★★ `void-mklive` | ★★★★ `live-build` | ★★★ manual / archiso | ★★★★★ built-in remaster, Woofy | ★★★★ `tc-config`, extension system | ★★★★★ module-based, very easy | ★★★★ declarative Nix config |
| **Package Manager** | apk (fast) | xbps (fast) | apt (huge repos) | pacman + AUR | petget, PPM | tce-load | apt (Debian repos) | nix-env / Nix flakes |
| **ML/AI Packages** | ★★★★ llama.cpp in repos, ollama available | ★★★ limited, manual build | ★★★★★ Full PyTorch/TF, all ML libs | ★★★★★ AUR has everything | ★★ limited | ★★ very limited | ★★★ Good (Debian repos) | ★★★★ Good (nixpkgs has most) |
| **musl vs glibc** | **musl** (compat issues possible) | Both available | glibc | glibc | glibc | glibc (if glibc variant) | glibc | glibc |
| **Community** | ★★★★★ Large, active | ★★★★ Good | ★★★★★ Largest | ★★★★★ Very large | ★★★ Dedicated niche | ★★★ Small niche | ★★★ Small | ★★★★★ Growing fast |
| **Persistence** | overlayfs (built-in `lbu`) | Manual setup | `persistence.conf` + overlayfs | Manual setup | Built-in savefile/savefolder | Built-in persistent TCE | Built-in session persistence | NixOS generations |
| **Min RAM** | 256 MB | 96 MB | 256 MB | 512 MB | 256 MB | 48 MB | 256 MB | 1 GB |

---

## Persistence Mechanisms Deep-Dive

### overlayfs (Linux 3.18+, mainline)
- **How it works:** Merges a read-only lower layer (squashfs from ISO) with a writable upper layer (on USB partition). Changes go to upper; reads transparently merge both.
- **Pros:** In mainline kernel, well-maintained, efficient, supports whiteouts (deletions).
- **Cons:** Upper layer on slower USB flash; copy-up on first write of large files.
- **Used by:** Alpine (`lbu`), Debian Live, Ubuntu (casper), Kali, most modern live distros.
- **Setup:** Mount squashfs as lowerdir, ext4/fat32 partition as upperdir, tmpfs as workdir.

### aufs (legacy)
- **How it works:** Similar union filesystem, predecessor to overlayfs in live distros.
- **Pros:** Mature, well-tested in live environments, supports multiple branches.
- **Cons:** **Out of mainline kernel** (requires patching), being deprecated in favor of overlayfs.
- **Used by:** Older Puppy Linux, older Debian Live, older Ubuntu.
- **Recommendation:** Avoid for new projects; use overlayfs instead.

### dm-snapshot (device-mapper)
- **How it works:** Uses device-mapper to create a copy-on-write snapshot of a block device.
- **Pros:** Works at block level (transparent to filesystem), supports any filesystem.
- **Cons:** Fixed size snapshot, less space-efficient than overlayfs, more complex setup.
- **Used by:** Some enterprise live environments, Fedora Live (older).
- **Recommendation:** Only if you need block-level snapshots with specific filesystem requirements.

### Persistence Partition/Layout (recommended for all distros)
```
USB Drive Layout:
  Partition 1: FAT32/exFAT   - ISO contents (bootable, ~240MB-1.2GB)
  Partition 2: ext4           - persistence data (overlayfs upper) (~4-32GB)
  Partition 3: ext4           - model storage for Gemma (remaining space)

Boot parameter: boot=live persistence
Persistence config: /persistence.conf containing:
  / union
```

---

## ML/AI Tool Availability Detail

### llama.cpp / ollama on each distro:
| Distro | llama.cpp | ollama | Notes |
|---|---|---|---|
| Alpine | ✅ In repos (edge/community) | ⚠️ Build from source | musl requires specific builds; Vulkan GPU accel available |
| Void | ⚠️ Manual build | ⚠️ Manual build | glibc variant works; musl needs patches |
| Debian | ✅ Build from source, easy deps | ✅ Official install script | All build deps in repos |
| Arch | ✅ AUR packages | ✅ AUR packages | Best availability |
| Puppy | ⚠️ Manual build | ⚠️ Difficult | Limited dev tools |
| Tiny Core | ⚠️ Very difficult | ❌ | Not practical |
| Slax | ✅ Build from source (Debian repos) | ✅ Official install script | Same as Debian |
| NixOS | ✅ nixpkgs | ✅ nixpkgs | Reproducible builds |

### Gemma-specific notes:
- Gemma models via llama.cpp: GGUF format, ~2-7 GB for 2B/7B quantized
- Need: CPU with AVX2 (modern x86_64), 4+ GB RAM for 2B model, 8+ GB for 7B
- No GPU needed (CPU inference), but Vulkan/OpenBLAS acceleration helps

---

## Recommendation

### 🏆 Primary: **Alpine Linux (standard ISO)**

**Why:**
1. **Smallest practical ISO** (~240 MB) leaving maximum USB space for models
2. **Fastest boot** — minimal init, no systemd overhead, boots in ~5-8 seconds on USB 3.0
3. **llama.cpp in official repos** — no compilation needed
4. **Built-in persistence** via `lbu` (Alpine Local Backup) with overlayfs
5. **Easy remaster** with `mkimage` tool or `alpine-iso` scripts
6. **Modern kernel** (tracks latest stable)
7. **`setup-alpine`** makes initial config trivial

**Key concern:** musl libc means you need musl-compatible binaries. llama.cpp is built for musl in Alpine repos. For ollama, you'd need to build from source or use the glibc compatibility layer.

### 🥈 Runner-up: **Debian Minimal (via live-build)**

**Why:**
- **Maximum compatibility** — glibc, largest package repos, every ML tool works
- **`live-build`** is the gold standard for custom live ISO creation
- **Excellent hardware detection** (firmware-linux-nonfree available)
- **overlayfs persistence** well-documented and battle-tested
- Larger ISO (~400-650 MB) but still very manageable

### 🥉 Honorable mention: **Arch Linux (via archiso)**

- Best if you want cutting-edge everything and maximum AUR access
- Larger ISO, more work to remaster, but ultimate flexibility

---

## Quick-Start Architecture for Alpine-based Bootable LLM USB

```
┌─────────────────────────────────────┐
│         USB Flash Drive (16+ GB)    │
│                                     │
│  ┌──────────────┐ ┌──────────────┐  │
│  │  Partition 1  │ │  Partition 2  │ │
│  │  FAT32 300MB │ │  ext4 4GB     │ │
│  │  Alpine ISO  │ │  Persistence  │ │
│  │  contents    │ │  (overlayfs   │ │
│  │              │ │   upper)      │ │
│  └──────────────┘ └──────────────┘  │
│  ┌──────────────────────────────┐   │
│  │  Partition 3                  │  │
│  │  ext4 - remaining space      │  │
│  │  /opt/models/ (Gemma GGUF)  │  │
│  └──────────────────────────────┘   │
└─────────────────────────────────────┘

Boot flow: BIOS/UEFI → syslinux/GRUB → Linux kernel → initramfs →
  overlayfs (squashfs + persistence) → /sbin/init → getty (TUI)
```

### Estimated sizes:
- Alpine standard ISO: 240 MB
- llama.cpp + deps: ~50 MB
- Gemma 2B (Q4_K_M): ~1.6 GB
- Gemma 7B (Q4_K_M): ~4.4 GB
- TUI tools + configs: ~50 MB
- **Total on 16 GB USB:** OS+tools ~340 MB, 1.6-4.4 GB for model, ~11+ GB free
