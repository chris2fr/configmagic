#!/bin/sh
# Install ConfigMagic on Linux for the current user, from the latest release:
#   curl -fsSL https://www.configmagic.com/install.sh | sh
#   wget -qO- https://www.configmagic.com/install.sh | sh
# It downloads the release archive, checks it against the release's SHA256SUMS.txt and runs
# the installer inside it (under ~/.local; no administrator rights). On arm64 there is no
# desktop build: the command line program alone is installed.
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
    bin="${PREFIX:-$HOME/.local}/bin"
    mkdir -p "$bin"
    cp "$tmp/$file" "$bin/configmagic"
    chmod 755 "$bin/configmagic"
    echo "Installed the command line program: $bin/configmagic ('configmagic gui' opens the interface)."
  else
    mkdir "$tmp/app"
    tar -xzf "$tmp/$file" -C "$tmp/app"
    sh "$tmp/app/install.sh"
    if command -v ldd >/dev/null 2>&1 && ldd "$tmp/app/ConfigMagic" 2>/dev/null | grep -q 'not found'; then
      echo "Note: a library is missing. ConfigMagic needs WebKitGTK 4.1 (Arch/Manjaro: sudo pacman -S webkit2gtk-4.1)."
    fi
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

main
