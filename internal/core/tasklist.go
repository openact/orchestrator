package core

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jszwec/csvutil"
)

// TasklistFilename is the canonical name of a tasklist file.
const TasklistFilename = "tasklist.csv"

// TasklistBase returns the tasklist filename without its extension, used to
// name run log files. Falls back to "run" when the name is empty.
func TasklistBase(path string) string {
	name := filepath.Base(path)
	name = strings.TrimSuffix(name, filepath.Ext(name))
	if name == "" {
		return "run"
	}
	return name
}

// Tasklist is a loaded task file plus its metadata.
type Tasklist struct {
	Path    string // absolute path (canonical key)
	ModTime time.Time
	Tasks   []*Task
}

// ErrTasklistNotFound is returned (wrapped) when the tasklist path does not exist.
var ErrTasklistNotFound = errors.New("tasklist not found")

// LoadTasklist reads a tasklist CSV from path, filling SourceFile on every task.
func LoadTasklist(path string) (*Tasklist, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve path %q: %w", path, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrTasklistNotFound, abs)
		}
		return nil, fmt.Errorf("cannot read tasklist %s", abs)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("tasklist path is a directory, expected file: %q", abs)
	}
	tasks, err := parseTasks(abs)
	if err != nil {
		return nil, err
	}
	for _, t := range tasks {
		t.SourceFile = abs
	}
	return &Tasklist{Path: abs, ModTime: info.ModTime(), Tasks: tasks}, nil
}

// EnabledTasks returns the subset of tasks whose Enabled flag is true.
func (l *Tasklist) EnabledTasks() []*Task {
	var out []*Task
	for _, t := range l.Tasks {
		if t.Enabled {
			out = append(out, t)
		}
	}
	return out
}

// DistinctStages returns the number of distinct stage values among tasks.
func DistinctStages(tasks []*Task) int {
	set := make(map[Stage]struct{}, len(tasks))
	for _, t := range tasks {
		set[t.Stage] = struct{}{}
	}
	return len(set)
}

func parseTasks(path string) ([]*Task, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open tasklist %q: %w", path, err)
	}
	defer f.Close()

	// Strip a UTF-8 BOM so the first header (ENABLED) decodes cleanly.
	br := bufio.NewReader(f)
	if b, perr := br.Peek(3); perr == nil && len(b) == 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		_, _ = br.Discard(3)
	}

	dec, err := csvutil.NewDecoder(csv.NewReader(br))
	if err != nil {
		return nil, fmt.Errorf("create csv decoder for %q: %w", path, err)
	}

	var tasks []*Task
	for {
		var t Task
		if err := dec.Decode(&t); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("decode tasklist %q: %w", path, err)
		}
		tasks = append(tasks, &t)
	}
	return tasks, nil
}

// SaveTasklist writes tasks back to a CSV at path, atomically and with a
// UTF-8 BOM (so Excel reads non-ASCII text correctly). SourceFile is excluded
// from the output via its `csv:"-"` tag.
func SaveTasklist(tasks []*Task, path string) error {
	data, err := tasklistData(tasks)
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}

// CreateTasklist creates a header-only CSV without replacing an existing file.
func CreateTasklist(path string) error {
	data, err := tasklistData(nil)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return fmt.Errorf("create tasklist: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		return errors.Join(err, f.Close(), os.Remove(path))
	}
	if err := f.Close(); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

func tasklistData(tasks []*Task) ([]byte, error) {
	flat := make([]Task, len(tasks))
	for i, t := range tasks {
		flat[i] = *t
	}
	data, err := csvutil.Marshal(flat)
	if err != nil {
		return nil, fmt.Errorf("marshal tasks: %w", err)
	}
	bom := append([]byte{0xEF, 0xBB, 0xBF}, data...)
	return bom, nil
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tasklist-*.tmp")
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
