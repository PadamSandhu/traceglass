package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/padamsandhu/traceglass/internal/otlp"
)

type walRecord struct {
	Spans []otlp.NormalizedSpan `json:"spans,omitempty"`
	Logs  []otlp.NormalizedLog  `json:"logs,omitempty"`
}

type WAL struct {
	mu   sync.Mutex
	path string
	file *os.File
}

func OpenWAL(path string) (*WAL, error) {
	if path == "" {
		return &WAL{}, nil
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &WAL{path: path, file: f}, nil
}

func (w *WAL) Append(spans []otlp.NormalizedSpan, logs []otlp.NormalizedLog) error {
	if w == nil || w.file == nil {
		return nil
	}
	if len(spans) == 0 && len(logs) == 0 {
		return nil
	}
	payload, err := json.Marshal(walRecord{Spans: spans, Logs: logs})
	if err != nil {
		return err
	}
	payload = append(payload, '\n')

	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	_, err = w.file.Write(payload)
	return err
}

func (w *WAL) Close() error {
	if w == nil || w.file == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	err := w.file.Close()
	w.file = nil
	return err
}
