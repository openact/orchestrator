package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/openact/orchestrator/internal/core"
)

func TestCreateNamedTasklist(t *testing.T) {
	for _, tt := range []struct{ name, filename string }{
		{"Quarterly plan", "Quarterly plan.csv"},
		{"report.CSV", "report.CSV"},
		{"  budget.v2  ", "budget.v2.csv"},
		{"\u9884\u7b97\u8ba1\u5212", "\u9884\u7b97\u8ba1\u5212.csv"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			srv := New(nil, "", nil)
			srv.SetInputDir(dir)
			body, err := json.Marshal(map[string]string{"name": tt.name})
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lists/new", strings.NewReader(string(body))))
			if rec.Code != http.StatusOK {
				t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
			}
			want := filepath.Join(dir, tt.filename)
			if srv.ActivePath() != want {
				t.Fatalf("active path = %q, want %q", srv.ActivePath(), want)
			}
			tl, err := core.LoadTasklist(want)
			if err != nil || len(tl.Tasks) != 0 {
				t.Fatalf("new tasklist = %+v, %v", tl, err)
			}
		})
	}
}

func TestCreateNamedTasklistRejectsInvalidNames(t *testing.T) {
	for _, name := range []string{
		"", " ", ".", "..", ".csv", `..\outside`, "folder/file", `C:\file`,
		"bad:name", "bad?name", "bad\nname", "trailing.", "CON", "con.csv", "LPT1.csv",
		"CONIN$", "CONOUT$",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			srv := New(nil, "", nil)
			srv.SetInputDir(dir)
			body, err := json.Marshal(map[string]string{"name": name})
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lists/new", strings.NewReader(string(body))))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 0 || srv.ActivePath() != "" {
				t.Fatalf("invalid name created a tasklist: %v, %v", files, err)
			}
		})
	}
}

func TestCreateNamedTasklistRejectsExistingFile(t *testing.T) {
	srv, tl := loadedServer(t)
	srv.SetInputDir(filepath.Dir(tl.Path))
	before, err := os.ReadFile(tl.Path)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lists/new", strings.NewReader(`{"name":"tasks"}`)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("create status = %d: %s", rec.Code, rec.Body.String())
	}
	after, err := os.ReadFile(tl.Path)
	if err != nil || string(after) != string(before) || srv.ActivePath() != tl.Path || len(srv.bus.Replay()) != 0 {
		t.Fatal("duplicate name modified the existing file or active list")
	}
}

func TestCreateTasklistLegacyRequests(t *testing.T) {
	dir := t.TempDir()
	srv := New(nil, "", nil)
	srv.SetInputDir(dir)
	for _, name := range []string{"tasklist.csv", "tasklist-2.csv"} {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lists/new", strings.NewReader(`{}`)))
		if rec.Code != http.StatusOK || srv.ActivePath() != filepath.Join(dir, name) {
			t.Fatalf("legacy create status = %d, path = %q: %s", rec.Code, srv.ActivePath(), rec.Body.String())
		}
	}
}

func TestCreateTasklistRejectsInvalidBody(t *testing.T) {
	for _, body := range []string{`{"name":`, `{"name":1}`, `[]`, `{"name":"named","path":"other.csv"}`} {
		srv := New(nil, "", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/lists/new", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %q: status = %d: %s", body, rec.Code, rec.Body.String())
		}
	}
}

func loadedServer(t *testing.T) (*Server, *core.Tasklist) {
	t.Helper()
	path := writeTasklist(t, t.TempDir(), "tasks.csv", "ENABLED,ID,TASK_NAME,APP_PATH\ntrue,T01,before,test.exe\n")
	tl, err := core.LoadTasklist(path)
	if err != nil {
		t.Fatal(err)
	}
	srv := New(nil, "", nil)
	srv.SetTasklist(tl)
	return srv, tl
}

func TestTasklistMutationsRejectRunning(t *testing.T) {
	for _, endpoint := range []struct {
		method, path, body string
	}{
		{http.MethodPost, "/api/tasks", `[]`},
		{http.MethodPost, "/api/lists/activate", `{"path":"other.csv"}`},
		{http.MethodPost, "/api/lists/reload", `{}`},
		{http.MethodPost, "/api/lists/new", `{}`},
		{http.MethodDelete, "/api/lists/remove?path=tasks.csv", ""},
	} {
		t.Run(endpoint.path, func(t *testing.T) {
			srv, tl := loadedServer(t)
			before, err := os.ReadFile(tl.Path)
			if err != nil {
				t.Fatal(err)
			}
			srv.running = true
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, httptest.NewRequest(endpoint.method, endpoint.path, strings.NewReader(endpoint.body)))
			if rec.Code != http.StatusConflict {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
			}
			after, err := os.ReadFile(tl.Path)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != string(before) || srv.ActivePath() != tl.Path || srv.currentTasks()[0].TaskName != "before" {
				t.Fatal("rejected mutation changed the active tasklist")
			}
		})
	}
}

func TestTasklistSaveRejectsPreviousList(t *testing.T) {
	srv, tl := loadedServer(t)
	old := filepath.Join(filepath.Dir(tl.Path), "previous.csv")
	req := httptest.NewRequest(http.MethodPost, "/api/tasks?path="+url.QueryEscape(old), strings.NewReader(`[]`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	got, err := core.LoadTasklist(tl.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tasks) != 1 || got.Tasks[0].TaskName != "before" {
		t.Fatal("stale save overwrote the new tasklist")
	}
}

func TestTasklistSaveRejectsTasksFromAnotherList(t *testing.T) {
	srv, tl := loadedServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/tasks?path="+url.QueryEscape(tl.Path),
		strings.NewReader(`[{"id":"T01","task_name":"stale","source":"previous.csv"}]`))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict || srv.currentTasks()[0].TaskName != "before" {
		t.Fatalf("cross-list save status = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestTasklistSaveDoesNotTriggerRedundantReload(t *testing.T) {
	for _, body := range []string{
		`[{"id":"T01","task_name":"saved","app_path":"test.exe"}]`,
		`[]`,
	} {
		t.Run(body, func(t *testing.T) {
			srv, tl := loadedServer(t)
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/tasks?path="+url.QueryEscape(tl.Path), strings.NewReader(body))
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("save status = %d: %s", rec.Code, rec.Body.String())
			}
			info, err := os.Stat(tl.Path)
			if err != nil {
				t.Fatal(err)
			}
			if srv.tasklistMod.IsZero() || !srv.tasklistMod.Equal(info.ModTime()) {
				t.Fatal("save did not record the persisted modification time")
			}
			events := srv.bus.Replay()
			if len(events) != 1 || events[0].Type != "csvReloaded" {
				t.Fatalf("save events = %+v", events)
			}
			srv.reloadChangedTasklist()
			if got := len(srv.bus.Replay()); got != len(events) {
				t.Fatalf("unchanged saved tasklist produced another event: %d", got)
			}
			if err := core.SaveTasklist([]*core.Task{{ID: "external", TaskName: "external", AppPath: "test.exe"}}, tl.Path); err != nil {
				t.Fatal(err)
			}
			mod := info.ModTime().Add(time.Second)
			if err := os.Chtimes(tl.Path, mod, mod); err != nil {
				t.Fatal(err)
			}
			srv.reloadChangedTasklist()
			if len(srv.bus.Replay()) != len(events)+1 || srv.currentTasks()[0].ID != "external" {
				t.Fatal("watcher did not detect a subsequent external edit")
			}
		})
	}
}

func TestWatcherDetectsEditBeforeFirstPoll(t *testing.T) {
	srv, tl := loadedServer(t)
	changed := []*core.Task{{ID: "T01", TaskName: "after", AppPath: "test.exe"}}
	if err := core.SaveTasklist(changed, tl.Path); err != nil {
		t.Fatal(err)
	}
	mod := tl.ModTime.Add(time.Second)
	if err := os.Chtimes(tl.Path, mod, mod); err != nil {
		t.Fatal(err)
	}
	srv.running = true
	srv.reloadChangedTasklist()
	if srv.currentTasks()[0].TaskName != "before" {
		t.Fatal("watcher changed tasks during a run")
	}
	srv.running = false
	srv.reloadChangedTasklist()
	if got := srv.currentTasks()[0].TaskName; got != "after" {
		t.Fatalf("first idle poll lost the change: %q", got)
	}
}

func TestWatcherRetriesInvalidFileWithoutAnotherTimestampChange(t *testing.T) {
	srv, tl := loadedServer(t)
	mod := tl.ModTime.Add(time.Second)
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(tl.Path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(tl.Path, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	write("ENABLED,STAGE,ID,TASK_NAME,APP_PATH\ntrue,bad,T01,broken,test.exe\n")
	srv.reloadChangedTasklist()
	if srv.loadError == "" || srv.currentTasks()[0].TaskName != "before" {
		t.Fatal("invalid reload was not reported or replaced the last good tasks")
	}
	write("ENABLED,STAGE,ID,TASK_NAME,APP_PATH\ntrue,0,T01,recovered,test.exe\n")
	srv.reloadChangedTasklist()
	if srv.loadError != "" || srv.currentTasks()[0].TaskName != "recovered" {
		t.Fatal("watcher did not recover from the invalid file")
	}
}

func TestWatcherTracksNewActiveList(t *testing.T) {
	srv, first := loadedServer(t)
	second := writeTasklist(t, filepath.Dir(first.Path), "second.csv", "ENABLED,ID,TASK_NAME,APP_PATH\ntrue,T01,second,test.exe\n")
	tl, err := core.LoadTasklist(second)
	if err != nil {
		t.Fatal(err)
	}
	srv.SetTasklist(tl)
	srv.reloadChangedTasklist()
	if srv.ActivePath() != second || srv.currentTasks()[0].TaskName != "second" {
		t.Fatal("watcher restored the previously active list")
	}
}
