#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
"$ROOT_DIR/scripts/generate_server_cert.sh"
"$ROOT_DIR/scripts/generate_device_cert.sh" device-001 365
"$ROOT_DIR/scripts/generate_device_cert.sh" device-fake 365
"$ROOT_DIR/scripts/register_device.sh" device-001 active
python3 "$ROOT_DIR/scripts/firmware_demo.py" --prepare
echo "TrustFleet demo materials are ready."

