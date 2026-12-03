#!/usr/bin/env bash
# Build eSIM DER parsing converter (integrated engine, no Python).
# Default: native binary. On Linux without libpcsclite, CGO is off (PC/SC stub).
# Cross-build Windows: TARGET=windows ./build.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
APP="$ROOT/app"
DIST="$ROOT/dist"
VER="$(tr -d '[:space:]' <"$ROOT/VERSION" 2>/dev/null || echo unknown)"
TARGET="${TARGET:-native}"

mkdir -p "$DIST/portable"
cd "$APP"

export CGO_ENABLED="${CGO_ENABLED:-0}"

case "$TARGET" in
  windows|win|exe)
    export GOOS=windows GOARCH="${GOARCH:-amd64}"
    OUT_NAME="eSIM_Profile_Converter.exe"
    ;;
  native|*)
    unset GOOS GOARCH 2>/dev/null || true
    if [[ "$(uname -s)" == "Windows_NT" ]] || [[ "${OS:-}" == "Windows_NT" ]]; then
      OUT_NAME="eSIM_Profile_Converter.exe"
    else
      OUT_NAME="eSIM_Profile_Converter"
    fi
    ;;
esac

echo "Building eSIM DER parser v$VER (CGO_ENABLED=$CGO_ENABLED TARGET=$TARGET)..."
go mod tidy
go build -ldflags="-s -w" -o "$DIST/$OUT_NAME" .

cp -f "$DIST/$OUT_NAME" "$ROOT/$OUT_NAME"
cp -f "$DIST/$OUT_NAME" "$DIST/portable/$OUT_NAME"

cat >"$DIST/portable/README.txt" <<EOF
eSIM DER Parsing Tool v$VER
===========================

Run: ./$OUT_NAME   (or double-click the .exe on Windows)

No Python. SAIP/eUICC profile engine is linked inside this program.
Opens a local browser UI for conversion.

Input:  DER, PEM, .rename2der, ASN.1 Value Notation text
Output: Text (Value Notation), full JSON, TLV hex dump (FAE), Annex C, DER

CLI:
  ./$OUT_NAME -cli -i profile.der -o out.txt -mode export -format text
  ./$OUT_NAME -cli -i profile.der -o out.json -mode export -format json
  ./$OUT_NAME -cli -i profile.der -o out.tlv -mode export -format tlv
  ./$OUT_NAME -cli -i profile.der -o out.annex.txt -mode export -format annex
  ./$OUT_NAME -cli -i profile.txt -o out.der -mode compile

Samples: samples/
EOF

echo ""
echo "SUCCESS"
echo "  $DIST/$OUT_NAME"
echo "  $ROOT/$OUT_NAME"
ls -la "$DIST/$OUT_NAME"
