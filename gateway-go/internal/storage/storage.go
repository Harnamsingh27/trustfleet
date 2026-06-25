package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	tfcrypto "trustfleet/gateway-go/internal/crypto"
	"trustfleet/gateway-go/internal/telemetry"
)

type Store struct {
	dir string
	key string
}

type Record struct {
	DeviceID string            `json:"device_id"`
	Payload  tfcrypto.Envelope `json:"payload"`
	Meta     map[string]string `json:"meta"`
}

func New(dir, key string) *Store {
	return &Store{dir: dir, key: key}
}

func (s *Store) Save(reading telemetry.Reading, raw []byte) error {
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return err
	}
	env, err := tfcrypto.EncryptJSON(s.key, raw)
	if err != nil {
		return err
	}
	rec := Record{
		DeviceID: reading.DeviceID,
		Payload:  env,
		Meta: map[string]string{
			"firmware_version": reading.FirmwareVersion,
			"timestamp":        reading.Timestamp.UTC().Format("2006-01-02T15:04:05Z07:00"),
		},
	}
	encoded, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir, "telemetry.jsonl")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(encoded, '\n'))
	return err
}
