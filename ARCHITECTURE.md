# Architecture

## Services

- `gateway-go`: Go HTTPS service that requires client certificates, validates device identity, encrypts telemetry, and writes security events.
- `device-simulator`: Python simulator that sends valid, fake, and abnormal device telemetry over mTLS.
- `ai-security-agent`: Python rule-based analyst that reads gateway security events and registry metadata.
- `scripts`: Bash and Python provisioning utilities for certificates, registry updates, rotation, firmware signing, and cleanup.

## Data Flow

1. `make certs` creates a local CA, server certificate, device certificates, a registered device entry, and signed firmware assets.
2. A device sends JSON telemetry to `POST /v1/telemetry` using its client certificate.
3. The Go gateway verifies the mTLS chain against the local CA.
4. The gateway extracts device identity from certificate common name or SAN.
5. The gateway checks that the telemetry `device_id` is active in `docs/runtime/devices.json` and matches the certificate identity.
6. Accepted telemetry is encrypted with AES-GCM and appended to `docs/data/telemetry.jsonl`.
7. Security decisions are appended to `docs/runtime/security-events.jsonl`.
8. The AI security agent summarizes suspicious events and certificate lifecycle risks.

## Trust Model

TrustFleet assumes a local lab environment. The local CA is the root of trust. The gateway trusts only client certificates signed by that CA. A device is authorized only when its certificate identity maps to an active registry entry. Possessing any CA-signed certificate is not enough if the device is not registered.

## Certificate Lifecycle

- `scripts/generate_ca.sh` creates the local root CA.
- `scripts/generate_server_cert.sh` creates a localhost gateway certificate with DNS and IP SANs.
- `scripts/generate_device_cert.sh DEVICE_ID` creates a client certificate for a device.
- `scripts/register_device.sh DEVICE_ID` records the device and certificate expiration in the registry.
- `scripts/rotate_device_cert.sh DEVICE_ID` archives the old certificate material, creates a new certificate, and updates the registry.
- `scripts/clean.sh` removes generated certificates, private keys, logs, registry data, and encrypted telemetry.

## Encryption Flow

The gateway encrypts the original telemetry JSON before writing it to disk:

1. The configured `TELEMETRY_ENCRYPTION_KEY` is hashed with SHA-256 to derive a 256-bit key for the local demo.
2. A fresh random nonce is generated for each telemetry record.
3. AES-GCM encrypts the raw JSON payload.
4. Storage contains only the algorithm, nonce, ciphertext, device ID, and minimal metadata.

This demonstrates encrypted telemetry at rest without requiring a database or external key-management service.

