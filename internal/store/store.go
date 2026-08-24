package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// FileStore persists JSON records and text blobs under one data directory.
// JSON records live in <kind>.jsonl append-only files, single records are
// written atomically to <kind> files, and counters use <kind> numbers.
type FileStore struct {
	dir string
	mu  sync.Mutex
}

// Open creates the data directory (if needed) and returns a FileStore.
func Open(dir string) (*FileStore, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	return &FileStore{dir: abs}, nil
}

func (s *FileStore) pathFor(kind string) (string, error) {
	clean := strings.Trim(kind, "/")
	if clean == "" {
		return "", fmt.Errorf("store: empty kind")
	}
	for _, part := range strings.Split(clean, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("store: invalid kind %q", kind)
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				return "", fmt.Errorf("store: invalid character in kind %q", kind)
			}
		}
	}
	return filepath.Join(s.dir, filepath.FromSlash(clean)), nil
}

// Append marshals v as one JSON line and fsyncs it onto <kind>.jsonl.
func (s *FileStore) Append(kind string, v any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path, err := s.pathFor(kind)
	if err != nil {
		return err
	}
	line, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.appendLine(path, line)
}

func (s *FileStore) appendLine(path string, line []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path+".jsonl", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		_ = f.Close()
		return err
	}
	if err := syncFile(f); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// Overwrite atomically replaces <kind> with the JSON encoding of v.
func (s *FileStore) Overwrite(kind string, v any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.overwriteJSON(kind, v)
}

func (s *FileStore) overwriteJSON(kind string, v any) error {
	path, err := s.pathFor(kind)
	if err != nil {
		return err
	}
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.writeAtomic(path, data)
}

// WriteText atomically replaces <kind> with raw text content.
func (s *FileStore) WriteText(kind string, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path, err := s.pathFor(kind)
	if err != nil {
		return err
	}
	return s.writeAtomic(path, []byte(text))
}

func (s *FileStore) writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := syncPath(tmp); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}

// Read decodes the JSON document stored at <kind> into into.
func (s *FileStore) Read(kind string, into any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	path, err := s.pathFor(kind)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

// ReadText returns the raw text document stored at <kind>.
func (s *FileStore) ReadText(kind string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path, err := s.pathFor(kind)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ReadLines returns every JSON line stored at <kind>.jsonl.
func (s *FileStore) ReadLines(kind string) ([][]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path, err := s.pathFor(kind)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path + ".jsonl")
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lines [][]byte
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		lines = append(lines, []byte(line))
	}
	return lines, nil
}

// Names returns the sorted basenames of single-record files under prefix.
func (s *FileStore) Names(prefix string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dir, err := s.pathFor(prefix)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".tmp") {
			continue
		}
		names = append(names, strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
	}
	sort.Strings(names)
	return names, nil
}
