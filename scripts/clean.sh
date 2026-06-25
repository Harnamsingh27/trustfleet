#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
rm -rf "$ROOT_DIR/docs/certs" "$ROOT_DIR/docs/runtime" "$ROOT_DIR/docs/data"
mkdir -p "$ROOT_DIR/docs/certs" "$ROOT_DIR/docs/runtime" "$ROOT_DIR/docs/data"
echo "Removed generated certificates, private keys, registry, logs, and telemetry."

