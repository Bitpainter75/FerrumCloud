#!/usr/bin/env bash
# Erzeugt die Symbole für Startbildschirm und Browser aus branding/FerrumCloud_Icon.svg, wie in
# FerrumPix: deckend quadratisch auf dem App-Hintergrund, das Logo mittig. "any" mit 86 % der
# Kantenlänge, "maskable" mit 72 % (Android schneidet rund oder als Squircle zu und braucht
# einen sicheren Innenbereich). Braucht rsvg-convert und ImageMagick.
set -euo pipefail
cd "$(dirname "$0")/.."
SRC=branding/FerrumCloud_Icon.svg
OUT=web/public
BG='#0B0E11'
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

icon() { # Größe, Anteil in Prozent, Zieldatei
  local size=$1 pct=$2 dst=$3
  local inner=$(( size * pct / 100 ))
  rsvg-convert -w "$inner" -h "$inner" -o "$TMP/logo.png" "$SRC"
  magick -size "${size}x${size}" "xc:$BG" "$TMP/logo.png" -gravity center -composite \
    -alpha off -strip "PNG24:$dst"
}

icon 192 86 "$OUT/icon-192.png"
icon 512 86 "$OUT/icon-512.png"
icon 180 86 "$OUT/apple-touch-icon.png"
icon 192 72 "$OUT/icon-maskable-192.png"
icon 512 72 "$OUT/icon-maskable-512.png"
echo "Symbole geschrieben nach $OUT"
