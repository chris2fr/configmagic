#!/bin/sh
# Build the two programs the Android app runs, into app/src/main/jniLibs/arm64-v8a/:
# ConfigMagic (this repository) and Fossil with OpenSSL (from their sources).
# Needs ANDROID_NDK_HOME, Go and make. VERSION=0.2.2 sets the version shown.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
: "${ANDROID_NDK_HOME:?set ANDROID_NDK_HOME to an Android NDK}"
tools="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin"
CC="$tools/aarch64-linux-android24-clang"
out="$here/app/src/main/jniLibs/arm64-v8a"
work="${WORK:-$here/build-native}"
jobs=$(getconf _NPROCESSORS_ONLN)
mkdir -p "$out" "$work"

# cgo, so that names are resolved by Android (it has no /etc/resolv.conf)
(cd "$root" && CGO_ENABLED=1 GOOS=android GOARCH=arm64 CC="$CC" \
  go build -trimpath -ldflags "-s -w -X main.version=${VERSION:-0.0.0-dev}" -o "$out/libconfigmagic.so" .)
[ "${1:-}" = "--go-only" ] && exit 0

fetch() { # url sha256 file
  [ -f "$work/$3" ] || curl -fsSL --retry 3 -o "$work/$3" "$1"
  [ -z "$2" ] && { sha256sum "$work/$3"; echo "no checksum pinned for $3" >&2; exit 1; }
  echo "$2  $work/$3" | sha256sum -c - >/dev/null
}
OPENSSL=3.0.13
OPENSSL_SHA=88525753f79d3bec27d2fa7c66aa0b92b3aa9498dafd93d7cfa4b3780cdae313
fetch "http://archive.ubuntu.com/ubuntu/pool/main/o/openssl/openssl_$OPENSSL.orig.tar.gz" "$OPENSSL_SHA" openssl.tar.gz
if [ ! -f "$work/ssl/lib/libssl.a" ]; then
  rm -rf "$work/openssl" && mkdir "$work/openssl"
  tar -xzf "$work/openssl.tar.gz" -C "$work/openssl" --strip-components=1
  (cd "$work/openssl" && export ANDROID_NDK_ROOT="$ANDROID_NDK_HOME" PATH="$tools:$PATH" &&
    ./Configure android-arm64 -D__ANDROID_API__=24 no-shared no-tests --libdir=lib \
      --prefix="$work/ssl" --openssldir=/system/etc/security >/dev/null &&
    make -j"$jobs" >/dev/null && make install_sw >/dev/null)
fi
