package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadTasklist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasklist.csv")
	content := "ENABLED,ID,TASK_NAME,APP_PATH,OUTPUT_DIR\n" +
		"true,T01,Task One,C:\\app.exe,C:\\out\n" +
		"false,T02,Task Two,C:\\app2.exe,C:\\out2\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	tl, err := LoadTasklist(path)
	if err != nil {
		t.Fatalf("LoadTasklist: %v", err)
	}
	if len(tl.Tasks) != 2 {
		t.Fatalf("got %d tasks, want 2", len(tl.Tasks))
	}
	if got := tl.EnabledTasks(); len(got) != 1 || got[0].ID != "T01" {
		t.Fatalf("EnabledTasks = %#v, want only T01", got)
	}
	if got, want := tl.Tasks[0].Key(), filepath.Clean(path)+"|T01"; got != want {
		t.Fatalf("task key = %q, want %q", got, want)
	}
}

func TestLoadTasklistBOM(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasklist.csv")
	content := "\xEF\xBB\xBFENABLED,ID,TASK_NAME,APP_PATH,OUTPUT_DIR\n" +
		"true,T01,Task One,C:\\app.exe,C:\\out\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tl, err := LoadTasklist(path)
	if err != nil {
		t.Fatalf("LoadTasklist: %v", err)
	}
	if len(tl.Tasks) != 1 || tl.Tasks[0].ID != "T01" {
		t.Fatalf("BOM not stripped: tasks=%#v", tl.Tasks)
	}
}

func TestSaveTasklistRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasklist.csv")
	tasks := []*Task{
		{Enabled: true, ID: "T01", TaskName: "One", AppPath: `C:\a.exe`, OutputDir: `C:\out`},
		{Enabled: false, ID: "T02", TaskName: "Two", AppPath: `C:\b.exe`, OutputDir: `C:\out2`, Description: "描述"},
	}
	if err := SaveTasklist(tasks, path); err != nil {
		t.Fatal(err)
	}
	tl, err := LoadTasklist(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tl.Tasks) != 2 || tl.Tasks[0].ID != "T01" || tl.Tasks[1].Enabled {
		t.Fatalf("len=%d id0=%q enabled1=%v tasks=%+v", len(tl.Tasks), tl.Tasks[0].ID, tl.Tasks[1].Enabled, tl.Tasks)
	}
	if tl.Tasks[1].Description != "描述" {
		t.Fatalf("description = %q", tl.Tasks[1].Description)
	}
}
