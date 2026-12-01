//go:build windows

package web

import (
	"context"
	"testing"

	"github.com/openact/orchestrator/internal/core"
	"github.com/openact/orchestrator/internal/runner"
)

// TestRunRecordsRun verifies a completed run is persisted to the run store.
func TestRunRecordsRun(t *testing.T) {
	dir := t.TempDir()
	srv := New(nil, dir, nil)
	if srv.runs == nil {
		t.Fatal("runs store not initialized")
	}
	tasks := []*core.Task{
		{ID: "T01", TaskName: "one", AppPath: "cmd.exe", ExtraArgs: "/c echo hi"},
		{ID: "T02", TaskName: "two", AppPath: "cmd.exe", ExtraArgs: "/c exit 1"},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv.runTasks(ctx, cancel, tasks, runner.Options{Parallelism: 1})

	records, err := srv.runs.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	rec := records[0]
	if rec.Total != 2 || rec.Failed != 1 || len(rec.Tasks) != 2 {
		t.Fatalf("record = %+v", rec)
	}
	if rec.Tasks[0].Status != "done" || rec.Tasks[1].Status != "failed" {
		t.Fatalf("statuses = %s, %s", rec.Tasks[0].Status, rec.Tasks[1].Status)
	}
}
