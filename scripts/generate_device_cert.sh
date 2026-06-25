#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "usage: scripts/generate_device_cert.sh DEVICE_ID [DAYS]"
  exit 2
fi

DEVICE_ID="$1"
DAYS="${2:-365}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CERT_DIR="$ROOT_DIR/docs/certs/devices/$DEVICE_ID"
mkdir -p "$CERT_DIR"

"$ROOT_DIR/scripts/generate_ca.sh"

openssl genrsa -out "$CERT_DIR/device.key" 2048
openssl req -new -key "$CERT_DIR/device.key" \
  -subj "/CN=$DEVICE_ID/O=TrustFleet Device" \
  -out "$CERT_DIR/device.csr"

cat > "$CERT_DIR/device.ext" <<EXT
authorityKeyIdentifier=keyid,issuer
basicConstraints=CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = clientAuth
subjectAltName = DNS:$DEVICE_ID
EXT

openssl x509 -req -in "$CERT_DIR/device.csr" -CA "$ROOT_DIR/docs/certs/ca.crt" -CAkey "$ROOT_DIR/docs/certs/ca.key" \
  -CAcreateserial -out "$CERT_DIR/device.crt" -days "$DAYS" -sha256 -extfile "$CERT_DIR/device.ext"

echo "Generated device certificate for $DEVICE_ID: $CERT_DIR/device.crt"

