//go:build windows

package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDialogLocation(t *testing.T) {
	base := t.TempDir()
	directory := filepath.Join(base, "model's input 数据")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(directory, "tasklist.csv")
	if err := os.WriteFile(file, []byte("ENABLED,ID"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, initial, directory, filename string
		folder                             bool
	}{
		{"empty folder", "", base, "", true},
		{"empty file", "", base, "", false},
		{"blank folder", "  ", base, "", true},
		{"existing folder", directory, directory, "", true},
		{"file picker at folder", directory, directory, "", false},
		{"existing file", file, directory, "tasklist.csv", false},
		{"folder picker at file", file, directory, "", true},
		{"relative folder", filepath.Base(directory), directory, "", true},
		{"relative file", filepath.Join(filepath.Base(directory), "tasklist.csv"), directory, "tasklist.csv", false},
		{"missing folder", filepath.Join(directory, "new", "output"), directory, "", true},
		{"missing file", filepath.Join(directory, "new", "config.yaml"), directory, "config.yaml", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDir, gotFile, err := dialogLocation(base, tt.initial, tt.folder)
			if err != nil {
				t.Fatal(err)
			}
			if gotDir != tt.directory || gotFile != tt.filename {
				t.Fatalf("got (%q, %q), want (%q, %q)", gotDir, gotFile, tt.directory, tt.filename)
			}
		})
	}
}

func TestDialogHRESULT(t *testing.T) {
	for _, hr := range []uintptr{0, 1} {
		if err := dialogHRESULT("test", hr); err != nil {
			t.Fatalf("successful HRESULT %d: %v", hr, err)
		}
	}
	if err := dialogHRESULT("show dialog", 0x80004005); err == nil || !strings.Contains(err.Error(), "show dialog: HRESULT 0x80004005") {
		t.Fatalf("failure HRESULT: %v", err)
	}
}
