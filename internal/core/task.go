// Package core holds the orchestration domain types and pure logic.
// It has no dependency on net/http, os/exec, or any UI.
package core

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Stage is a task stage number. Smaller stages run first; tasks in the same
// stage run concurrently, and the next stage starts only after the whole
// previous stage finishes. An empty CSV cell decodes as 0 so tasklists without
// a STAGE column keep their existing behavior.
type Stage int

// UnmarshalText treats an empty cell as stage 0.
func (s *Stage) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		*s = 0
		return nil
	}
	n, err := strconv.Atoi(string(b))
	if err != nil {
		return err
	}
	*s = Stage(n)
	return nil
}

// UnmarshalJSON decodes a JSON number (or quoted number) into a Stage. It
// overrides the TextUnmarshaler (used for CSV) so JSON stays numeric.
func (s *Stage) UnmarshalJSON(b []byte) error {
	t := strings.TrimSpace(string(b))
	if t == "" || t == "null" {
		*s = 0
		return nil
	}
	t = strings.Trim(t, `"`)
	n, err := strconv.Atoi(t)
	if err != nil {
		return err
	}
	*s = Stage(n)
	return nil
}

// Task represents a single runnable task (one row in a tasklist CSV).
type Task struct {
	Enabled     bool   `csv:"ENABLED"     yaml:"enabled"               json:"enabled"`
	Stage       Stage  `csv:"STAGE"       yaml:"stage"                json:"stage"`
	ID          string `csv:"ID"          yaml:"id"                    json:"id"`
	TaskName    string `csv:"TASK_NAME"   yaml:"task_name"             json:"task_name"`
	DependsOn   string `csv:"DEPENDS_ON"  yaml:"depends_on,omitempty"  json:"depends_on,omitempty"`
	AppPath     string `csv:"APP_PATH"    yaml:"app_path"              json:"app_path"`
	ConfigDir   string `csv:"CONFIG_DIR"  yaml:"config_dir,omitempty"  json:"config_dir,omitempty"`
	InputDir    string `csv:"INPUT_DIR"   yaml:"input_dir,omitempty"   json:"input_dir,omitempty"`
	DataDir     string `csv:"DATA_DIR"    yaml:"data_dir,omitempty"    json:"data_dir,omitempty"`
	OutputDir   string `csv:"OUTPUT_DIR"  yaml:"output_dir,omitempty"  json:"output_dir,omitempty"`
	ExtraArgs   string `csv:"魔法参数"      yaml:"extra_args,omitempty"  json:"extra_args,omitempty"`
	ConfigFile  string `csv:"CONFIG_FILE" yaml:"config_file,omitempty" json:"config_file,omitempty"`
	InputFile   string `csv:"INPUT_FILE"  yaml:"input_file,omitempty"  json:"input_file,omitempty"`
	OutputFile  string `csv:"OUTPUT_FILE" yaml:"output_file,omitempty" json:"output_file,omitempty"`
	TaskFile    string `csv:"TASK_FILE"   yaml:"task_file,omitempty"   json:"task_file,omitempty"`

	// SourceFile is the absolute path of the tasklist this task was loaded
	// from. It is not persisted to CSV; it supplies the (sourceFile, ID)
	// composite key used across the whole system.
	SourceFile string `csv:"-" yaml:"-" json:"source,omitempty"`
}

// Key returns the stable composite identity of a task across tasklists.
func (t *Task) Key() string {
	return t.SourceFile + "|" + t.ID
}

// DependsOnList returns the DEPENDS_ON task IDs, trimmed and de-duplicated.
func (t *Task) DependsOnList() []string {
	parts := strings.Split(t.DependsOn, ";")
	var out []string
	seen := make(map[string]bool, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

// Validate checks required fields and that the executable exists.
func (t *Task) Validate() error {
	if t.ID == "" {
		return fmt.Errorf("task id is required")
	}
	if t.TaskName == "" {
		return fmt.Errorf("task %q: TASK_NAME is required", t.ID)
	}
	if t.AppPath == "" {
		return fmt.Errorf("task %q: APP_PATH is required", t.ID)
	}
	if strings.ContainsAny(t.AppPath, "<>") {
		return fmt.Errorf("task %q: APP_PATH %q looks like a placeholder — set it to a real executable path", t.ID, t.AppPath)
	}
	if strings.ContainsAny(t.OutputDir, "<>") {
		return fmt.Errorf("task %q: OUTPUT_DIR %q looks like a placeholder — set it to a real directory", t.ID, t.OutputDir)
	}
	info, err := os.Stat(t.AppPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("task %q: app not found: %s", t.ID, t.AppPath)
		}
		return fmt.Errorf("task %q: cannot access app %s: %w", t.ID, t.AppPath, err)
	}
	if info.IsDir() {
		return fmt.Errorf("task %q: APP_PATH is a directory, expected executable: %s", t.ID, t.AppPath)
	}
	return nil
}
