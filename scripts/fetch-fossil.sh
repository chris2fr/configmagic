#!/bin/sh
# Download the official Fossil executables into fossil-bin/ (names as dist.sh expects),
# verifying each archive against scripts/fossil-sha256.txt.
#   scripts/fetch-fossil.sh 2.28                fetch + verify (platforms without a checksum are skipped)
#   scripts/fetch-fossil.sh --print-hashes 2.28 download and print sha256 lines to review and commit
# Asset names follow https://fossil-scm.org/home/uv/download.html; check them there when bumping.
set -e
PRINT=""
if [ "$1" = "--print-hashes" ]; then PRINT=1; shift; fi
V="${1:?usage: fetch-fossil.sh [--print-hashes] VERSION}"
BASE="${FOSSIL_BASE:-https://fossil-scm.org/home/uv}"
SUMS="$(dirname "$0")/fossil-sha256.txt"
OUT=fossil-bin
mkdir -p "$OUT"
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

# target-name  archive  member-in-archive
while read -r target asset member; do
  [ -n "$target" ] || continue
  url="$BASE/$asset"
  echo "== $target ($asset)"
  want=$(grep -F " $asset" "$SUMS" 2>/dev/null | cut -d' ' -f1 | head -n1 || true)
  if [ -z "$PRINT" ] && [ -z "$want" ]; then echo "   no pinned checksum in fossil-sha256.txt: skipped"; continue; fi
  if ! curl -fsSL --retry 3 -o "$TMP/$asset" "$url"; then
    if [ -n "$PRINT" ]; then echo "   not found: $url"; continue; fi
    echo "ERROR: cannot download $url" >&2; exit 1
  fi
  sum=$(sha256sum "$TMP/$asset" | cut -d' ' -f1)
  if [ -n "$PRINT" ]; then echo "$sum  $asset"; continue; fi
  if [ "$sum" != "$want" ]; then echo "ERROR: checksum mismatch for $asset" >&2; exit 1; fi
  mkdir "$TMP/x-$target"
  case "$asset" in
    *.zip) unzip -q -o "$TMP/$asset" -d "$TMP/x-$target" ;;
    *) tar -xzf "$TMP/$asset" -C "$TMP/x-$target" ;;
  esac
  cp "$TMP/x-$target/$member" "$OUT/fossil-$target"
  chmod +x "$OUT/fossil-$target"
  echo "   ok -> $OUT/fossil-$target"
done <<LIST
linux-amd64 fossil-linux-x64-$V.tar.gz fossil
darwin-amd64 fossil-mac-x64-$V.tar.gz fossil
darwin-arm64 fossil-mac-arm-$V.tar.gz fossil
windows-amd64.exe fossil-w64-$V.zip fossil.exe
windows-arm64.exe fossil-win-arm-$V.zip fossil.exe
LIST
(cd "$OUT" && ls)
