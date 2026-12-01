// Package logfile lazily opens the run log file. A log file is created only
// when a run actually starts (never on tasklist load), avoiding the clutter of
// header-only files.
package logfile

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Path returns the run log path: <baseDir>/YYYYMMDD/<tasklist>_HHMMSSmmm.log.
// The millisecond suffix prevents collisions when the same tasklist is run
// more than once within the same second.
func Path(baseDir, tasklistName string, t time.Time) string {
	if tasklistName == "" {
		tasklistName = "run"
	}
	dateDir := filepath.Join(baseDir, t.Format("20060102"))
	stamp := fmt.Sprintf("%s%03d", t.Format("150405"), t.Nanosecond()/1e6)
	return filepath.Join(dateDir, fmt.Sprintf("%s_%s.log", tasklistName, stamp))
}

// Open lazily creates a run log file, writes a session header, and returns the
// open file positioned for appending.
func Open(baseDir, tasklistName string, t time.Time, tasklistPath string) (*os.File, error) {
	p := Path(baseDir, tasklistName, t)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	fmt.Fprintf(f, "════════════════════════════════════════\n")
	fmt.Fprintf(f, "  orchestrator  —  %s\n", t.Format("2006-01-02 15:04:05"))
	if tasklistPath != "" {
		fmt.Fprintf(f, "  Task File : %s\n", tasklistPath)
	}
	fmt.Fprintf(f, "════════════════════════════════════════\n\n")
	return f, nil
}
