# AGENTS.md

## Project Layout

- `gateway-go/`: Go mTLS telemetry gateway, encryption, registry checks, firmware verification, and Go tests.
- `device-simulator/`: Python simulator for valid, fake, and abnormal devices.
- `ai-security-agent/`: Python rule-based security analyst.
- `scripts/`: Local CA, certificate, registration, rotation, cleanup, and firmware scripts.
- `tests/`: pytest coverage for Python scripts and agent behavior.
- `docs/`: Generated runtime data locations and architecture/security documentation support.

## Commands

- `make setup`: create Python venv, install Python dependencies, and generate demo materials.
- `make certs`: generate CA, gateway cert, device certs, registry, and firmware materials.
- `make run`: run the Go gateway locally.
- `make simulate`: send valid, fake, and abnormal telemetry.
- `make test`: run Go tests and pytest.
- `make security-report`: generate the AI analyst report.
- `make firmware-demo`: run signed firmware verification, including tamper failure.
- `make clean`: remove generated certs, keys, logs, registry, and encrypted telemetry.

## Coding Standards

- Keep code simple and readable.
- Prefer explicit error messages over silent failures.
- Keep security decisions logged as structured JSONL events.
- Keep Go code formatted with `gofmt`.
- Keep Python scripts compatible with Python 3.10+.

## Test Expectations

Changes to gateway authorization, storage, firmware verification, or security reporting should include tests. Run:

```bash
make test
```

before finishing work.

## Sensitive Files

Do not commit generated certificates, private keys, real secrets, runtime logs, device registry files, encrypted telemetry, or generated firmware signing materials. These are intentionally ignored in `.gitignore`.

