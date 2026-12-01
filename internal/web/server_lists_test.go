package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openact/orchestrator/internal/core"
	"github.com/openact/orchestrator/internal/store"
)

func writeTasklist(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHandleListsEmpty(t *testing.T) {
	srv := New(nil, "", nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/lists", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"active":""`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestHandleListActivate(t *testing.T) {
	dir := t.TempDir()
	csv := writeTasklist(t, dir, "a.csv", "ENABLED,ID,TASK_NAME,APP_PATH,OUTPUT_DIR\ntrue,T01,x,C:\\app.exe,C:\\out\n")
	reg := store.New(filepath.Join(dir, "workspace.json"))
	srv := New(nil, "", reg)

	body, _ := json.Marshal(map[string]string{"path": csv})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/lists/activate", strings.NewReader(string(body)))
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("activate status = %d: %s", rec.Code, rec.Body.String())
	}
	tasks := srv.currentTasks()
	if len(tasks) != 1 || tasks[0].ID != "T01" {
		t.Fatalf("tasks = %#v", tasks)
	}
	if reg.ActivePath() == "" || len(reg.Entries()) != 1 {
		t.Fatalf("active=%q entries=%d", reg.ActivePath(), len(reg.Entries()))
	}
}

func TestHandleListActivateWhileRunning(t *testing.T) {
	srv := New(nil, "", nil)
	srv.mu.Lock()
	srv.running = true
	srv.mu.Unlock()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/lists/activate", strings.NewReader(`{"path":"x.csv"}`))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", rec.Code)
	}
}

func TestHandleListRemove(t *testing.T) {
	reg := store.New(filepath.Join(t.TempDir(), "workspace.json"))
	reg.Upsert(store.Entry{Path: "a.csv"})
	srv := New(nil, "", reg)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/lists/remove?path=a.csv", nil)
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if len(reg.Entries()) != 0 {
		t.Fatalf("entries not removed: %#v", reg.Entries())
	}
}

func TestHandleTasksPost(t *testing.T) {
	dir := t.TempDir()
	csv := writeTasklist(t, dir, "a.csv", "ENABLED,ID,TASK_NAME,APP_PATH,OUTPUT_DIR\ntrue,T01,x,C:\\app.exe,C:\\out\n")
	reg := store.New(filepath.Join(dir, "workspace.json"))
	reg.Upsert(store.Entry{Path: csv})
	reg.SetActive(csv)
	srv := New(nil, "", reg)

	tasks := []map[string]any{
		{"enabled": true, "id": "T01", "task_name": "x", "app_path": `C:\app.exe`, "output_dir": `C:\out`},
		{"enabled": false, "id": "T02", "task_name": "y", "app_path": `C:\app2.exe`, "output_dir": `C:\out2`},
	}
	body, _ := json.Marshal(tasks)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(string(body)))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}

	if got := srv.currentTasks(); len(got) != 2 || got[0].ID != "T01" {
		t.Fatalf("tasks = %#v", got)
	}
	tl, err := core.LoadTasklist(csv)
	if err != nil {
		t.Fatal(err)
	}
	if len(tl.Tasks) != 2 || tl.Tasks[1].ID != "T02" {
		t.Fatalf("saved tasks = %#v", tl.Tasks)
	}
}

func TestHandleTasksPostRejectsNull(t *testing.T) {
	dir := t.TempDir()
	csv := writeTasklist(t, dir, "a.csv", "ENABLED,ID,TASK_NAME,APP_PATH,OUTPUT_DIR\ntrue,T01,x,C:\\app.exe,C:\\out\n")
	reg := store.New(filepath.Join(dir, "workspace.json"))
	reg.SetActive(csv)
	srv := New(nil, "", reg)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(`[null]`))
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}
