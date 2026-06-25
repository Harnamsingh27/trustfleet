# TrustFleet: Secure IoT Device Identity and Encrypted Telemetry Platform

TrustFleet is a local, Docker-ready secure IoT platform that demonstrates how connected devices can be provisioned with certificates, authenticated with mutual TLS, and protected with encrypted telemetry storage. It is designed as a GitHub-ready portfolio project for roles involving IoT security, identity management, cryptography, Linux, Docker, Go, Python, Bash, automated testing, and AI agents.

## Why It Matters

Real IoT fleets need more than a telemetry endpoint. Devices require strong identity, certificate lifecycle management, encrypted data handling, signed firmware verification, and useful security monitoring. TrustFleet shows these controls in a compact local system that can be run and explained in an interview.

## Skills Demonstrated

- Go HTTPS service with mutual TLS client authentication
- Device identity verification from X.509 certificates
- Local CA, server certificates, device certificates, and certificate rotation scripts
- AES-GCM encrypted telemetry at rest
- Signed firmware verification with RSA/SHA-256
- Python IoT device simulator with valid and fake device flows
- Rule-based AI security analyst that summarizes suspicious events
- Docker Compose deployment and Linux-friendly automation
- Go tests, pytest tests, and reproducible Makefile commands

## Architecture

```mermaid
flowchart LR
    CA[Local CA] --> ServerCert[Gateway Server Cert]
    CA --> DeviceCert[Device Client Certs]
    Device[Python Device Simulator] -- mTLS JSON telemetry --> Gateway[Go Telemetry Gateway]
    Gateway --> Registry[Registered Device Registry]
    Gateway --> Enc[(AES-GCM Encrypted JSONL Telemetry)]
    Gateway --> Logs[Security Events JSONL]
    Firmware[Signed Firmware Demo] --> Logs
    Logs --> Agent[AI Security Agent Report]
    Registry --> Agent
```

## Quick Start

```bash
make setup
make run
```

In another terminal:

```bash
make simulate
make security-report
```

## Demo Commands

```bash
make certs            # generate CA, server cert, device certs, registry, firmware assets
make run              # start the Go mTLS gateway on https://localhost:8443
make simulate         # send valid, fake, and abnormal device telemetry
make firmware-demo    # verify signed firmware and reject tampered firmware
make security-report  # generate an analyst-style security report
```

## Testing

```bash
make test
```

The test suite covers registered-device acceptance, unknown-device rejection, encrypted telemetry storage, malformed telemetry rejection, firmware signature verification, tampered firmware rejection, and AI agent suspicious-event detection.

## Docker

Generate certificates before starting containers:

```bash
make certs
docker compose up --build gateway
docker compose run --rm device-simulator
docker compose run --rm ai-security-agent
```

## Security Features

- Mutual TLS requires a trusted client certificate for telemetry ingestion.
- Device IDs must match registered certificate identities.
- Unknown, quarantined, expired, or invalid devices are rejected and logged.
- Telemetry payloads are encrypted with AES-256-GCM before storage.
- Firmware updates are accepted only when the RSA/SHA-256 signature verifies.
- Security events are written as structured JSONL for automated analysis.

## Screenshots

Add screenshots or terminal captures here:

- Gateway accepting a valid device
- Gateway rejecting a fake device
- Firmware tamper verification failure
- AI security report

## Resume Bullet

Built TrustFleet, a Dockerized secure IoT telemetry platform in Go and Python featuring mutual TLS device identity, local CA provisioning, AES-GCM encrypted telemetry storage, RSA-signed firmware verification, automated tests, and a rule-based AI security agent for fleet risk reporting.

## Future Improvements

- Add certificate revocation lists or OCSP-style local revocation checks.
- Replace JSONL storage with PostgreSQL while preserving envelope encryption.
- Add SPIFFE/SPIRE-compatible workload identity.
- Add Prometheus metrics and structured OpenTelemetry traces.
- Extend the AI agent with anomaly baselines over historical telemetry.

