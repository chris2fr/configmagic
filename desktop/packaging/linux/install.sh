#!/bin/sh
# Install ConfigMagic for the current user: program, menu entry and icon.
#   ./install.sh            installs under ~/.local
#   PREFIX=/usr sudo -E ./install.sh   system-wide
# Run it from the folder that holds ConfigMagic, configmagic.desktop and configmagic.svg.
set -e
here="$(cd "$(dirname "$0")" && pwd)"
PREFIX="${PREFIX:-$HOME/.local}"
install -Dm755 "$here/ConfigMagic" "$PREFIX/bin/ConfigMagic"
install -Dm644 "$here/configmagic.svg" "$PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg"
install -Dm644 "$here/configmagic.desktop" "$PREFIX/share/applications/configmagic.desktop"
# Absolute Exec so the menu entry works even when ~/.local/bin is not on PATH.
sed -i "s|^Exec=.*|Exec=$PREFIX/bin/ConfigMagic|" "$PREFIX/share/applications/configmagic.desktop"
command -v update-desktop-database >/dev/null && update-desktop-database "$PREFIX/share/applications" 2>/dev/null || true
command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q -t "$PREFIX/share/icons/hicolor" 2>/dev/null || true
echo "Installed to $PREFIX. Look for ConfigMagic in your application menu."
echo "Remove with: rm $PREFIX/bin/ConfigMagic $PREFIX/share/applications/configmagic.desktop $PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg"
