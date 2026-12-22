#!/usr/bin/env bash
# Checks of the administration site (nixosModules.admin), run on the server: an
# X-Forwarded-Email header sent by a client must open nothing, and serve-admin must
# listen on the loopback only. It prints no address; the forged one is made up.
#
#   verifier-admin.sh <public host name> <portAdmin> <portFront>
set -uo pipefail
[ $# -eq 3 ] || { echo "usage: $0 <host> <portAdmin> <portFront>" >&2; exit 2; }
host=$1 port=$2 front=$3
forged="x-test-forge@exemple.invalid"
failed=0
ok() { echo "ok   $1"; }
ko() { echo "FAIL $1"; failed=1; }

if ! systemctl is-active --quiet configmagic-admin.service 2>/dev/null; then
  ko "configmagic-admin.service is not running"
  exit 1
fi

# refused NAME URL: a request with the forged header and no sign-in must not get a page.
refused() {
  code=$(curl -s -o /dev/null -m 15 -w '%{http_code}' -H "X-Forwarded-Email: $forged" "$2" 2>/dev/null)
  case "$code" in
    301 | 302 | 303 | 307 | 308 | 401 | 403) ok "$1: forged header refused (HTTP $code)" ;;
    *) ko "$1: expected a redirect or a refusal, got HTTP $code" ;;
  esac
}
refused "public" "https://$host/"
refused "nginx" "http://127.0.0.1:$front/"

listening=$(ss -ltn 2>/dev/null | awk -v p=":$port" '$4 ~ p"$" {print $4}')
if [ -z "$listening" ]; then
  ko "nothing listens on port $port"
elif printf '%s\n' "$listening" | grep -qv -E '^(127\.0\.0\.1|\[::1\]):'; then
  ko "serve-admin listens beyond the loopback"
else
  ok "serve-admin listens on the loopback only"
fi
exit $failed
