#!/bin/sh
# The Chrome and Firefox packages of the browser extension (browser/), in dist/ or $1.
#   scripts/build-browser-ext.sh [out-dir] [version, such as 1.2.3]
set -eu
cd "$(dirname "$0")/.."
out="$(mkdir -p "${1:-dist}" && cd "${1:-dist}" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cp -R browser/. "$tmp"
rm -rf "$tmp/test" "$tmp/README.md"
if [ -n "${2:-}" ]; then
  sed "s/\"version\": \"[0-9.]*\"/\"version\": \"$2\"/" browser/manifest.json > "$tmp/manifest.json"
fi
for b in chrome firefox; do
  rm -f "$out/ConfigMagic-$b.zip"
  (cd "$tmp" && zip -qr -X "$out/ConfigMagic-$b.zip" .)
done
echo "$out/ConfigMagic-chrome.zip $out/ConfigMagic-firefox.zip"
