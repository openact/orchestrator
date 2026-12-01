// Package core holds the orchestration domain types and pure logic.
// It has no dependency on net/http, os/exec, or any UI.
package core

import (
	"fmt"
	"os"
	"strings"
)

// Task represents a single runnable task (one row in a tasklist CSV).
type Task struct {
	Enabled     bool   `csv:"ENABLED"     yaml:"enabled"               json:"enabled"`
	ID          string `csv:"ID"          yaml:"id"                    json:"id"`
	TaskName    string `csv:"TASK_NAME"   yaml:"task_name"             json:"task_name"`
	Description string `csv:"DESCRIPTION" yaml:"description,omitempty" json:"description,omitempty"`
	AppPath     string `csv:"APP_PATH"    yaml:"app_path"              json:"app_path"`
	ConfigDir   string `csv:"CONFIG_DIR"  yaml:"config_dir,omitempty"  json:"config_dir,omitempty"`
	InputDir    string `csv:"INPUT_DIR"   yaml:"input_dir,omitempty"   json:"input_dir,omitempty"`
	DataDir     string `csv:"DATA_DIR"    yaml:"data_dir,omitempty"    json:"data_dir,omitempty"`
	OutputDir   string `csv:"OUTPUT_DIR"  yaml:"output_dir,omitempty"  json:"output_dir,omitempty"`
	ConfigFile  string `csv:"CONFIG_FILE" yaml:"config_file,omitempty" json:"config_file,omitempty"`
	InputFile   string `csv:"INPUT_FILE"  yaml:"input_file,omitempty"  json:"input_file,omitempty"`
	OutputFile  string `csv:"OUTPUT_FILE" yaml:"output_file,omitempty" json:"output_file,omitempty"`
	TaskFile    string `csv:"TASK_FILE"   yaml:"task_file,omitempty"   json:"task_file,omitempty"`
	ExtraArgs   string `csv:"EXTRA_ARGS"  yaml:"extra_args,omitempty"  json:"extra_args,omitempty"`

	// SourceFile is the absolute path of the tasklist this task was loaded
	// from. It is not persisted to CSV; it supplies the (sourceFile, ID)
	// composite key used across the whole system.
	SourceFile string `csv:"-" yaml:"-" json:"source,omitempty"`
}

// Key returns the stable composite identity of a task across tasklists.
func (t *Task) Key() string {
	return t.SourceFile + "|" + t.ID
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
	if t.OutputDir == "" {
		return fmt.Errorf("task %q: OUTPUT_DIR is required", t.ID)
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
