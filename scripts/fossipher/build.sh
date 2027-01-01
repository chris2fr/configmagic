#!/bin/sh
# Builds "fossipher": Fossil with SQLCipher in place of SQLite, so that a repository named
# *.fossipher is encrypted on disk. Configmagic uses it for the person's own project, "me".
# For Linux, macOS and Windows (in an MSYS2 MINGW64 shell). STATIC=1 links it so that it
# needs no library that a computer may lack, as the releases carry it (needs the static
# libraries too). Needs: cc, make, git, curl and OpenSSL with its headers; on macOS,
# OpenSSL is Homebrew's (brew install openssl@3), or the one OPENSSL_PREFIX names.
#   sh scripts/fossipher/build.sh [output file, default ./fossipher]
# The sources (SQLCipher's and Fossil's) can be made on one computer and used on another:
#   PREPARE=dir sh scripts/fossipher/build.sh      writes them into dir and stops
#   SOURCES=dir sh scripts/fossipher/build.sh out  builds with them
set -eu

FOSSIL=2.28
FOSSIL_SHA256=84c18824ca227e7602d2408b663c3747f754ad306ed5c73ddab959d6589538a6
SQLCIPHER=9c847bda1c2a24f1fdec634399529253163766fc

here=$(cd "$(dirname "$0")" && pwd)
out=${1:-fossipher}
case $out in /*) ;; *) out=$PWD/$out ;; esac
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

flags="-DSQLITE_HAS_CODEC -DSQLITE_EXTRA_INIT=sqlcipher_extra_init -DSQLITE_EXTRA_SHUTDOWN=sqlcipher_extra_shutdown"
os=$(uname -s)

# OpenSSL: on macOS, a folder with the static libraries only, so that nothing of Homebrew's
# is needed where the program runs
ssl= crypto=-lcrypto inc=
if [ "$os" = Darwin ]; then
  prefix=${OPENSSL_PREFIX:-$(brew --prefix openssl@3)}
  mkdir -p "$work/openssl/lib"
  cp -R "$prefix/include" "$work/openssl/include"
  cp "$prefix/lib/libssl.a" "$prefix/lib/libcrypto.a" "$work/openssl/lib/"
  ssl="--with-openssl=$work/openssl" crypto="-L$work/openssl/lib -lcrypto" inc="-I$work/openssl/include"
fi

# a site that is busy is asked again: fossil-scm.org answers 503 at times
fetch() { curl -fsSL --retry 6 --retry-delay 20 --retry-all-errors -o "$1" "$2"; }
tarball="https://fossil-scm.org/home/tarball/version-$FOSSIL/fossil-src-$FOSSIL.tar.gz"

if [ -n "${SOURCES:-}" ]; then
  src=$(cd "$SOURCES" && pwd)
else
  src="$work/sqlcipher"
  mkdir "$src"
  cd "$src"
  git init -q
  git fetch -q --depth 1 https://github.com/sqlcipher/sqlcipher "$SQLCIPHER"
  git checkout -q FETCH_HEAD
  ./configure --with-tempstore=yes CFLAGS="$flags $inc" LDFLAGS="$crypto" >/dev/null
  make sqlite3.c shell.c >/dev/null
fi
if [ -f "$src/fossil.tgz" ]; then
  cp "$src/fossil.tgz" "$work/fossil.tgz"
else
  fetch "$work/fossil.tgz" "$tarball"
fi
if command -v sha256sum >/dev/null; then sum="sha256sum"; else sum="shasum -a 256"; fi
echo "$FOSSIL_SHA256  $work/fossil.tgz" | $sum -c - >/dev/null
if [ -n "${PREPARE:-}" ]; then
  mkdir -p "$PREPARE"
  cp "$src/sqlite3.c" "$src/shell.c" "$src/sqlite3.h" "$work/fossil.tgz" "$PREPARE/"
  echo "sources in $PREPARE"
  exit 0
fi

mkdir "$work/fossil"
tar xzf "$work/fossil.tgz" -C "$work/fossil" --strip-components=1

cd "$work/fossil"
cp "$src/sqlite3.c" extsrc/sqlite3-see.c
cp "$src/shell.c" extsrc/shell-see.c
cp "$src/sqlite3.h" extsrc/sqlite3.h
git apply -p1 "$here/fossil.patch"
jobs=$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 2)
case $os in
MINGW* | MSYS*)
  # Fossil's own makefile for MinGW; OpenSSL and zlib are always linked in
  # MSYS2 names its resource compiler plain "windres", without the target in front
  sed -i -e 's/-DSQLITE_THREADSAFE=0/-DSQLITE_THREADSAFE=1/' -e 's/\$(PREFIX)windres/windres/' \
    -e 's/-lgdi32 -lcrypt32/-lgdi32 -lcrypt32 -lbcrypt/' win/Makefile.mingw
  LIB=-static make -f win/Makefile.mingw -j"$jobs" X64=1 PREFIX=x86_64-w64-mingw32- \
    TCCEXE=gcc AR=ar RANLIB=ranlib \
    USE_SEE=1 SQLITE3_ORIGIN=1 FOSSIL_ENABLE_SSL=1 \
    OPENSSLINCDIR=/mingw64/include OPENSSLLIBDIR=/mingw64/lib \
    "SEE_FLAGS.1=-DSQLITE_HAS_CODEC -DSQLITE_SHELL_DBKEY_PROC=fossil_key $flags -DSQLITE_TEMP_STORE=2" >/dev/null
  cp fossil.exe "$out"
  ;;
*)
  static=
  libs="$crypto"
  if [ -n "${STATIC:-}" ] && [ "$os" = Linux ]; then
    static=--static libs="-lcrypto -lpthread -ldl"
  fi
  ./configure $static $ssl --with-see CFLAGS="-O2 $flags $inc -DSQLITE_TEMP_STORE=2" LIBS="$libs" >/dev/null
  make -j"$jobs" >/dev/null
  cp fossil "$out"
  ;;
esac
echo "built $out"
