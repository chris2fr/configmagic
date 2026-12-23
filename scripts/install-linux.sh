#!/bin/sh
# Install ConfigMagic on Linux from the latest release, just for you or for all users:
#   wget -qO- https://www.configmagic.com/install.sh | sh
#   curl -fsSL https://www.configmagic.com/install.sh | sh
# It downloads the release archive, checks it against the release's SHA256SUMS.txt and runs
# the installer inside it. It asks whether to install just for you (~/.local, no password) or
# for all users (/usr/local, with sudo); with no terminal to ask on, just for you. To say it
# beforehand: ... | sh -s -- --me      or      ... | sh -s -- --all-users
# On arm64 there is no desktop build: the command line program alone is installed.
#   VERSION=v0.2.0   a given release instead of the latest
#   PREFIX=/some/dir where to install
set -eu

# Everything is in main, called on the last line: a download cut short runs nothing.
main() {
  repo="https://github.com/chris2fr/configmagic/releases"
  [ "$(uname -s)" = Linux ] || die "this installer is for Linux: see https://www.configmagic.com/en/download/"
  case "$(uname -m)" in
    x86_64 | amd64) file=ConfigMagic-linux-amd64.tar.gz ;;
    aarch64 | arm64) file=configmagic-linux-arm64 ;;
    *) die "no build for this processor ($(uname -m))" ;;
  esac
  command -v sha256sum >/dev/null 2>&1 || die "sha256sum is needed to check the download"
  choose "$@"
  if [ -n "${VERSION:-}" ]; then from="$repo/download/$VERSION"; else from="$repo/latest/download"; fi

  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM
  echo "Downloading $file..."
  fetch "$from/$file" "$tmp/$file"
  fetch "$from/SHA256SUMS.txt" "$tmp/SHA256SUMS.txt"
  # exactly this file's line: the check must not pass because the file is not listed
  awk -v f="$file" '$2 == f || $2 == "*" f' "$tmp/SHA256SUMS.txt" >"$tmp/sum"
  [ -s "$tmp/sum" ] || die "$file is not listed in SHA256SUMS.txt"
  (cd "$tmp" && sha256sum -c sum >/dev/null) || die "the download does not match SHA256SUMS.txt: nothing was installed"

  if [ "$file" = configmagic-linux-arm64 ]; then
    bin="$prefix/bin"
    $as_root mkdir -p "$bin"
    $as_root cp "$tmp/$file" "$bin/configmagic"
    $as_root chmod 755 "$bin/configmagic"
    echo "Installed the command line program: $bin/configmagic ('configmagic gui' opens the interface)."
  else
    mkdir "$tmp/app"
    tar -xzf "$tmp/$file" -C "$tmp/app"
    # with PREFIX given, the installer inside asks nothing (older releases know nothing else)
    $as_root env PREFIX="$prefix" sh "$tmp/app/install.sh"
    if command -v ldd >/dev/null 2>&1 && ldd "$tmp/app/ConfigMagic" 2>/dev/null | grep -q 'not found'; then
      echo "Note: a library is missing. ConfigMagic needs WebKitGTK 4.1 (Arch/Manjaro: sudo pacman -S webkit2gtk-4.1)."
    fi
  fi
  # an earlier install for this person alone comes before the one for everybody
  if [ "$scope" = all ] && { [ -e "$HOME/.local/bin/configmagic" ] || [ -e "$HOME/.local/bin/ConfigMagic" ]; }; then
    echo "Note: you also have ConfigMagic in $HOME/.local, which you will keep getting instead of this one. To remove it:"
    echo "  rm -f ~/.local/bin/ConfigMagic ~/.local/bin/configmagic ~/.local/share/applications/ConfigMagic.desktop"
  fi
}

# Sets scope (me, all), prefix and as_root (empty, or the command that gives administrator rights).
choose() {
  scope=
  as_root=
  for a in "$@"; do
    case "$a" in
      --me) scope=me ;;
      --all-users) scope=all ;;
      *) die "unknown option $a (--me or --all-users)" ;;
    esac
  done
  if [ -z "$scope" ] && [ -z "${PREFIX:-}" ]; then
    if [ "$(id -u)" = 0 ]; then
      scope=all # run with sudo: root's own folder would help nobody
    elif (: </dev/tty) 2>/dev/null; then
      # the script itself may be coming through the pipe, so the answer is read from the terminal
      printf 'Install ConfigMagic\n  1) just for me, in ~/.local (no password)\n  2) for all users of this computer, in /usr/local (asks for an administrator password)\nChoice [1]: ' >/dev/tty
      read -r answer </dev/tty || answer=
      case "$answer" in 2) scope=all ;; "" | 1) scope=me ;; *) die "please answer 1 or 2: nothing was installed" ;; esac
    fi
  fi
  if [ "$scope" = all ]; then
    prefix="${PREFIX:-/usr/local}"
    if [ "$(id -u)" != 0 ]; then
      as_root="$(command -v sudo || command -v doas)" || die "installing for all users needs sudo"
    fi
    umask 022
  else
    prefix="${PREFIX:-$HOME/.local}"
  fi
}

die() {
  echo "ConfigMagic install: $1" >&2
  exit 1
}

fetch() { # address, file
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --proto '=https' -o "$2" "$1" || die "could not download $1"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$2" "$1" || die "could not download $1"
  else
    die "curl or wget is needed"
  fi
}

main "$@"
