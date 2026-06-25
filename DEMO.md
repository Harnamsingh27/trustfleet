# Demo Guide

## 1. Prepare the Project

```bash
make setup
```

Expected output includes local CA generation, server certificate generation, two device certificates, one registered device, and signed firmware preparation.

## 2. Start the Gateway

```bash
make run
```

The gateway listens on:

```text
https://localhost:8443
```

## 3. Simulate Devices

In a second terminal:

```bash
make simulate
```

Expected behavior:

- `device-001` returns HTTP `200` with `{"status":"accepted"}`.
- `device-fake` returns HTTP `403` because it has a certificate but is not registered.
- abnormal telemetry from `device-001` is accepted but logged as suspicious.

## 4. Signed Firmware Demo

```bash
make firmware-demo
```

Expected output:

```text
Valid firmware verification:
Verified OK
Tampered firmware verification:
Verification failure
```

## 5. Generate Security Report

```bash
make security-report
```

Expected report sections:

- Event Summary
- Analyst Findings
- Recommended Actions

The report is also written to:

```text
docs/runtime/security-report.txt
```

## 6. Run Tests

```bash
make test
```

## Interview Talk Track

Start by explaining that TrustFleet treats device identity as a first-class control. Then show the local CA provisioning scripts, the Go gateway mTLS configuration, the registry match between certificate identity and telemetry `device_id`, encrypted telemetry records, and the AI security agent report. Emphasize that fake devices with valid-looking telemetry still fail because identity and registration are enforced separately.

