package telemetry

import (
	"encoding/json"
	"errors"
	"time"
)

type Reading struct {
	DeviceID        string    `json:"device_id"`
	TemperatureC    float64   `json:"temperature_c"`
	Voltage         float64   `json:"voltage"`
	FirmwareVersion string    `json:"firmware_version"`
	Timestamp       time.Time `json:"timestamp"`
}

func Decode(data []byte) (Reading, error) {
	var r Reading
	if err := json.Unmarshal(data, &r); err != nil {
		return Reading{}, err
	}
	if r.DeviceID == "" {
		return Reading{}, errors.New("missing device_id")
	}
	if r.FirmwareVersion == "" {
		return Reading{}, errors.New("missing firmware_version")
	}
	if r.Timestamp.IsZero() {
		return Reading{}, errors.New("missing timestamp")
	}
	if r.Voltage <= 0 {
		return Reading{}, errors.New("voltage must be positive")
	}
	return r, nil
}

func (r Reading) Abnormal() bool {
	return r.TemperatureC < -40 || r.TemperatureC > 85 || r.Voltage < 2.7 || r.Voltage > 5.5
}
