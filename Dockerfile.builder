# Think-Thumb Alpine ISO Build Environment
# Usage: docker build -t think-thumb-builder .
#        docker run --rm -v $(pwd):/build think-thumb-builder

FROM alpine:3.21

# Build dependencies
RUN apk add --no-cache \
    alpine-sdk \
    abuild \
    alpine-conf \
    syslinux \
    xorriso \
    squashfs-tools \
    grub \
    grub-efi \
    grub-bios \
    mtools \
    dosfstools \
    go \
    git \
    bash \
    curl \
    make

# Create build user
RUN adduser -D builder && addgroup builder abuild

# Clone aports for mkimage
RUN git clone --depth=1 https://gitlab.alpinelinux.org/alpine/aports.git /aports

# Generate signing key (non-interactive)
RUN su builder -c "abuild-keygen -a -n"

WORKDIR /build

ENTRYPOINT ["bash", "scripts/mkiso.sh"]
CMD ["--help"]
