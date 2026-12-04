package runlog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	start := time.Now()
	r := &Record{
		ID:       "20261201T000000.000",
		Start:    start,
		End:      start.Add(time.Second),
		Duration: 1,
		Tasklist: `C:\lists\a.csv`,
		Total:    2,
		Failed:   1,
		Tasks: []Task{
			{ID: "T01", Name: "one", Stage: 0, Status: "done", Duration: 0.5},
			{ID: "T02", Name: "two", Stage: 0, Status: "failed", Duration: 0.5},
		},
	}
	if err := s.Save(r); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.Failed != 1 || len(got.Tasks) != 2 || got.Tasks[1].Status != "failed" {
		t.Fatalf("get = %+v", got)
	}
	if want := filepath.Join(dir, "runs", r.ID, "log.txt"); got.LogFile != want {
		t.Fatalf("LogFile = %q, want %q", got.LogFile, want)
	}
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != r.ID {
		t.Fatalf("list = %+v", list)
	}
	if _, err := os.Stat(filepath.Join(dir, "runs", r.ID, "record.json")); err != nil {
		t.Fatalf("record file: %v", err)
	}
}

func TestDelete(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if err := s.Save(&Record{ID: "a", Start: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "runs", "a", "log.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "runs", "a")); !os.IsNotExist(err) {
		t.Fatalf("run dir should be removed: %v", err)
	}
}

func TestMigrate(t *testing.T) {
	dir := t.TempDir()
	s := Open(dir)
	if err := os.MkdirAll(filepath.Join(dir, "runs"), 0o755); err != nil {
		t.Fatal(err)
	}
	legacyLog := filepath.Join(dir, "20261201", "old.log")
	if err := os.MkdirAll(filepath.Dir(legacyLog), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyLog, []byte("legacy log"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Legacy record: flat runs/<id>.json, relative LogFile (relative to .work).
	data, err := json.Marshal(&Record{ID: "legacy", Start: time.Now(), LogFile: filepath.Join("20261201", "old.log")})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "runs", "legacy.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "runs", "legacy.json")); !os.IsNotExist(err) {
		t.Fatalf("legacy flat record should be removed: %v", err)
	}
	rec, err := s.Get("legacy")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(rec.LogFile); err != nil || string(got) != "legacy log" {
		t.Fatalf("migrated log = %q, %v", got, err)
	}
}

func TestListEmptyDir(t *testing.T) {
	list, err := Open(t.TempDir()).List()
	if err != nil {
		t.Fatal(err)
	}
	if list != nil && len(list) != 0 {
		t.Fatalf("list = %+v", list)
	}
}
