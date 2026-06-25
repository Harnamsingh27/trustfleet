package server

import (
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"trustfleet/gateway-go/internal/registry"
	"trustfleet/gateway-go/internal/securitylog"
	"trustfleet/gateway-go/internal/storage"
	"trustfleet/gateway-go/internal/telemetry"
)

func TestValidDeviceAcceptedAndEncrypted(t *testing.T) {
	app, dir := testApp(t)
	body := `{"device_id":"device-001","temperature_c":22.4,"voltage":3.8,"firmware_version":"1.0.0","timestamp":"2026-01-01T00:00:00Z"}`
	req := requestWithCert(body, "device-001")
	rec := httptest.NewRecorder()

	app.telemetry(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	stored, err := os.ReadFile(filepath.Join(dir, "telemetry.jsonl"))
	if err != nil {
		t.Fatalf("read telemetry: %v", err)
	}
	if strings.Contains(string(stored), "temperature_c") || strings.Contains(string(stored), "22.4") {
		t.Fatalf("telemetry stored in plaintext: %s", string(stored))
	}
}

func TestUnknownDeviceRejected(t *testing.T) {
	app, _ := testApp(t)
	body := `{"device_id":"device-fake","temperature_c":22.4,"voltage":3.8,"firmware_version":"1.0.0","timestamp":"2026-01-01T00:00:00Z"}`
	req := requestWithCert(body, "device-fake")
	rec := httptest.NewRecorder()

	app.telemetry(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestMalformedTelemetryRejected(t *testing.T) {
	app, _ := testApp(t)
	req := requestWithCert(`{"device_id":"device-001","temperature_c":22.4}`, "device-001")
	rec := httptest.NewRecorder()

	app.telemetry(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestAbnormalTelemetryLogged(t *testing.T) {
	app, dir := testApp(t)
	body := telemetryJSON(t, telemetry.Reading{
		DeviceID:        "device-001",
		TemperatureC:    99,
		Voltage:         6.1,
		FirmwareVersion: "1.0.0",
		Timestamp:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	req := requestWithCert(body, "device-001")
	rec := httptest.NewRecorder()

	app.telemetry(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	logs, err := os.ReadFile(filepath.Join(dir, "security-events.jsonl"))
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	if !strings.Contains(string(logs), "abnormal_telemetry") {
		t.Fatalf("expected abnormal telemetry event, got %s", string(logs))
	}
}

func testApp(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	reg := &registry.Registry{Devices: map[string]registry.Device{
		"device-001": {
			ID:               "device-001",
			CertificateCN:    "device-001",
			Status:           "active",
			RegisteredAt:     time.Now().UTC(),
			CertificateUntil: time.Now().Add(24 * time.Hour).UTC(),
		},
	}}
	return NewApp(reg, storage.New(dir, "test-key"), securitylog.New(filepath.Join(dir, "security-events.jsonl"))), dir
}

func requestWithCert(body string, commonName string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/v1/telemetry", strings.NewReader(body))
	req.TLS = &tls.ConnectionState{PeerCertificates: []*x509.Certificate{{
		Subject:  pkixName(commonName),
		NotAfter: time.Now().Add(24 * time.Hour),
	}}}
	return req
}

func pkixName(commonName string) pkix.Name {
	return pkix.Name{CommonName: commonName}
}

func telemetryJSON(t *testing.T, reading telemetry.Reading) string {
	t.Helper()
	data, err := json.Marshal(reading)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
