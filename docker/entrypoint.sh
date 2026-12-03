#!/bin/sh
# Start im Container: FerrumNix läuft als der Benutzer mit PUID und PGID (Vorgabe 1000). Auf
# einem Synology sind das die Nummern des Kontos, dem die Freigaben gehören; dann bekommen neue
# Dateien den richtigen Besitzer. Das Skript läuft als root, legt den Datenordner passend an und
# gibt die Rechte danach ab; FerrumNix selbst läuft nie als root.
set -eu

PUID="${PUID:-1000}"
PGID="${PGID:-1000}"

case "$PUID$PGID" in
  *[!0-9]*) echo "ferrumnix: PUID and PGID must be numbers" >&2; exit 2 ;;
esac

if [ "$(id -u)" = "0" ]; then
  if [ "$PUID" = "0" ]; then
    echo "ferrumnix: refusing to run as root, set PUID to an ordinary user" >&2
    exit 2
  fi
  # Früherer Name FERRUMCLOUD_DATA gilt weiter als Rückfall.
  data="${FERRUMNIX_DATA:-${FERRUMCLOUD_DATA:-/data}}"
  mkdir -p "$data"
  # Nur den Datenordner selbst und seinen Inhalt; eingehängte Freigaben des NAS werden nie
  # angefasst. Geprüft werden der Ordner und alles direkt darin (Datenbank samt -wal und -shm,
  # secret.key): legt etwa ein "docker compose exec" ohne -u dort als root eine Datei an, kann
  # FerrumNix die Datenbank sonst nicht mehr öffnen.
  if [ "$(stat -c %u:%g "$data")" != "$PUID:$PGID" ] || [ -n "$(find "$data" -mindepth 1 -maxdepth 1 \( \! -user "$PUID" -o \! -group "$PGID" \) -print -quit)" ]; then
    echo "ferrumnix: giving $data to $PUID:$PGID"
    chown -R "$PUID:$PGID" "$data"
  fi
  if ! su-exec "$PUID:$PGID" sh -c 'test -w "$1" && test -x "$1"' _ "$data"; then
    echo "ferrumnix: $data is not writable for $PUID:$PGID; check the folder permissions on the host (on a Synology also the ACL of the shared folder)" >&2
    exit 1
  fi
  if [ -e "$data/ferrumnix.db" ] && ! su-exec "$PUID:$PGID" sh -c 'test -r "$1" && test -w "$1"' _ "$data/ferrumnix.db"; then
    echo "ferrumnix: $data/ferrumnix.db is not readable and writable for $PUID:$PGID" >&2
    exit 1
  fi
  # ssh (Backup mit Borg) bricht ohne Eintrag in /etc/passwd ab ("No user exists for uid").
  # Docker legt für eine fremde Nummer keinen an, also hier: Konto "ferrumnix" mit PUID,
  # Gruppe mit PGID, falls es sie noch nicht gibt. Nur beim ersten Start des Containers nötig.
  if ! awk -F: -v id="$PGID" '$3 == id { found = 1 } END { exit !found }' /etc/group; then
    gname=ferrumnix
    grep -q "^$gname:" /etc/group && gname="ferrumnix$PGID"
    echo "$gname:x:$PGID:" >> /etc/group
  fi
  if ! awk -F: -v id="$PUID" '$3 == id { found = 1 } END { exit !found }' /etc/passwd; then
    uname=ferrumnix
    grep -q "^$uname:" /etc/passwd && uname="ferrumnix$PUID"
    echo "$uname:x:$PUID:$PGID:FerrumNix:$data:/sbin/nologin" >> /etc/passwd
  fi
  export HOME="$data"
  exec su-exec "$PUID:$PGID" /usr/local/bin/ferrumnix "$@"
fi

exec /usr/local/bin/ferrumnix "$@"
