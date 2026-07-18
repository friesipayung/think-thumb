# Think-Thumb Alpine ISO Build Environment
# Usage: docker build -t think-thumb-builder .
#        docker run --rm -v $(pwd):/build think-thumb-builder -c "make build"

FROM alpine:3.21

# System build dependencies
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
    git \
    bash \
    curl \
    make \
    gcc

# Install Go 1.26 (Alpine's Go is too old for our deps)
RUN wget -q https://go.dev/dl/go1.26.0.linux-amd64.tar.gz -O /tmp/go.tar.gz && \
    tar -C /usr/local -xzf /tmp/go.tar.gz && \
    rm /tmp/go.tar.gz && \
    ln -sf /usr/local/go/bin/go /usr/local/bin/go && \
    ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt

ENV PATH="/usr/local/go/bin:${PATH}"

# Create build user
RUN adduser -D builder && addgroup builder abuild

# Generate signing key (non-interactive)
RUN su builder -c "abuild-keygen -a -n"

# Clone aports (GitHub mirror — GitLab sometimes returns 403)
RUN git clone --depth=1 https://github.com/alpinelinux/aports.git /aports

ENV ALPINE_APORTS="/aports"

WORKDIR /build

ENTRYPOINT ["bash"]
CMD ["scripts/mkiso.sh", "--help"]
