#!/bin/sh
# Cross-compile static binaries for every supported platform into dist/:
# configmagic-<os>-<arch> (the program) and configmagic-server-<os>-<arch> and configmagic-hub-<os>-<arch> (the server side).
#   scripts/dist.sh "<ldflags>"            plain builds (need Fossil installed)
#   BUNDLE=1 scripts/dist.sh "<ldflags>"   embed Fossil from fossil-bin/
# fossil-bin/ holds one official Fossil executable per target, named
# fossil-<os>-<arch>[.exe]; a target with none is built without Fossil.
set -e
LDFLAGS="$1"
BLOBS=internal/fossilbin/blobs
mkdir -p dist
if [ -n "$BUNDLE" ] && [ -f fossil-bin/SHA256SUMS ]; then
  (cd fossil-bin && sha256sum -c --ignore-missing SHA256SUMS)
fi
for t in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os="${t%/*}"
  arch="${t#*/}"
  ext=""
  if [ "$os" = windows ]; then ext=".exe"; fi
  tags=""
  name="fossil-$os-$arch$ext"
  src="fossil-bin/$name"
  # No native Apple-silicon Fossil: embed the Intel one, which runs through Rosetta 2.
  if [ "$os/$arch" = darwin/arm64 ] && [ ! -f "$src" ] && [ -f fossil-bin/fossil-darwin-amd64 ]; then
    src=fossil-bin/fossil-darwin-amd64
  fi
  if [ -n "$BUNDLE" ] && [ -f "$src" ]; then
    cp "$src" "$BLOBS/$name"
    tags="-tags bundled"
    echo "building $os/$arch (with Fossil)"
  else
    echo "building $os/$arch"
  fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build $tags -trimpath -ldflags "$LDFLAGS" -o "dist/configmagic-$os-$arch$ext" .
  # the server program (administration site, accounts, request page, front door)
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build $tags -trimpath -ldflags "$LDFLAGS" -o "dist/configmagic-server-$os-$arch$ext" ./cmd/configmagic-server
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build $tags -trimpath -ldflags "$LDFLAGS" -o "dist/configmagic-hub-$os-$arch$ext" ./cmd/configmagic-hub
  rm -f "$BLOBS/$name"
done
