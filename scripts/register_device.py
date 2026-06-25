#!/usr/bin/env python3
import json
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path


def cert_not_after(cert_path: Path) -> str:
    result = subprocess.run(
        ["openssl", "x509", "-enddate", "-noout", "-in", str(cert_path)],
        check=True,
        text=True,
        capture_output=True,
    )
    raw = result.stdout.strip().split("=", 1)[1]
    dt = datetime.strptime(raw, "%b %d %H:%M:%S %Y %Z").replace(tzinfo=timezone.utc)
    return dt.isoformat().replace("+00:00", "Z")


def main() -> int:
    if len(sys.argv) < 2:
        print("usage: scripts/register_device.py DEVICE_ID [active|quarantined]")
        return 2
    root = Path(__file__).resolve().parents[1]
    device_id = sys.argv[1]
    status = sys.argv[2] if len(sys.argv) > 2 else "active"
    registry_path = root / "docs/runtime/devices.json"
    cert_path = root / "docs/certs/devices" / device_id / "device.crt"
    if not cert_path.exists():
        print(f"device certificate missing: {cert_path}")
        return 1
    registry_path.parent.mkdir(parents=True, exist_ok=True)
    devices = []
    if registry_path.exists():
        devices = json.loads(registry_path.read_text())
    devices = [d for d in devices if d["id"] != device_id]
    devices.append(
        {
            "id": device_id,
            "certificate_cn": device_id,
            "status": status,
            "registered_at": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
            "certificate_until": cert_not_after(cert_path),
        }
    )
    registry_path.write_text(json.dumps(sorted(devices, key=lambda d: d["id"]), indent=2) + "\n")
    print(f"registered {device_id} as {status}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

