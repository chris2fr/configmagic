#!/bin/sh
# Cross-compile static binaries for every supported platform into dist/.
set -e
LDFLAGS="$1"
mkdir -p dist
for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os="${t%/*}"
  arch="${t#*/}"
  ext=""
  if [ "$os" = windows ]; then ext=".exe"; fi
  echo "building $os/$arch"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$LDFLAGS" -o "dist/configmagic-$os-$arch$ext" .
done
