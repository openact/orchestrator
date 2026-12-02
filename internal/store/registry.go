// Package store persists workspace state — the tasklist registry and which
// tasklist is active. It has no HTTP or process dependencies.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// maxRecent caps how many tasklists the registry keeps.
const maxRecent = 20

// Entry describes one known tasklist.
type Entry struct {
	Path     string    `json:"path"`
	ModTime  time.Time `json:"modTime"`
	OpenedAt time.Time `json:"openedAt,omitempty"`
	Error    string    `json:"error,omitempty"`
}

// Registry tracks known tasklists and which one is active, persisted to JSON.
type Registry struct {
	Lists  []Entry `json:"lists"`
	Active string  `json:"active"`

	mu   sync.Mutex
	path string
}

// New returns an empty registry persisted at path.
func New(path string) *Registry {
	return &Registry{path: path}
}

// Load reads a registry from path, returning a fresh empty one if the file
// does not exist.
func Load(path string) (*Registry, error) {
	r := New(path)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return r, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, r); err != nil {
		return nil, err
	}
	return r, nil
}

// Upsert adds or updates an entry. It reports whether the path was new.
// Existing recency (OpenedAt) is preserved.
func (r *Registry) Upsert(e Entry) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.Lists {
		if r.Lists[i].Path == e.Path {
			if !e.ModTime.IsZero() {
				r.Lists[i].ModTime = e.ModTime
			}
			if e.Error != "" {
				r.Lists[i].Error = e.Error
			}
			return false
		}
	}
	r.Lists = append(r.Lists, e)
	r.trimLocked()
	return true
}

// Remove drops an entry and clears it if it was active.
func (r *Registry) Remove(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.Lists[:0]
	for _, e := range r.Lists {
		if e.Path != path {
			out = append(out, e)
		}
	}
	r.Lists = out
	if r.Active == path {
		r.Active = ""
	}
}

// SetActive marks the active tasklist.
func (r *Registry) SetActive(path string) {
	r.mu.Lock()
	r.Active = path
	r.mu.Unlock()
}

// ActivePath returns the active tasklist path ("" if none).
func (r *Registry) ActivePath() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.Active
}

// Entries returns a copy of the known tasklists, most recently opened first.
func (r *Registry) Entries() []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entry, len(r.Lists))
	copy(out, r.Lists)
	sort.Slice(out, func(i, j int) bool { return out[i].OpenedAt.After(out[j].OpenedAt) })
	return out
}

// Touch marks e.Path as most recently opened, updating its mod time. It
// reports whether the path was new.
func (r *Registry) Touch(e Entry) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	e.OpenedAt = time.Now()
	for i := range r.Lists {
		if r.Lists[i].Path == e.Path {
			r.Lists[i].ModTime = e.ModTime
			r.Lists[i].OpenedAt = e.OpenedAt
			r.Lists[i].Error = e.Error
			return false
		}
	}
	r.Lists = append(r.Lists, e)
	r.trimLocked()
	return true
}

// Prune drops entries whose files no longer exist.
func (r *Registry) Prune() {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.Lists[:0]
	for _, e := range r.Lists {
		if _, err := os.Stat(e.Path); err == nil {
			out = append(out, e)
		} else if e.Path == r.Active {
			r.Active = ""
		}
	}
	r.Lists = out
}

func (r *Registry) trimLocked() {
	if len(r.Lists) <= maxRecent {
		return
	}
	sort.Slice(r.Lists, func(i, j int) bool { return r.Lists[i].OpenedAt.After(r.Lists[j].OpenedAt) })
	r.Lists = r.Lists[:maxRecent]
}

// Scan adds all .csv files directly under dir to the registry.
func (r *Registry) Scan(dir string) error {
	items, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.IsDir() || !strings.EqualFold(filepath.Ext(it.Name()), ".csv") {
			continue
		}
		info, err := it.Info()
		if err != nil {
			continue
		}
		r.Upsert(Entry{Path: filepath.Join(dir, it.Name()), ModTime: info.ModTime()})
	}
	return nil
}

// Save persists the registry atomically.
func (r *Registry) Save() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(r.path, data)
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".workspace-*.tmp")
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
	return os.Rename(tmp.Name(), path)
}
