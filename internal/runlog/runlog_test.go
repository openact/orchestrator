package runlog

import (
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
