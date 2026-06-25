#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CERT_DIR="$ROOT_DIR/docs/certs"
mkdir -p "$CERT_DIR"

if [[ -f "$CERT_DIR/ca.key" || -f "$CERT_DIR/ca.crt" ]]; then
  echo "CA already exists in docs/certs. Run make clean first to regenerate it."
  exit 0
fi

openssl genrsa -out "$CERT_DIR/ca.key" 4096
openssl req -x509 -new -nodes -key "$CERT_DIR/ca.key" -sha256 -days 3650 \
  -subj "/CN=TrustFleet Local CA/O=TrustFleet" \
  -out "$CERT_DIR/ca.crt"

echo "Generated local CA: $CERT_DIR/ca.crt"

