#!/usr/bin/env bash
# build-installer.sh ARCH  (amd64|arm64), run from desktop/ after "wails build".
# Writes ../dist/ConfigMagic-windows-ARCH-setup.exe. Needs NSIS (makensis).
set -euo pipefail
arch=$1
here=$(cd "$(dirname "$0")" && pwd)
desktop=$(cd "$here/../.." && pwd)
mkdir -p "$desktop/../dist"

nsis=$(command -v makensis || true)
if [ -z "$nsis" ]; then
  nsis="/c/Program Files (x86)/NSIS/makensis.exe"
  [ -x "$nsis" ] || choco install nsis -y --no-progress >&2
fi

version=${TAG:-${GITHUB_REF_NAME:-}}
version=${version#v}
version=${version%%-*} # a pre-release (v1.2.3-rc1) carries the number of the release it prepares
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || version=0.0.0

# makensis on Windows wants Windows paths
win() { if command -v cygpath >/dev/null; then cygpath -w "$1"; else printf '%s' "$1"; fi; }
opt=-D; [ -n "${MSYSTEM:-}" ] && export MSYS2_ARG_CONV_EXCL='*'

args=("${opt}VERSION=$version"
  "${opt}APP=$(win "$desktop/build/bin/ConfigMagic.exe")"
  "${opt}OUT=$(win "$(cd "$desktop/../dist" && pwd)/ConfigMagic-windows-$arch-setup.exe")")
cli="$desktop/../cli-dist/configmagic-windows-$arch.exe"
if [ -f "$cli" ]; then args+=("${opt}CLI=$(win "$cli")"); fi
# set by the release workflow for a release, see RELEASE.md
case ${WINDOWS_SIGNING:-} in azure | pfx) args+=("${opt}SIGN") ;; esac

"$nsis" "${args[@]}" "$(win "$here/installer.nsi")"
