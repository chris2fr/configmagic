#!/bin/sh
# scripts/with-fossil.sh VERSION COMMAND...
# Runs COMMAND with this machine's Fossil VERSION in place to be embedded in what it builds:
# fetched and checked into fossil-bin/ the first time. COMMAND finds $BUNDLE_TAG, "bundled" or,
# where there is no official Fossil to embed (Linux on ARM), empty.
set -e
v="$1"; shift
cd "$(dirname "$0")/.."
name="fossil-$(go env GOOS)-$(go env GOARCH)"
[ "$(go env GOOS)" != windows ] || name="$name.exe"
src="fossil-bin/$name"
right() { [ -x "$src" ] && "$src" version | grep -q "version $v "; }
right || sh scripts/fetch-fossil.sh "$v"
BUNDLE_TAG=""
if right; then
  cp "$src" "internal/fossilbin/blobs/$name"
  trap 'rm -f "internal/fossilbin/blobs/$name"' EXIT
  BUNDLE_TAG=bundled
else
  echo "warning: no Fossil $v to embed for this machine: the one on the PATH will be used, install $v there" >&2
fi
export BUNDLE_TAG
"$@"
