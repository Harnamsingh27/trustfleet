package config

import "os"

type Config struct {
	Addr          string
	CACertPath    string
	ServerCert    string
	ServerKey     string
	RegistryPath  string
	DataDir       string
	LogPath       string
	EncryptionKey string
	FirmwarePub   string
}

func FromEnv() Config {
	return Config{
		Addr:          env("GATEWAY_ADDR", ":8443"),
		CACertPath:    env("CA_CERT", "docs/certs/ca.crt"),
		ServerCert:    env("SERVER_CERT", "docs/certs/server.crt"),
		ServerKey:     env("SERVER_KEY", "docs/certs/server.key"),
		RegistryPath:  env("DEVICE_REGISTRY", "docs/runtime/devices.json"),
		DataDir:       env("DATA_DIR", "docs/data"),
		LogPath:       env("SECURITY_LOG", "docs/runtime/security-events.jsonl"),
		EncryptionKey: env("TELEMETRY_ENCRYPTION_KEY", "dev-only-32-byte-key-change-me!!"),
		FirmwarePub:   env("FIRMWARE_PUBLIC_KEY", "docs/firmware/firmware_public.pem"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
