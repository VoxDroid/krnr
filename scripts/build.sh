#!/usr/bin/env bash
set -euo pipefail

GOOS=${GOOS:-$(go env GOOS)}
GOARCH=${GOARCH:-$(go env GOARCH)}
VERSION=${VERSION:-$(git describe --tags --always 2>/dev/null || echo "v2.0.0")}
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
EXT=""
if [ "$GOOS" = "windows" ]; then
  EXT=".exe"
fi

mkdir -p dist
OUT="dist/krnr-${GOOS}-${GOARCH}${EXT}"
echo "Building ${OUT} (${VERSION})..."
CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" go build -trimpath \
  -ldflags "-s -w -X github.com/VoxDroid/krnr/internal/version.Version=${VERSION} -X github.com/VoxDroid/krnr/internal/version.Commit=${COMMIT} -X github.com/VoxDroid/krnr/internal/version.BuildDate=${BUILD_DATE}" \
  -o "${OUT}" .
