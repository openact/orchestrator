package core

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateTasklistDoesNotReplaceExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "named.csv")
	want := []byte("existing content")
	if err := os.WriteFile(path, want, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CreateTasklist(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("create error = %v, want file exists", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("existing file changed: %q, %v", got, err)
	}
}

func TestCreateTasklistConcurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "named.csv")
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- CreateTasklist(path) }()
	}
	successes, conflicts := 0, 0
	for range 2 {
		err := <-results
		switch {
		case err == nil:
			successes++
		case errors.Is(err, os.ErrExist):
			conflicts++
		default:
			t.Fatal(err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("successes = %d, conflicts = %d", successes, conflicts)
	}
	tl, err := LoadTasklist(path)
	if err != nil || len(tl.Tasks) != 0 {
		t.Fatalf("new tasklist = %+v, %v", tl, err)
	}
}

func TestSaveEmptyTasklistHasHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.csv")
	if err := SaveTasklist(nil, path); err != nil {
		t.Fatalf("SaveTasklist: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, "ENABLED") || !strings.Contains(s, "TASK_NAME") || !strings.Contains(s, "OUTPUT_FILE") {
		t.Fatalf("empty tasklist missing header: %q", s)
	}
}

func TestLoadTasklistNotFound(t *testing.T) {
	_, err := LoadTasklist(filepath.Join(t.TempDir(), "missing.csv"))
	if !errors.Is(err, ErrTasklistNotFound) {
		t.Fatalf("err = %v, want ErrTasklistNotFound", err)
	}
}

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
		{Enabled: false, ID: "T02", TaskName: "Two", AppPath: `C:\b.exe`, OutputDir: `C:\out2`},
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
}

func TestLoadTasklistStage(t *testing.T) {
	dir := t.TempDir()

	// With a STAGE column: a value, an empty cell (→ 0), and explicit 0.
	path := filepath.Join(dir, "staged.csv")
	content := "ENABLED,ID,TASK_NAME,APP_PATH,OUTPUT_DIR,STAGE\n" +
		"true,T01,One,C:\\a.exe,C:\\out,2\n" +
		"true,T02,Two,C:\\b.exe,C:\\out2,\n" +
		"true,T03,Three,C:\\c.exe,C:\\out3,0\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tl, err := LoadTasklist(path)
	if err != nil {
		t.Fatalf("LoadTasklist: %v", err)
	}
	if tl.Tasks[0].Stage != 2 || tl.Tasks[1].Stage != 0 || tl.Tasks[2].Stage != 0 {
		t.Fatalf("stages = %d,%d,%d, want 2,0,0", tl.Tasks[0].Stage, tl.Tasks[1].Stage, tl.Tasks[2].Stage)
	}

	// Without a STAGE column, every task defaults to stage 0.
	path2 := filepath.Join(dir, "nostage.csv")
	content2 := "ENABLED,ID,TASK_NAME,APP_PATH,OUTPUT_DIR\n" +
		"true,T01,One,C:\\a.exe,C:\\out\n"
	if err := os.WriteFile(path2, []byte(content2), 0o644); err != nil {
		t.Fatal(err)
	}
	tl2, err := LoadTasklist(path2)
	if err != nil {
		t.Fatalf("LoadTasklist: %v", err)
	}
	if tl2.Tasks[0].Stage != 0 {
		t.Fatalf("stage = %d, want 0", tl2.Tasks[0].Stage)
	}
}
