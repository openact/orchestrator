package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTaskKey(t *testing.T) {
	tr := &Task{SourceFile: `C:\lists\a.csv`, ID: "T01"}
	if got, want := tr.Key(), `C:\lists\a.csv|T01`; got != want {
		t.Fatalf("Key() = %q, want %q", got, want)
	}
}

func TestValidate(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(os.TempDir(), "definitely-missing-orchestrator-test.exe")

	if err := (&Task{ID: "T01", TaskName: "x", AppPath: exe, OutputDir: "out"}).Validate(); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}

	cases := map[string]*Task{
		"missing id":     {TaskName: "x", AppPath: exe, OutputDir: "out"},
		"missing name":   {ID: "T01", AppPath: exe, OutputDir: "out"},
		"missing app":    {ID: "T01", TaskName: "x", OutputDir: "out"},
		"missing out":    {ID: "T01", TaskName: "x", AppPath: exe},
		"app not exist":  {ID: "T01", TaskName: "x", AppPath: missing, OutputDir: "out"},
		"placeholder app": {ID: "T01", TaskName: "x", AppPath: "<APP_PATH>", OutputDir: "out"},
		"placeholder out": {ID: "T01", TaskName: "x", AppPath: exe, OutputDir: "<OUTPUT_DIR>"},
	}
	for name, tk := range cases {
		if err := tk.Validate(); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}
