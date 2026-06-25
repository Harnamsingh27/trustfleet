package registry

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type Device struct {
	ID               string    `json:"id"`
	CertificateCN    string    `json:"certificate_cn"`
	Status           string    `json:"status"`
	RegisteredAt     time.Time `json:"registered_at"`
	CertificateUntil time.Time `json:"certificate_until,omitempty"`
}

type Registry struct {
	Devices map[string]Device
}

func Load(path string) (*Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Registry{Devices: map[string]Device{}}, nil
		}
		return nil, err
	}
	var devices []Device
	if err := json.Unmarshal(data, &devices); err != nil {
		return nil, err
	}
	reg := &Registry{Devices: map[string]Device{}}
	for _, d := range devices {
		reg.Devices[d.ID] = d
	}
	return reg, nil
}

func (r *Registry) Authorized(deviceID, certName string) (Device, bool) {
	d, ok := r.Devices[deviceID]
	if !ok || d.Status != "active" {
		return Device{}, false
	}
	return d, d.CertificateCN == certName
}

func (r *Registry) IsQuarantined(deviceID string) bool {
	d, ok := r.Devices[deviceID]
	return ok && d.Status == "quarantined"
}
