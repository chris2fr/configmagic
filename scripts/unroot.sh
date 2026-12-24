#!/bin/sh
# Moves the projects of a hub's root folder (DEPOTS/fossil/) up into DEPOTS, with everything that
# records their name. Without --apply it only says what it would do.
#
# Run as root, with the hub AND every old site or gate serving those folders stopped. Then remove
# services.configmagic.hub.rootFolder and give the old names to services.configmagic.hub.anciensNoms.
#
#   DEPOTS=/var/fossil LISTES=/etc/…/emails sh unroot.sh [--apply]
set -eu
: "${DEPOTS:?the repositories folder}" "${LISTES:?the folder of the allowed-address lists}"
ROOT=${ROOT:-fossil}
CLES=${CLES:-/var/lib/configmagic-jetons/access-keys.json}
DEMANDES=${DEMANDES:-/var/lib/configmagic-hub/demandes}
CONSOLE=${CONSOLE:-/var/lib/configmagic-hub/console/copies}
apply=; [ "${1:-}" = --apply ] && apply=1
case $ROOT in '' | */* | . | ..) echo "ROOT must be one folder name" >&2; exit 1 ;; esac
[ -d "$DEPOTS/$ROOT" ] || { echo "no folder $DEPOTS/$ROOT" >&2; exit 1; }
[ -d "$LISTES" ] || { echo "no folder $LISTES" >&2; exit 1; }

run() { echo "  $*"; [ -z "$apply" ] || "$@"; }

# nothing moves unless every name is free
taken=
for f in "$DEPOTS/$ROOT"/* "$DEPOTS/$ROOT"/.[!.]*; do
  [ -e "$f" ] || [ -L "$f" ] || continue
  t=$DEPOTS/${f##*/}
  if [ -e "$t" ] || [ -L "$t" ]; then echo "already there: $t" >&2; taken=1; fi
done
for f in "$LISTES/$ROOT~"*.txt; do
  [ -e "$f" ] || continue
  t=$LISTES/${f##*/"$ROOT~"}
  if [ -e "$t" ]; then echo "already there: $t" >&2; taken=1; fi
done
[ -z "$taken" ] || { echo "Nothing was changed." >&2; exit 1; }

echo "Projects:"
for f in "$DEPOTS/$ROOT"/* "$DEPOTS/$ROOT"/.[!.]*; do
  [ -e "$f" ] || [ -L "$f" ] || continue
  run mv "$f" "$DEPOTS/${f##*/}"
done
echo "Allowed-address lists:"
for f in "$LISTES/$ROOT~"*.txt; do
  [ -e "$f" ] || continue
  run mv "$f" "$LISTES/${f##*/"$ROOT~"}"
done
echo "Temporary access keys and waiting requests:"
for f in "$CLES" "$DEMANDES"/*.json; do
  [ -f "$f" ] && grep -Eq "\"(project|projet)\"[[:space:]]*:[[:space:]]*\"$ROOT/" "$f" || continue
  echo "  rewrite $f"
  [ -n "$apply" ] || continue
  cp -p "$f" "$f.before-unroot"
  # written in place: the file keeps its owner and mode
  sed -E "s#(\"(project|projet)\"[[:space:]]*:[[:space:]]*\")$ROOT/#\1#g" "$f.before-unroot" > "$f"
done
for d in "$CONSOLE"/*/"$ROOT~"*; do
  [ -d "$d" ] || continue
  echo "Console copy not carried over (commit or download what is in it first): $d"
done
[ -n "$apply" ] || echo "Nothing was changed. Run again with --apply to do it."
