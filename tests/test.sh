#!/usr/bin/env bash
# Smoke test: init, commit, secret guard, rollback.
set -euo pipefail
CM="$(cd "$(dirname "$0")/.." && pwd)/bin/configmagic"
T=$(mktemp -d); export CONFIGMAGIC_HOME="$T/home"; export USER="${USER:-tester}"
cd "$T"
"$CM" init demo >/dev/null; cd demo
echo "listen 80;" > nginx.conf
"$CM" commit -m "add nginx" >/dev/null
FIRST=$(fossil info | awk '/^checkout:/{print $2}')
echo "listen 443;" > nginx.conf
"$CM" commit -m "tls" >/dev/null
echo 'db_password = hunter2hunter2' > app.env
if "$CM" commit -m "oops" >/dev/null 2>&1; then echo "FAIL: secret committed"; exit 1; fi
echo "db_password = see vault: kv/demo/db" > app.env
"$CM" commit -m "pointer only" >/dev/null
"$CM" rollback "$FIRST" >/dev/null
grep -q "listen 80" nginx.conf || { echo "FAIL: rollback"; exit 1; }
echo "OK"
