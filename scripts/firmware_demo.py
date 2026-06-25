#!/usr/bin/env python3
import argparse
import json
import hashlib
import subprocess
from datetime import datetime, timezone
from pathlib import Path


def run(cmd):
    subprocess.run(cmd, check=True)


def prepare(root: Path):
    fw_dir = root / "docs/firmware"
    fw_dir.mkdir(parents=True, exist_ok=True)
    firmware = fw_dir / "firmware-v1.0.0.bin"
    tampered = fw_dir / "firmware-v1.0.0-tampered.bin"
    private_key = fw_dir / "firmware_private.pem"
    public_key = fw_dir / "firmware_public.pem"
    signature = fw_dir / "firmware-v1.0.0.sig"
    firmware.write_text("TrustFleet firmware image v1.0.0\nboot=secure\ntelemetry=tls\n")
    tampered.write_text("TrustFleet firmware image v1.0.0\nboot=disabled\ntelemetry=tls\n")
    if not private_key.exists():
        run(["openssl", "genrsa", "-out", str(private_key), "2048"])
        run(["openssl", "rsa", "-in", str(private_key), "-pubout", "-out", str(public_key)])
    digest = hashlib.sha256(firmware.read_bytes()).digest()
    digest_path = fw_dir / "firmware-v1.0.0.sha256"
    digest_path.write_bytes(digest)
    run(["openssl", "dgst", "-sha256", "-sign", str(private_key), "-out", str(signature), str(firmware)])
    print(f"Prepared signed firmware: {firmware}")


def verify(path: Path, sig: Path, pub: Path) -> bool:
    result = subprocess.run(
        ["openssl", "dgst", "-sha256", "-verify", str(pub), "-signature", str(sig), str(path)],
        text=True,
        capture_output=True,
    )
    print(result.stdout.strip() or result.stderr.strip())
    return result.returncode == 0


def log_event(root: Path, event_type: str, message: str):
    log_path = root / "docs/runtime/security-events.jsonl"
    log_path.parent.mkdir(parents=True, exist_ok=True)
    event = {
        "time": datetime.now(timezone.utc).isoformat().replace("+00:00", "Z"),
        "type": event_type,
        "device_id": "firmware-update",
        "message": message,
    }
    with log_path.open("a") as handle:
        handle.write(json.dumps(event) + "\n")


def main() -> int:
    parser = argparse.ArgumentParser(description="TrustFleet signed firmware demo")
    parser.add_argument("--prepare", action="store_true")
    parser.add_argument("--verify", action="store_true")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    if args.prepare or not (root / "docs/firmware/firmware-v1.0.0.sig").exists():
        prepare(root)
    if args.verify:
        fw_dir = root / "docs/firmware"
        print("Valid firmware verification:")
        valid = verify(fw_dir / "firmware-v1.0.0.bin", fw_dir / "firmware-v1.0.0.sig", fw_dir / "firmware_public.pem")
        if valid:
            log_event(root, "firmware_verification_passed", "signed firmware verified successfully")
        print("Tampered firmware verification:")
        tampered = verify(fw_dir / "firmware-v1.0.0-tampered.bin", fw_dir / "firmware-v1.0.0.sig", fw_dir / "firmware_public.pem")
        if not tampered:
            log_event(root, "firmware_verification_failed", "tampered firmware signature verification failed")
        return 0 if valid and not tampered else 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
