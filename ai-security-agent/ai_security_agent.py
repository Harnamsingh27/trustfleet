#!/usr/bin/env python3
import argparse
import json
from collections import Counter, defaultdict
from datetime import datetime, timezone
from pathlib import Path


def parse_time(value: str):
    if not value:
        return None
    return datetime.fromisoformat(value.replace("Z", "+00:00"))


def load_events(path: Path):
    if not path.exists():
        return []
    events = []
    for line in path.read_text().splitlines():
        if line.strip():
            events.append(json.loads(line))
    return events


def load_devices(path: Path):
    if not path.exists():
        return []
    return json.loads(path.read_text())


def analyze(events, devices):
    counts = Counter(e.get("type") for e in events)
    by_device = defaultdict(Counter)
    for event in events:
        by_device[event.get("device_id") or "unknown"][event.get("type")] += 1

    now = datetime.now(timezone.utc)
    expiring = []
    for device in devices:
        expiry = parse_time(device.get("certificate_until", ""))
        if expiry:
            days = (expiry - now).days
            if days < 0:
                expiring.append((device["id"], "expired", days))
            elif days <= 30:
                expiring.append((device["id"], "expires soon", days))

    findings = []
    for device_id, device_counts in by_device.items():
        failures = device_counts["failed_auth"] + device_counts["rejected_device"]
        if failures >= 2:
            findings.append(("High", f"{device_id}: repeated authentication or registration failures ({failures})"))
        if device_counts["abnormal_telemetry"]:
            findings.append(("Medium", f"{device_id}: abnormal telemetry values observed ({device_counts['abnormal_telemetry']})"))
        if device_counts["quarantine"]:
            findings.append(("High", f"{device_id}: quarantined device attempted to communicate"))
        if device_counts["firmware_verification_failed"]:
            findings.append(("High", f"{device_id}: firmware verification failure detected"))

    for device_id, status, days in expiring:
        findings.append(("Medium", f"{device_id}: certificate {status} ({days} days remaining)"))

    return counts, findings


def report(events, devices, counts, findings) -> str:
    lines = [
        "TrustFleet AI Security Agent Report",
        "=" * 37,
        f"Generated: {datetime.now(timezone.utc).isoformat().replace('+00:00', 'Z')}",
        f"Events analyzed: {len(events)}",
        f"Devices in registry: {len(devices)}",
        "",
        "Event Summary:",
    ]
    if counts:
        for name, count in sorted(counts.items()):
            lines.append(f"- {name}: {count}")
    else:
        lines.append("- No security events found")
    lines.extend(["", "Analyst Findings:"])
    if findings:
        for severity, text in findings:
            lines.append(f"- [{severity}] {text}")
    else:
        lines.append("- [Low] No suspicious patterns detected in the available logs")
    lines.extend(
        [
            "",
            "Recommended Actions:",
            "- Investigate repeated certificate or device registration failures.",
            "- Rotate certificates that are expired or within 30 days of expiration.",
            "- Keep quarantined devices blocked until firmware and ownership are verified.",
            "- Review abnormal telemetry for sensor faults, tampering, or unsafe operating conditions.",
        ]
    )
    return "\n".join(lines) + "\n"


def main() -> int:
    parser = argparse.ArgumentParser(description="Rule-based AI security analyst for TrustFleet")
    parser.add_argument("--events", default="docs/runtime/security-events.jsonl")
    parser.add_argument("--registry", default="docs/runtime/devices.json")
    parser.add_argument("--out", default="")
    args = parser.parse_args()
    root = Path.cwd()
    events = load_events(root / args.events)
    devices = load_devices(root / args.registry)
    counts, findings = analyze(events, devices)
    text = report(events, devices, counts, findings)
    if args.out:
        out = root / args.out
        out.parent.mkdir(parents=True, exist_ok=True)
        out.write_text(text)
    print(text, end="")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

