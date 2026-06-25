# Security

## Threat Model

TrustFleet models a small IoT fleet where attackers may attempt to:

- Send telemetry without a client certificate.
- Use a valid CA-signed certificate for an unregistered device.
- Spoof one device ID while presenting a different certificate.
- Replay malformed or abnormal telemetry.
- Install tampered firmware.
- Hide suspicious activity in noisy logs.

## Security Controls

- Mutual TLS is required for telemetry ingestion.
- Client certificates must chain to the local CA.
- Device ID and certificate identity must match an active registry entry.
- Quarantined devices are blocked.
- Expired client certificates are rejected by the gateway logic.
- Telemetry payloads are encrypted at rest with AES-GCM.
- Firmware signatures are verified before accepting an update.
- Security events are structured as JSONL for auditability and automated analysis.
- Generated private keys, certificates, logs, registry files, and telemetry files are ignored by Git.

## Known Limitations

- The local CA private key is stored on disk for demo purposes.
- Certificate revocation is represented by registry status, not CRLs or OCSP.
- AES key handling is simplified with an environment variable and SHA-256 derivation.
- The AI security agent is intentionally rule-based and does not call an external model.
- The JSONL store is suitable for a portfolio demo, not high-volume production telemetry.

## Safe Local-Only Assumptions

TrustFleet does not include offensive tooling, exploit code, malware, or cloud dependencies. It is intended for local defensive security education and interview demonstration. Do not reuse the generated local CA or demo encryption key for real systems.

