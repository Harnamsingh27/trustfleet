package server

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"trustfleet/gateway-go/internal/config"
	"trustfleet/gateway-go/internal/registry"
	"trustfleet/gateway-go/internal/securitylog"
	"trustfleet/gateway-go/internal/storage"
	"trustfleet/gateway-go/internal/telemetry"
)

type App struct {
	registry *registry.Registry
	store    *storage.Store
	log      *securitylog.Logger
}

func NewApp(reg *registry.Registry, store *storage.Store, logger *securitylog.Logger) *App {
	return &App{registry: reg, store: store, log: logger}
}

func Run(cfg config.Config) error {
	caCert, err := os.ReadFile(cfg.CACertPath)
	if err != nil {
		return fmt.Errorf("read CA cert: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caCert) {
		return fmt.Errorf("load CA cert pool")
	}
	reg, err := registry.Load(cfg.RegistryPath)
	if err != nil {
		return fmt.Errorf("load registry: %w", err)
	}
	app := NewApp(reg, storage.New(cfg.DataDir, cfg.EncryptionKey), securitylog.New(cfg.LogPath))
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", app.health)
	mux.HandleFunc("/v1/telemetry", app.telemetry)

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: mux,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			ClientAuth: tls.RequireAndVerifyClientCert,
			ClientCAs:  pool,
		},
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server.ListenAndServeTLS(cfg.ServerCert, cfg.ServerKey)
}

func (a *App) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (a *App) telemetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	certName, certExpiry, ok := peerIdentity(r)
	if !ok {
		_ = a.log.Write("failed_auth", "", "missing client certificate identity", nil)
		http.Error(w, "client certificate required", http.StatusUnauthorized)
		return
	}
	if time.Now().After(certExpiry) {
		_ = a.log.Write("expired_certificate", "", "client certificate is expired", map[string]interface{}{"cert_name": certName})
		http.Error(w, "expired client certificate", http.StatusUnauthorized)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		_ = a.log.Write("rejected_telemetry", "", "request body too large", nil)
		http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
		return
	}
	reading, err := telemetry.Decode(body)
	if err != nil {
		_ = a.log.Write("rejected_telemetry", "", "invalid telemetry JSON", map[string]interface{}{"error": err.Error()})
		http.Error(w, "invalid telemetry", http.StatusBadRequest)
		return
	}
	if a.registry.IsQuarantined(reading.DeviceID) {
		_ = a.log.Write("quarantine", reading.DeviceID, "quarantined device attempted telemetry", nil)
		http.Error(w, "device quarantined", http.StatusForbidden)
		return
	}
	if _, ok := a.registry.Authorized(reading.DeviceID, certName); !ok {
		_ = a.log.Write("rejected_device", reading.DeviceID, "device is not registered for this certificate", map[string]interface{}{"cert_name": certName})
		http.Error(w, "device not registered", http.StatusForbidden)
		return
	}
	if reading.Abnormal() {
		_ = a.log.Write("abnormal_telemetry", reading.DeviceID, "telemetry outside expected range", map[string]interface{}{"temperature_c": reading.TemperatureC, "voltage": reading.Voltage})
	}
	if err := a.store.Save(reading, body); err != nil {
		_ = a.log.Write("storage_error", reading.DeviceID, "failed to store encrypted telemetry", map[string]interface{}{"error": err.Error()})
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	_ = a.log.Write("accepted_telemetry", reading.DeviceID, "encrypted telemetry stored", nil)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
}

func peerIdentity(r *http.Request) (string, time.Time, bool) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return "", time.Time{}, false
	}
	cert := r.TLS.PeerCertificates[0]
	name := cert.Subject.CommonName
	if name == "" && len(cert.DNSNames) > 0 {
		name = cert.DNSNames[0]
	}
	name = strings.TrimSpace(name)
	return name, cert.NotAfter, name != ""
}
