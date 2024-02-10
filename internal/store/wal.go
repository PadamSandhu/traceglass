package store

import (
	"bufio"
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
	return &WAL{
		path: path,
		file: f,
	}, nil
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

func (w *WAL) Replay() ([]otlp.NormalizedSpan, []otlp.NormalizedLog, error) {
	if w == nil || w.path == "" {
		return nil, nil, nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()

	f, err := os.Open(w.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)

	var spans []otlp.NormalizedSpan
	var logs []otlp.NormalizedLog
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var rec walRecord
		if err := json.Unmarshal(line, &rec); err != nil {
			return spans, logs, err
		}
		spans = append(spans, rec.Spans...)
		logs = append(logs, rec.Logs...)
	}
	if err := scanner.Err(); err != nil {
		return spans, logs, err
	}
	return spans, logs, nil
}

func (w *WAL) Reset() error {
	if w == nil || w.file == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.file.Close(); err != nil {
		return err
	}
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_RDWR|os.O_TRUNC|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	w.file = f
	return nil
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
