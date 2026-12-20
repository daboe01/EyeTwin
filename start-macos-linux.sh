#!/bin/sh
# Startet den Augenzwilling. Fehlt das fertige Programm (z. B. nach git clone),
# wird es mit Go aus dem Quelltext gebaut.
cd "$(dirname "$0")"
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) B=bin/augenzwilling-macos-arm64 ;;
  Darwin-*)     B=bin/augenzwilling-macos-amd64 ;;
  *)            B=bin/augenzwilling-linux-amd64 ;;
esac
if [ ! -f "$B" ]; then
  if command -v go >/dev/null 2>&1; then
    echo "Baue $B aus dem Quelltext …"
    mkdir -p bin
    go build -o "$B" ./cmd/server || exit 1
  else
    echo "Programm $B fehlt und Go ist nicht installiert."
    echo "Entweder Go installieren (brew install go) oder den Ordner bin/ aus dem Zip-Paket hierher kopieren."
    exit 1
  fi
fi
chmod +x "$B"
exec "$B" -open "$@"
