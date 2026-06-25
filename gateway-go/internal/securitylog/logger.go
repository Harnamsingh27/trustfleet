package securitylog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Event struct {
	Time     time.Time              `json:"time"`
	Type     string                 `json:"type"`
	DeviceID string                 `json:"device_id,omitempty"`
	Message  string                 `json:"message"`
	Details  map[string]interface{} `json:"details,omitempty"`
}

type Logger struct {
	path string
	mu   sync.Mutex
}

func New(path string) *Logger {
	return &Logger{path: path}
}

func (l *Logger) Write(eventType, deviceID, message string, details map[string]interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(l.path), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	event := Event{
		Time:     time.Now().UTC(),
		Type:     eventType,
		DeviceID: deviceID,
		Message:  message,
		Details:  details,
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = f.Write(append(encoded, '\n'))
	return err
}
