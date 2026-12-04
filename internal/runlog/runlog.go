// Package runlog persists a structured record of each completed run so the
// web UI can show run history and per-task timelines. Each run lives in its
// own directory:
//
//	<dir>/runs/<run-id>/record.json   structured metadata
//	<dir>/runs/<run-id>/log.txt       full run log
package runlog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Task is the per-task result recorded for one run.
type Task struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Stage    int       `json:"stage"`
	Status   string    `json:"status"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Duration float64   `json:"durationSecs"`
	Error    string    `json:"error,omitempty"`
	AppPath  string    `json:"appPath,omitempty"`
	Params   string    `json:"params,omitempty"`
}

// Record is one completed run.
type Record struct {
	ID       string    `json:"id"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Duration float64   `json:"durationSecs"`
	Tasklist string    `json:"tasklist"`
	LogFile  string    `json:"logFile,omitempty"`
	Operator string    `json:"operator,omitempty"`
	Total    int       `json:"total"`
	Failed   int       `json:"failed"`
	Tasks    []Task    `json:"tasks"`
}

// Store persists run records under dir/runs, one directory per run.
type Store struct {
	dir string
	mu  sync.Mutex
}

// Open returns a Store rooted at dir (records live under dir/runs).
func Open(dir string) *Store {
	return &Store{dir: filepath.Join(dir, "runs")}
}

// LogPath returns the run log path for a run id.
func (s *Store) LogPath(id string) string {
	return filepath.Join(s.dir, id, "log.txt")
}

// Save writes a record to <dir>/<id>/record.json atomically.
func (s *Store) Save(r *Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	runDir := filepath.Join(s.dir, r.ID)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return err
	}
	stored := *r
	stored.LogFile = "" // the log path is derived from the run id
	data, err := json.MarshalIndent(&stored, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(runDir, ".record-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(runDir, "record.json"))
}

// List returns all records, newest first.
func (s *Store) List() ([]*Record, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []*Record
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.dir, e.Name(), "record.json"))
		if err != nil {
			continue
		}
		var r Record
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		r.LogFile = s.LogPath(r.ID)
		out = append(out, &r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.After(out[j].Start) })
	return out, nil
}

// Get returns one record by id.
func (s *Store) Get(id string) (*Record, error) {
	b, err := os.ReadFile(filepath.Join(s.dir, id, "record.json"))
	if err != nil {
		return nil, err
	}
	var r Record
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	r.LogFile = s.LogPath(r.ID)
	return &r, nil
}

// Delete removes a run directory (record + log).
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.RemoveAll(filepath.Join(s.dir, id))
}

// Migrate converts the legacy flat layout (runs/*.json + YYYYMMDD/*.log) to
// the per-run directory layout (runs/<id>/record.json + log.txt). It is
// idempotent: after migration no flat .json files remain.
func (s *Store) Migrate() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		oldPath := filepath.Join(s.dir, e.Name())
		b, err := os.ReadFile(oldPath)
		if err != nil {
			continue
		}
		var r Record
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		id := r.ID
		if id == "" {
			id = strings.TrimSuffix(e.Name(), ".json")
		}
		runDir := filepath.Join(s.dir, id)
		if err := os.MkdirAll(runDir, 0o755); err != nil {
			return err
		}
		// Move the legacy log (if it still exists) into the run directory.
		if r.LogFile != "" {
			legacy := r.LogFile
			if !filepath.IsAbs(legacy) {
				legacy = filepath.Join(filepath.Dir(s.dir), legacy)
			}
			if _, err := os.Stat(legacy); err == nil {
				_ = os.Rename(legacy, filepath.Join(runDir, "log.txt"))
			}
		}
		r.LogFile = ""
		data, err := json.MarshalIndent(&r, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(runDir, "record.json"), data, 0o644); err != nil {
			return err
		}
		if err := os.Remove(oldPath); err != nil {
			return err
		}
	}
	return nil
}
