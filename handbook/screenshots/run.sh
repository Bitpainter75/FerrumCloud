#!/usr/bin/env bash
# Erzeugt alle Screenshots des Handbuchs mit Demodaten in einem frischen, temporären
# Datenordner. Fasst nie ./data oder andere echte Daten an.
#
#   handbook/screenshots/run.sh            # bauen, Server starten, seed, Screenshots de und en
#   NO_BUILD=1 handbook/screenshots/run.sh # ohne make build
#   LANGS=de ONLY=files,docs handbook/screenshots/run.sh
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/../.." && pwd)"
cd "$repo"

if [[ -z "${NO_BUILD:-}" ]]; then
  make build
fi
if [[ ! -d "$here/node_modules/playwright-core" ]]; then
  (cd "$here" && npm install --no-audit --no-fund)
fi

# Freier Port: der Kern vergibt ihn, Python ist im Aufbau ohnehin nötig (WeasyPrint).
port="${PORT:-$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')}"
tmp="$(mktemp -d -t ferrumcloud-handbook-XXXXXX)"
data="$tmp/data"
mkdir -p "$data"
server_pid=""

cleanup() {
  if [[ -n "$server_pid" ]]; then
    kill "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
  fi
  if [[ -z "${KEEP_TMP:-}" ]]; then
    rm -rf "$tmp"
  else
    echo "Temp-Ordner bleibt: $tmp"
  fi
}
trap cleanup EXIT

export FC_BASE="http://127.0.0.1:$port"
export FC_TMP="$tmp"
export TZ="${TZ:-Europe/Berlin}"

echo "Server auf $FC_BASE, Daten in $data"
# Ohne Netz für ausgehende Abrufe: kein Proxy, und die Demo legt nichts an, was das Netz braucht,
# außer Einträgen, deren Antworten shots.mjs vortäuscht.
FERRUMCLOUD_MAIL2PDF="$repo/docker/mail2pdf.py" FERRUMCLOUD_PDFKIT="$repo/docker/pdfkit.py" \
  "$repo/bin/ferrumcloud" -listen "127.0.0.1:$port" -data "$data" >"$tmp/server.log" 2>&1 &
server_pid=$!

for _ in $(seq 1 100); do
  if curl -fs "$FC_BASE/api/health" >/dev/null 2>&1; then break; fi
  sleep 0.2
done
curl -fs "$FC_BASE/api/health" >/dev/null || { echo "Server startet nicht"; cat "$tmp/server.log"; exit 1; }

langs="${LANGS:-de en}"
failed=0
# Erst die Ersteinrichtung abbilden, solange es noch kein Konto gibt.
for l in $langs; do
  node "$here/shots.mjs" --phase setup --lang "$l" || failed=1
done
node "$here/seed.mjs"
for l in $langs; do
  node "$here/shots.mjs" --phase main --lang "$l" || failed=1
done

du -ch "$repo"/handbook/site/*/images/*.png | tail -1
if [[ $failed -ne 0 ]]; then
  echo "Mindestens ein Screenshot ist fehlgeschlagen (siehe FEHLER oben)."
  exit 1
fi
echo "Fertig. Bilder unter handbook/site/<sprache>/images/"
