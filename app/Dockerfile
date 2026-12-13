# Stage 1: Builder
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache ca-certificates && \
    printf 'podinfo:x:10001:10001::/:/sbin/nologin\n' > /etc/passwd.podinfo && \
    printf 'podinfo:x:10001:\n' > /etc/group.podinfo

WORKDIR /app

# Download dependencies first (better Docker caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy rest of source code
COPY . .

# Build statically linked multi-arch binary (no CGO, works on scratch)
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev
ARG REVISION=unknown
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -mod=readonly \
    -trimpath \
    -tags timetzdata \
    -ldflags="-w -s -X github.com/stefanprodan/podinfo/pkg/version.VERSION=${VERSION} -X github.com/stefanprodan/podinfo/pkg/version.REVISION=${REVISION}" \
    -o podinfo ./cmd/podinfo

# Stage 2: Production
FROM scratch

LABEL org.opencontainers.image.title="podinfo" \
      org.opencontainers.image.source="https://github.com/gg-push/secure-k8s-pipeline"

WORKDIR /

# Copy CA bundle and minimal non-root passwd/group entries
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /etc/passwd.podinfo /etc/passwd
COPY --from=builder /etc/group.podinfo /etc/group

# Copy compiled binary from builder stage
COPY --from=builder /app/podinfo /podinfo

# Copy UI assets (Podinfo needs this to serve its webpage)
COPY --from=builder /app/ui /ui

# Run as high non-root UID/GID >= 10000 (satisfies Checkov CKV_K8S_40)
USER 10001:10001

# Expose default HTTP port
EXPOSE 9898

ENTRYPOINT ["/podinfo"]
