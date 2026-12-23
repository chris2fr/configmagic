#!/bin/sh
# Download the official Fossil executables into fossil-bin/ (names as dist.sh expects),
# verifying each archive against scripts/fossil-sha256.txt.
#   scripts/fetch-fossil.sh 2.28                fetch + verify (platforms without a checksum are skipped)
#   scripts/fetch-fossil.sh --print-hashes 2.28 download and print sha256 lines to review and commit
# fossil-scm.org may answer a plain download with a "Browser Verification" page, and asks automated
# programs to clone its repository instead: that is then done, once, with an installed fossil.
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

# from_clone ARCHIVE DEST: the archive out of the site's repository, which keeps its downloads as
# "unversioned" files
from_clone() {
  command -v fossil >/dev/null || { echo "ERROR: fossil-scm.org wants a browser; install fossil so that it can be cloned instead" >&2; return 1; }
  if [ ! -f "$TMP/site.fossil" ]; then
    echo "   the site wants a browser: cloning its repository instead (a few minutes)"
    USER="${USER:-build}" HOME="$TMP" fossil clone --unversioned --no-open "${BASE%/uv}" "$TMP/site.fossil" >"$TMP/clone.log" 2>&1 ||
      { tail -5 "$TMP/clone.log" >&2; rm -f "$TMP/site.fossil"; return 1; }
  fi
  HOME="$TMP" fossil uv export "$1" "$2" -R "$TMP/site.fossil"
}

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
  if head -c 15 "$TMP/$asset" | grep -qi '<!DOCTYPE'; then
    from_clone "$asset" "$TMP/$asset" || { echo "ERROR: cannot get $asset" >&2; exit 1; }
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
