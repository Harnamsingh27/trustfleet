#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "usage: scripts/rotate_device_cert.sh DEVICE_ID"
  exit 2
fi

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEVICE_ID="$1"
BACKUP_DIR="$ROOT_DIR/docs/certs/devices/$DEVICE_ID/rotation-$(date -u +%Y%m%d%H%M%S)"
mkdir -p "$BACKUP_DIR"

if [[ -f "$ROOT_DIR/docs/certs/devices/$DEVICE_ID/device.crt" ]]; then
  mv "$ROOT_DIR/docs/certs/devices/$DEVICE_ID/device."* "$BACKUP_DIR/" 2>/dev/null || true
fi

"$ROOT_DIR/scripts/generate_device_cert.sh" "$DEVICE_ID" 365
"$ROOT_DIR/scripts/register_device.sh" "$DEVICE_ID" active
echo "Rotated certificate for $DEVICE_ID"

