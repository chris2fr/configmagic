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
# A bitmap too, for launchers and panels that do not read SVG (the release folder has it; a source checkout has it in desktop/build).
png="$here/configmagic.png"; [ -f "$png" ] || png="$here/../../build/appicon.png"
[ -f "$png" ] && install -Dm644 "$png" "$PREFIX/share/icons/hicolor/512x512/apps/configmagic.png"
install -Dm644 "$here/configmagic.desktop" "$PREFIX/share/applications/configmagic.desktop"
# Absolute Exec so the menu entry works even when ~/.local/bin is not on PATH.
sed -i "s|^Exec=.*|Exec=$PREFIX/bin/ConfigMagic %u|" "$PREFIX/share/applications/configmagic.desktop"
# The icon by absolute path too: it shows even before the system rebuilds its icon cache, and an
# old cache cannot keep showing a previous logo. (Removing the entry removes the files it names.)
sed -i "s|^Icon=.*|Icon=$PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg|" "$PREFIX/share/applications/configmagic.desktop"
# On Wayland the window icon is looked up by the application id the program announces, which is
# its file name ("ConfigMagic") for builds before v0.1.14 and "configmagic" since. A hidden second
# entry answers to the first name, so KDE, GNOME and others find the icon either way.
sed -e 's|^StartupWMClass=.*|StartupWMClass=ConfigMagic|' -e '/^NoDisplay=/d' -e '/^MimeType=/d' -e 's|^Terminal=false|Terminal=false\nNoDisplay=true|' \
  "$PREFIX/share/applications/configmagic.desktop" > "$PREFIX/share/applications/ConfigMagic.desktop"
command -v update-desktop-database >/dev/null && update-desktop-database "$PREFIX/share/applications" 2>/dev/null || true
command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q -f -t "$PREFIX/share/icons/hicolor" 2>/dev/null || true
# KDE keeps its own cache of the menu entries: rebuild it so the icon shows without signing out.
for k in kbuildsycoca6 kbuildsycoca5; do command -v "$k" >/dev/null && { "$k" >/dev/null 2>&1 || true; break; }; done
echo "Installed to $PREFIX. Look for ConfigMagic in your application menu."
command -v xdg-icon-resource >/dev/null && xdg-icon-resource forceupdate 2>/dev/null || true
echo "If the old icon still shows, sign out and in again, or run: gtk-update-icon-cache -f -t $PREFIX/share/icons/hicolor"
echo "Remove with: rm $PREFIX/bin/ConfigMagic $PREFIX/share/applications/configmagic.desktop $PREFIX/share/applications/ConfigMagic.desktop $PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg $PREFIX/share/icons/hicolor/512x512/apps/configmagic.png"
