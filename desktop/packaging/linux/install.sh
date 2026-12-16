#!/bin/sh
# Install ConfigMagic for the current user: program, menu entry and icon.
#   ./install.sh            installs under ~/.local
#   PREFIX=/usr sudo -E ./install.sh   system-wide
# Works from the unpacked release folder, or from desktop/packaging/linux in a source checkout after `just desktop`.
set -e
here="$(cd "$(dirname "$0")" && pwd)"
PREFIX="${PREFIX:-$HOME/.local}"
# The release tarball has ConfigMagic next to this script; a source checkout has it in desktop/build/bin.
bin="$here/ConfigMagic"
[ -f "$bin" ] || bin="$here/../../build/bin/ConfigMagic"
[ -f "$bin" ] || { echo "ConfigMagic program not found. Unpack the release .tar.gz and run install.sh from there, or build it with 'just desktop' first." >&2; exit 1; }
install -Dm755 "$bin" "$PREFIX/bin/ConfigMagic"
install -Dm644 "$here/configmagic.svg" "$PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg"
install -Dm644 "$here/configmagic.desktop" "$PREFIX/share/applications/configmagic.desktop"
# Absolute Exec so the menu entry works even when ~/.local/bin is not on PATH.
sed -i "s|^Exec=.*|Exec=$PREFIX/bin/ConfigMagic|" "$PREFIX/share/applications/configmagic.desktop"
command -v update-desktop-database >/dev/null && update-desktop-database "$PREFIX/share/applications" 2>/dev/null || true
command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q -t "$PREFIX/share/icons/hicolor" 2>/dev/null || true
echo "Installed to $PREFIX. Look for ConfigMagic in your application menu."
echo "Remove with: rm $PREFIX/bin/ConfigMagic $PREFIX/share/applications/configmagic.desktop $PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg"
