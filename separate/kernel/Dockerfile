# The ready-made kernel, from the release of the kernel repository. The checksum is
# checked, so a changed file stops the build.
FROM alpine:3.22 AS fetch
ARG KERNEL_VERSION=1.1.2
ARG TARGETARCH
RUN apk add --no-cache curl
WORKDIR /dl
RUN base="https://github.com/gopcorn/kernel/releases/download/kernel/v${KERNEL_VERSION}" \
 && curl -fsSL -o kernel "$base/kernel-linux-${TARGETARCH}" \
 && curl -fsSL -o checksums.txt "$base/checksums.txt" \
 && grep " kernel-linux-${TARGETARCH}\$" checksums.txt | sed "s/kernel-linux-${TARGETARCH}/kernel/" | sha256sum -c - \
 && chmod +x kernel

FROM alpine:3.22
RUN adduser -D -u 10001 kernel \
 && mkdir -p /run/shop /data && chown 10001 /run/shop /data
COPY --from=fetch /dl/kernel /usr/local/bin/kernel
USER 10001
ENTRYPOINT ["kernel"]
