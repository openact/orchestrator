// Package runlog persists a structured record of each completed run so the
// web UI can show run history and per-task timelines. Records are stored as
// one JSON file per run under <dir>/runs/.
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
	LogFile  string    `json:"logFile"`
	Operator string    `json:"operator,omitempty"`
	Total    int       `json:"total"`
	Failed   int       `json:"failed"`
	Tasks    []Task    `json:"tasks"`
}

// Store persists run records under dir/runs.
type Store struct {
	dir string
	mu  sync.Mutex
}

// Open returns a Store rooted at dir (records live under dir/runs).
func Open(dir string) *Store {
	return &Store{dir: filepath.Join(dir, "runs")}
}

// Save writes a record to <dir>/<id>.json atomically.
func (s *Store) Save(r *Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	stored := *r
	if rel, ok := relativeLogPath(filepath.Dir(s.dir), r.LogFile); ok {
		stored.LogFile = rel
	}
	data, err := json.MarshalIndent(&stored, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".run-*.tmp")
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
	return os.Rename(tmp.Name(), filepath.Join(s.dir, r.ID+".json"))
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
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(s.dir, e.Name()))
		if err != nil {
			continue
		}
		var r Record
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		r.LogFile = s.resolveLogPath(r.LogFile)
		out = append(out, &r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.After(out[j].Start) })
	return out, nil
}

// Get returns one record by id.
func (s *Store) Get(id string) (*Record, error) {
	b, err := os.ReadFile(filepath.Join(s.dir, id+".json"))
	if err != nil {
		return nil, err
	}
	var r Record
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	r.LogFile = s.resolveLogPath(r.LogFile)
	return &r, nil
}

func relativeLogPath(base, path string) (string, bool) {
	if path == "" {
		return "", false
	}
	rel, err := filepath.Rel(base, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return rel, true
}

func (s *Store) resolveLogPath(path string) string {
	if path == "" {
		return ""
	}
	base := filepath.Dir(s.dir)
	if !filepath.IsAbs(path) {
		return filepath.Join(base, path)
	}
	// Older records contain absolute paths under the pre-migration output dir.
	if filepath.Base(base) == ".work" {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			legacy := filepath.Join(filepath.Dir(base), "output")
			if rel, ok := relativeLogPath(legacy, path); ok {
				return filepath.Join(base, rel)
			}
		}
	}
	return path
}
