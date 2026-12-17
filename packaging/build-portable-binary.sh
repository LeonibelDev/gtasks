#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${1:-$ROOT/dist/linux-amd64}"
GO_VERSION="${GO_VERSION:-1.26.11}"

mkdir -p "$OUT_DIR"

echo "Building portable gtasks for linux/amd64 in Ubuntu 22.04 (glibc 2.35)..."
podman run --rm \
  --ulimit nproc=4096:4096 \
  --security-opt label=disable \
  -v "$ROOT":/src:ro \
  -v "$OUT_DIR":/out \
  -e GO_VERSION="$GO_VERSION" \
  docker.io/library/ubuntu:22.04 \
  bash -euo pipefail -c '
    export DEBIAN_FRONTEND=noninteractive
    apt-get update -qq
    apt-get install -y -qq --no-install-recommends ca-certificates curl gcc libc6-dev >/dev/null
    curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -o /tmp/go.tar.gz
    tar -xzf /tmp/go.tar.gz -C /usr/local
    export PATH="/usr/local/go/bin:$PATH"
    export HOME=/tmp GOCACHE=/tmp/go-cache GOMODCACHE=/tmp/go-mod
    cd /src
    CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/gtasks .
    echo -n "Maximum required glibc: "
    objdump -T /out/gtasks | grep -o "GLIBC_[0-9.]*" | sort -Vu | tail -1
  '
echo "Portable binary: $OUT_DIR/gtasks"
