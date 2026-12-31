#!/bin/sh
# Install Configmagic: program, menu entry and icon.
#   ./install.sh               asks: just for you (~/.local) or for all users (/usr/local, with sudo)
#   ./install.sh --me          just for you, without asking (also what happens with no terminal to ask on)
#   ./install.sh --all-users   for everyone on this computer
#   PREFIX=/some/dir ./install.sh   somewhere else
# Works from the unpacked release folder, or from desktop/packaging/linux in a source checkout after `just desktop`.
set -e
here="$(cd "$(dirname "$0")" && pwd)"
scope=
for a in "$@"; do
  case "$a" in
    --me) scope=me ;;
    --all-users) scope=all ;;
    *) echo "usage: install.sh [--me | --all-users]" >&2; exit 2 ;;
  esac
done
if [ -z "$scope" ] && [ -z "${PREFIX:-}" ]; then
  if [ "$(id -u)" = 0 ]; then scope=all # run with sudo: root's own folder would help nobody
  elif (: </dev/tty) 2>/dev/null; then
    printf 'Install ConfigMagic\n  1) just for me, in ~/.local (no password)\n  2) for all users of this computer, in /usr/local (asks for an administrator password)\nChoice [1]: ' >/dev/tty
    read -r answer </dev/tty || answer=
    case "$answer" in 2) scope=all ;; "" | 1) scope=me ;; *) echo "Please answer 1 or 2: nothing was installed." >&2; exit 1 ;; esac
  fi
fi
if [ "$scope" = all ]; then
  PREFIX="${PREFIX:-/usr/local}"
  if [ "$(id -u)" != 0 ]; then
    as_root="$(command -v sudo || command -v doas)" || { echo "Installing for all users needs sudo (or run this script as root)." >&2; exit 1; }
    if [ -e "$HOME/.local/bin/ConfigMagic" ]; then
      echo "Note: you also have Configmagic in $HOME/.local, which you will keep getting instead of the one for all users until you remove it."
    fi
    exec "$as_root" env PREFIX="$PREFIX" sh "$here/$(basename "$0")" --all-users
  fi
  umask 022 # everyone must be able to read what is installed
fi
PREFIX="${PREFIX:-$HOME/.local}"
# Menu entries and the launcher need absolute paths: make a relative PREFIX absolute.
case "$PREFIX" in /*) ;; *) mkdir -p "$PREFIX" && PREFIX="$(cd "$PREFIX" && pwd)" ;; esac
# The release tarball has Configmagic next to this script; a source checkout has it in desktop/build/bin.
bin="$here/ConfigMagic"
[ -f "$bin" ] || bin="$here/../../build/bin/ConfigMagic"
[ -f "$bin" ] || { echo "Configmagic program not found. Unpack the release .tar.gz and run install.sh from there, or build it with 'just desktop' first." >&2; exit 1; }
install -Dm755 "$bin" "$PREFIX/bin/ConfigMagic"
# The command line program, in lower case: `configmagic` does more than open the window (clone, sync, serve, login,
# `configmagic gui`...). The release archive has it next to this script; a source checkout has it after `just build`.
cli="$here/configmagic"
[ -f "$cli" ] || cli="$here/../../../configmagic"
if [ -f "$cli" ]; then install -Dm755 "$cli" "$PREFIX/bin/configmagic"
else echo "Note: the command line program 'configmagic' was not found next to install.sh; get it from the release page (configmagic-linux-amd64) or run 'just build'." >&2; fi
# cmcli: the short name of "configmagic cli", unless something else already has it
if [ -e "$PREFIX/bin/configmagic" ] && { [ ! -e "$PREFIX/bin/cmcli" ] || [ -L "$PREFIX/bin/cmcli" ]; }; then
    ln -sf configmagic "$PREFIX/bin/cmcli"
fi
# the manual page: the release folder has it; a source checkout keeps it in docs/man
man="$here/configmagic.1"; [ -f "$man" ] || man="$here/../../../docs/man/configmagic.1"
[ -f "$man" ] && install -Dm644 "$man" "$PREFIX/share/man/man1/configmagic.1"
install -Dm644 "$here/configmagic.svg" "$PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg"
# A bitmap too, for launchers and panels that do not read SVG (the release folder has it; a source checkout has it in desktop/build).
png="$here/configmagic.png"; [ -f "$png" ] || png="$here/../../build/appicon.png"
[ -f "$png" ] && install -Dm644 "$png" "$PREFIX/share/icons/hicolor/512x512/apps/configmagic.png"
# The entry is named ConfigMagic.desktop: on Wayland KDE and GNOME find a window's icon by the
# application id the program announces, which is "ConfigMagic". (Earlier installs wrote configmagic.desktop.)
app="$PREFIX/share/applications/ConfigMagic.desktop"
rm -f "$PREFIX/share/applications/configmagic.desktop"
install -Dm644 "$here/configmagic.desktop" "$app"
# Absolute Exec so the menu entry works even when ~/.local/bin is not on PATH.
sed -i "s|^Exec=.*|Exec=$PREFIX/bin/ConfigMagic %u|" "$app"
# The icon by absolute path too: it shows even before the system rebuilds its icon cache, and an
# old cache cannot keep showing a previous logo. (Removing the entry removes the files it names.)
sed -i "s|^StartupWMClass=.*|StartupWMClass=ConfigMagic|" "$app"
sed -i "s|^Icon=.*|Icon=$PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg|" "$app"
command -v update-desktop-database >/dev/null && update-desktop-database "$PREFIX/share/applications" 2>/dev/null || true
command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q -f -t "$PREFIX/share/icons/hicolor" 2>/dev/null || true
# KDE keeps its own cache of the menu entries: rebuild it so the icon shows without signing out.
for k in kbuildsycoca6 kbuildsycoca5; do command -v "$k" >/dev/null && { "$k" >/dev/null 2>&1 || true; break; }; done
echo "Installed to $PREFIX. Look for Configmagic in your application menu."
command -v xdg-icon-resource >/dev/null && xdg-icon-resource forceupdate 2>/dev/null || true
echo "If the old icon still shows, sign out and in again, or run: gtk-update-icon-cache -f -t $PREFIX/share/icons/hicolor"
undo="rm"; [ "$(id -u)" = 0 ] && undo="sudo rm" # root installed it, so root removes it
echo "Remove with: $undo $PREFIX/bin/ConfigMagic $PREFIX/bin/configmagic $PREFIX/bin/cmcli $PREFIX/share/man/man1/configmagic.1 $PREFIX/share/applications/ConfigMagic.desktop $PREFIX/share/icons/hicolor/scalable/apps/configmagic.svg $PREFIX/share/icons/hicolor/512x512/apps/configmagic.png"
