import subprocess
from pathlib import Path


def test_firmware_demo_valid_and_tampered_verification():
    root = Path(__file__).resolve().parents[1]
    result = subprocess.run(
        ["python3", "scripts/firmware_demo.py", "--prepare", "--verify"],
        cwd=root,
        text=True,
        capture_output=True,
        check=True,
    )

    assert "Valid firmware verification:" in result.stdout
    assert "Verified OK" in result.stdout
    assert "Tampered firmware verification:" in result.stdout
    assert "verification failure" in result.stdout.lower()
