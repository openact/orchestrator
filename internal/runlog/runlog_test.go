package runlog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMigratedLegacyLogs(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "output")
	logPath := filepath.Join(legacy, "20261201", "old.log")
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logPath, []byte("legacy log"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(legacy, "runs"), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(&Record{ID: "legacy", LogFile: logPath})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "runs", "legacy.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	migrated := filepath.Join(dir, ".work")
	if err := os.Rename(legacy, migrated); err != nil {
		t.Fatal(err)
	}
	s := Open(migrated)
	record, err := s.Get("legacy")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(migrated, "20261201", "old.log")
	if record.LogFile != want {
		t.Fatalf("migrated log = %q, want %q", record.LogFile, want)
	}
	if got, err := os.ReadFile(record.LogFile); err != nil || string(got) != "legacy log" {
		t.Fatalf("read migrated log = %q, %v", got, err)
	}
	list, err := s.List()
	if err != nil || len(list) != 1 || list[0].LogFile != want {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestSaveStoresPortableLogPath(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "output")
	record := &Record{ID: "portable", LogFile: filepath.Join(old, "day", "run.log")}
	originalPath := record.LogFile
	if err := Open(old).Save(record); err != nil {
		t.Fatal(err)
	}
	if record.LogFile != originalPath {
		t.Fatal("saving mutated the caller's record")
	}
	b, err := os.ReadFile(filepath.Join(old, "runs", record.ID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored Record
	if err := json.Unmarshal(b, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.LogFile != filepath.Join("day", "run.log") {
		t.Fatalf("persisted log path is not relative: %q", stored.LogFile)
	}
	moved := filepath.Join(dir, "custom")
	if err := os.Rename(old, moved); err != nil {
		t.Fatal(err)
	}
	got, err := Open(moved).Get(record.ID)
	if err != nil || got.LogFile != filepath.Join(moved, "day", "run.log") {
		t.Fatalf("relocated record = %+v, %v", got, err)
	}
}

func TestLegacyLogResolutionPreservesOtherPaths(t *testing.T) {
	dir := t.TempDir()
	s := Open(filepath.Join(dir, ".work"))
	existing := filepath.Join(dir, "output", "existing.log")
	if err := os.MkdirAll(filepath.Dir(existing), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(existing, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		existing,
		filepath.Join(dir, "output-other", "missing.log"),
		filepath.Join(dir, "external", "missing.log"),
		"",
	} {
		if got := s.resolveLogPath(path); got != path {
			t.Errorf("resolveLogPath(%q) = %q", path, got)
		}
	}
}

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
		LogFile:  `C:\out\a.log`,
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
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != r.ID {
		t.Fatalf("list = %+v", list)
	}
	if _, err := os.Stat(filepath.Join(dir, "runs", r.ID+".json")); err != nil {
		t.Fatalf("record file: %v", err)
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
