//go:build windows

package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openact/orchestrator/internal/core"
)

func TestRunTaskEndToEnd(t *testing.T) {
	srv := New([]*core.Task{{
		ID:        "T01",
		TaskName:  "echo",
		Enabled:   true,
		AppPath:   `C:\Windows\System32\cmd.exe`,
		ExtraArgs: `/c echo hello-web`,
		OutputDir: `C:\temp\out`,
	}}, "", nil)
	ch, cancel := srv.bus.Subscribe()
	defer cancel()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/run", strings.NewReader(`{}`))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("run status = %d: %s", rec.Code, rec.Body.String())
	}

	var sawDone, sawTaskDone bool
	for ev := range ch {
		if ev.Type == "taskStatus" {
			if m, ok := ev.Data.(map[string]any); ok && m["status"] == "done" {
				sawTaskDone = true
			}
		}
		if ev.Type == "done" {
			sawDone = true
			break
		}
	}
	if !sawDone || !sawTaskDone {
		t.Fatalf("sawDone=%v sawTaskDone=%v", sawDone, sawTaskDone)
	}
}
