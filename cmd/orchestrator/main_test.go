package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/openact/kit/cli"
	"github.com/openact/orchestrator/internal/core"
	"github.com/openact/orchestrator/internal/store"
)

func TestLoadServerClearsPreviousCandidateError(t *testing.T) {
	for _, validFallback := range []bool{true, false} {
		t.Run(map[bool]string{true: "valid fallback", false: "no valid fallback"}[validFallback], func(t *testing.T) {
			dir := t.TempDir()
			bad := filepath.Join(dir, "bad.csv")
			if err := os.WriteFile(bad, []byte("ENABLED,STAGE,ID,TASK_NAME,APP_PATH\ntrue,invalid,T01,bad,test.exe\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if validFallback {
				if err := core.SaveTasklist([]*core.Task{{ID: "T01", TaskName: "fallback", AppPath: "test.exe"}}, filepath.Join(dir, core.TasklistFilename)); err != nil {
					t.Fatal(err)
				}
			}
			reg := store.New(filepath.Join(dir, "workspace.json"))
			reg.SetActive(bad)
			if err := reg.Save(); err != nil {
				t.Fatal(err)
			}
			srv := loadServer(&cli.ResolvedPaths{InputDir: dir, OutputDir: dir})
			t.Cleanup(func() {
				req := httptest.NewRequest(http.MethodPost, "/api/shutdown", nil)
				req.Header.Set("X-Orchestrator-Client", "web")
				srv.Handler().ServeHTTP(httptest.NewRecorder(), req)
			})
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
			var state struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
				t.Fatal(err)
			}
			if validFallback && (state.Error != "" || srv.ActivePath() != filepath.Join(dir, core.TasklistFilename)) {
				t.Fatalf("successful fallback retained an error: %+v", state)
			}
			if !validFallback && state.Error == "" {
				t.Fatal("invalid-only workspace hid its load error")
			}
		})
	}
}
