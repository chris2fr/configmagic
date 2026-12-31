#!/bin/sh
# Builds "fossipher": Fossil with SQLCipher in place of SQLite, so that a repository named
# *.fossipher is encrypted on disk. Configmagic uses it for the person's own project, "me".
# Tried on Linux only. STATIC=1 links it statically, as the releases carry it (needs the
# static libraries too). Needs: cc, make, git, curl and the OpenSSL headers.
#   sh scripts/fossipher/build.sh [output file, default ./fossipher]
set -eu

FOSSIL=2.28
FOSSIL_SHA256=84c18824ca227e7602d2408b663c3747f754ad306ed5c73ddab959d6589538a6
SQLCIPHER=9c847bda1c2a24f1fdec634399529253163766fc

here=$(cd "$(dirname "$0")" && pwd)
out=${1:-fossipher}
case $out in /*) ;; *) out=$PWD/$out ;; esac
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

curl -fsSL -o "$work/fossil.tgz" "https://fossil-scm.org/home/tarball/version-$FOSSIL/fossil-src-$FOSSIL.tar.gz"
echo "$FOSSIL_SHA256  $work/fossil.tgz" | sha256sum -c - >/dev/null
mkdir "$work/fossil" "$work/sqlcipher"
tar xzf "$work/fossil.tgz" -C "$work/fossil" --strip-components=1

cd "$work/sqlcipher"
git init -q
git fetch -q --depth 1 https://github.com/sqlcipher/sqlcipher "$SQLCIPHER"
git checkout -q FETCH_HEAD
flags="-DSQLITE_HAS_CODEC -DSQLITE_EXTRA_INIT=sqlcipher_extra_init -DSQLITE_EXTRA_SHUTDOWN=sqlcipher_extra_shutdown"
./configure --with-tempstore=yes CFLAGS="$flags" LDFLAGS=-lcrypto >/dev/null
make sqlite3.c shell.c >/dev/null

cd "$work/fossil"
cp ../sqlcipher/sqlite3.c extsrc/sqlite3-see.c
cp ../sqlcipher/shell.c extsrc/shell-see.c
cp ../sqlcipher/sqlite3.h extsrc/sqlite3.h
git apply -p1 "$here/fossil.patch"
if [ -n "${STATIC:-}" ]; then
  ./configure --static --with-see CFLAGS="-O2 $flags -DSQLITE_TEMP_STORE=2" LIBS="-lcrypto -lpthread -ldl" >/dev/null
else
  ./configure --with-see CFLAGS="-O2 $flags -DSQLITE_TEMP_STORE=2" LIBS=-lcrypto >/dev/null
fi
make -j"$(nproc)" >/dev/null
cp fossil "$out"
echo "built $out"
