#!/bin/sh
cd "$(dirname "$0")"
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64) B=bin/augenzwilling-macos-arm64 ;;
  Darwin-*)     B=bin/augenzwilling-macos-amd64 ;;
  *)            B=bin/augenzwilling-linux-amd64 ;;
esac
chmod +x "$B"
exec "$B" -open "$@"
