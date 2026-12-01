package core

import (
	"encoding/json"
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

func TestStageJSON(t *testing.T) {
	var s Stage
	if err := json.Unmarshal([]byte("3"), &s); err != nil {
		t.Fatalf("unmarshal number: %v", err)
	}
	if s != 3 {
		t.Fatalf("stage = %d, want 3", s)
	}
	if err := json.Unmarshal([]byte(`"2"`), &s); err != nil {
		t.Fatalf("unmarshal quoted: %v", err)
	}
	if s != 2 {
		t.Fatalf("stage = %d, want 2", s)
	}
	b, err := json.Marshal(Stage(5))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(b) != "5" {
		t.Fatalf("marshal = %s, want 5", b)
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
	if err := (&Task{ID: "T01", TaskName: "x", AppPath: exe}).Validate(); err != nil {
		t.Fatalf("expected valid without output dir, got %v", err)
	}

	cases := map[string]*Task{
		"missing id":      {TaskName: "x", AppPath: exe, OutputDir: "out"},
		"missing name":    {ID: "T01", AppPath: exe, OutputDir: "out"},
		"missing app":     {ID: "T01", TaskName: "x", OutputDir: "out"},
		"app not exist":   {ID: "T01", TaskName: "x", AppPath: missing, OutputDir: "out"},
		"placeholder app": {ID: "T01", TaskName: "x", AppPath: "<APP_PATH>", OutputDir: "out"},
		"placeholder out": {ID: "T01", TaskName: "x", AppPath: exe, OutputDir: "<OUTPUT_DIR>"},
	}
	for name, tk := range cases {
		if err := tk.Validate(); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}
