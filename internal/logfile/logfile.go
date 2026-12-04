// Package logfile opens the per-run log file under <baseDir>/runs/<runID>/log.txt.
package logfile

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Path returns the run log path for a run: <baseDir>/runs/<runID>/log.txt.
func Path(baseDir, runID string) string {
	return filepath.Join(baseDir, "runs", runID, "log.txt")
}

// Open lazily creates and opens the run log file runs/<runID>/log.txt,
// writing a run header.
func Open(baseDir, runID string, t time.Time) (*os.File, error) {
	p := Path(baseDir, runID)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, fmt.Errorf("create run dir: %w", err)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	fmt.Fprintf(f, "===== run %s  %s =====\n", runID, t.Format("2006-01-02 15:04:05"))
	return f, nil
}
