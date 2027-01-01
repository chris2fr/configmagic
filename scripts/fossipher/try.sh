#!/bin/sh
# Checks a fossipher just built: it makes an encrypted repository, commits in it and reads
# it back, and (without failing the check) clones a public project over HTTPS.
#   sh scripts/fossipher/try.sh /full/path/to/fossipher
set -eu
f=$1
d=$(mktemp -d)
trap 'rm -rf "$d"' EXIT
mkdir "$d/home" "$d/work"
export FOSSIL_HOME="$d/home" USER=ci FOSSIL_SEE_KEY=ci-only-key
cd "$d"
"$f" version -v | grep -i -E 'version|ssl|see'
"$f" init t.fossipher >/dev/null
test "$(head -c 15 t.fossipher | tr -d '\0')" != "SQLite format 3"
cd work
"$f" open ../t.fossipher >/dev/null
echo mine >note.txt
"$f" add note.txt >/dev/null
"$f" commit -m "a note" --no-warnings >/dev/null
test "$("$f" cat note.txt)" = mine
"$f" close >/dev/null
cd ..
if [ "$(uname -s)" = Darwin ]; then export SSL_CERT_FILE=/etc/ssl/cert.pem; fi
"$f" clone --nocompress https://configmagic.com/f/configmagic c.fossipher </dev/null >clone.log 2>&1 ||
  { tail -5 clone.log; echo "::warning::the clone over HTTPS failed"; }
echo "encrypts, commits and reads back"
