#!/usr/bin/env python3
import argparse
import json
import random
from datetime import datetime, timezone
from pathlib import Path

import requests


def telemetry(device_id: str, abnormal: bool = False) -> dict:
    return {
        "device_id": device_id,
        "temperature_c": 112.5 if abnormal else round(random.uniform(19.0, 31.0), 2),
        "voltage": 6.2 if abnormal else round(random.uniform(3.2, 4.2), 2),
        "firmware_version": "1.0.0",
        "timestamp": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
    }


def send(root: Path, gateway: str, cert_device: str, body_device: str, abnormal: bool = False) -> None:
    cert_dir = root / "docs/certs/devices" / cert_device
    payload = telemetry(body_device, abnormal)
    response = requests.post(
        f"{gateway}/v1/telemetry",
        json=payload,
        cert=(str(cert_dir / "device.crt"), str(cert_dir / "device.key")),
        verify=str(root / "docs/certs/ca.crt"),
        timeout=5,
    )
    print(json.dumps({"request": payload, "status_code": response.status_code, "response": response.text.strip()}, indent=2))


def main() -> int:
    parser = argparse.ArgumentParser(description="TrustFleet IoT device simulator")
    parser.add_argument("--gateway", default="https://localhost:8443")
    parser.add_argument("--mode", choices=["valid", "fake", "abnormal", "all"], default="all")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    if args.mode in ("valid", "all"):
        print("Sending valid registered device telemetry")
        send(root, args.gateway, "device-001", "device-001")
    if args.mode in ("fake", "all"):
        print("Sending fake unregistered device telemetry")
        send(root, args.gateway, "device-fake", "device-fake")
    if args.mode in ("abnormal", "all"):
        print("Sending abnormal telemetry from registered device")
        send(root, args.gateway, "device-001", "device-001", abnormal=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

