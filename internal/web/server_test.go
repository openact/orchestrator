package web

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/openact/orchestrator/internal/core"
)

func TestHandleTasks(t *testing.T) {
	srv := New([]*core.Task{{ID: "T01", TaskName: "x", Enabled: true}}, "", nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"id":"T01"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestHandleStopNotRunning(t *testing.T) {
	srv := New(nil, "", nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/stop", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

func TestSelectTasks(t *testing.T) {
	srv := New([]*core.Task{
		{ID: "T01", Enabled: true},
		{ID: "T02", Enabled: false},
	}, "", nil)

	if got := srv.selectTasks(nil); len(got) != 1 || got[0].ID != "T01" {
		t.Fatalf("selectTasks(nil) = %#v", got)
	}
	if got := srv.selectTasks([]string{"T02"}); len(got) != 1 || got[0].ID != "T02" {
		t.Fatalf("selectTasks([T02]) = %#v", got)
	}
}

func TestRunConflict(t *testing.T) {
	srv := New([]*core.Task{{ID: "T01", TaskName: "x", Enabled: true}}, "", nil)
	srv.mu.Lock()
	srv.running = true
	srv.mu.Unlock()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/run", strings.NewReader(`{}`))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

func TestHandleEventsSnapshot(t *testing.T) {
	srv := New(nil, "", nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET events: %v", err)
	}
	defer resp.Body.Close()

	// SSE never closes on its own; the ctx deadline ends the read. The
	// snapshot bytes arrive before that deadline, so ignore the read error.
	b, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(b), `"type":"snapshot"`) || !strings.Contains(string(b), `"running":false`) {
		t.Fatalf("snapshot body = %q", b)
	}
}
