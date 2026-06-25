import importlib.util
import json
from pathlib import Path


def load_agent():
    root = Path(__file__).resolve().parents[1]
    spec = importlib.util.spec_from_file_location(
        "ai_security_agent", root / "ai-security-agent/ai_security_agent.py"
    )
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def test_ai_security_agent_detects_suspicious_events():
    agent = load_agent()
    events = [
        {"type": "rejected_device", "device_id": "device-fake", "message": "not registered"},
        {"type": "rejected_device", "device_id": "device-fake", "message": "not registered"},
        {"type": "abnormal_telemetry", "device_id": "device-001", "message": "hot"},
        {"type": "quarantine", "device_id": "device-009", "message": "blocked"},
        {"type": "firmware_verification_failed", "device_id": "device-001", "message": "bad signature"},
    ]
    devices = [{"id": "device-001", "certificate_until": "2026-01-01T00:00:00Z"}]

    counts, findings = agent.analyze(events, devices)
    output = agent.report(events, devices, counts, findings)

    assert "repeated authentication or registration failures" in output
    assert "abnormal telemetry" in output
    assert "quarantined device" in output
    assert "firmware verification failure" in output


def test_agent_loads_jsonl_events(tmp_path):
    agent = load_agent()
    path = tmp_path / "security-events.jsonl"
    path.write_text(
        "\n".join(
            json.dumps(event)
            for event in [
                {"type": "accepted_telemetry", "device_id": "device-001"},
                {"type": "rejected_device", "device_id": "device-fake"},
            ]
        )
        + "\n"
    )

    events = agent.load_events(path)

    assert len(events) == 2
    assert events[1]["device_id"] == "device-fake"

