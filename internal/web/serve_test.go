package web

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func shutdownRequest(url string) *http.Request {
	req, err := http.NewRequest(http.MethodPost, url+"/api/shutdown", nil)
	if err != nil {
		panic(err)
	}
	req.Header.Set("X-Orchestrator-Client", "web")
	return req
}

func TestHandleShutdown(t *testing.T) {
	for _, tt := range []struct {
		name    string
		method  string
		header  string
		origin  string
		running bool
		status  int
	}{
		{"idle", http.MethodPost, "web", "", false, http.StatusOK},
		{"same origin", http.MethodPost, "web", "http://example.com", false, http.StatusOK},
		{"running", http.MethodPost, "web", "", true, http.StatusConflict},
		{"get", http.MethodGet, "web", "", false, http.StatusMethodNotAllowed},
		{"no header", http.MethodPost, "", "", false, http.StatusForbidden},
		{"foreign origin", http.MethodPost, "web", "http://untrusted.example", false, http.StatusForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv := New(nil, "", nil)
			srv.running = tt.running
			req := httptest.NewRequest(tt.method, "/api/shutdown", nil)
			req.Header.Set("X-Orchestrator-Client", tt.header)
			req.Header.Set("Origin", tt.origin)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.status, rec.Body.String())
			}
			select {
			case <-srv.shutdown:
				if tt.status != http.StatusOK {
					t.Fatal("rejected request shut down the server")
				}
			default:
				if tt.status == http.StatusOK {
					t.Fatal("shutdown was not requested")
				}
			}
		})
	}
}

func TestShutdownRejectsNewRuns(t *testing.T) {
	srv := New(nil, "", nil)
	for range 2 {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, shutdownRequest("http://example.com"))
		if rec.Code != http.StatusOK {
			t.Fatalf("shutdown status = %d", rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/run", strings.NewReader(`{}`)))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("run status = %d, want 503", rec.Code)
	}
	if srv.isRunning() {
		t.Fatal("run started after shutdown")
	}
}

func startLifecycleServer(t *testing.T) (*Server, string, instanceInfo, <-chan struct{}) {
	t.Helper()
	dir := t.TempDir()
	instance, err := currentInstance(Workspace{InputDir: dir, OutputDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := New(nil, dir, nil)
	done := make(chan struct{})
	var serveErr error
	go func() {
		serveErr = serveListener(ln, srv, instance)
		close(done)
	}()
	t.Cleanup(func() {
		srv.mu.Lock()
		if !srv.closing {
			srv.closing = true
			close(srv.shutdown)
		}
		srv.mu.Unlock()
		select {
		case <-done:
			if serveErr != nil {
				t.Errorf("serve: %v", serveErr)
			}
		case <-time.After(7 * time.Second):
			ln.Close()
			t.Error("server did not stop")
		}
	})
	url := browserURL(ln.Addr().String())
	if err := probeInstance(url, instance); err != nil {
		t.Fatal(err)
	}
	return srv, url, instance, done
}

func TestShutdownClosesSSEAndListener(t *testing.T) {
	_, url, _, done := startLifecycleServer(t)
	client := &http.Client{Timeout: 3 * time.Second}
	stream, err := client.Get(url + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	resp, err := client.Do(shutdownRequest(url))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("shutdown status = %d", resp.StatusCode)
	}
	body, err := io.ReadAll(stream.Body)
	if err != nil {
		t.Fatalf("SSE did not end cleanly: %v", err)
	}
	if !strings.Contains(string(body), `"type":"shutdown"`) {
		t.Fatalf("missing shutdown event: %s", body)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("server did not return after shutdown")
	}
	ln, err := net.Listen("tcp", strings.TrimPrefix(url, "http://"))
	if err != nil {
		t.Fatalf("listener was not released: %v", err)
	}
	ln.Close()
}

func TestServeReusesCompatibleInstance(t *testing.T) {
	_, url, instance, _ := startLifecycleServer(t)
	err := Serve(strings.TrimPrefix(url, "http://"), instance.Workspace, false, func() *Server {
		t.Error("second launch loaded the workspace")
		return New(nil, "", nil)
	})
	if err != nil {
		t.Fatalf("reuse: %v", err)
	}
}

func TestServeRejectsOtherWorkspace(t *testing.T) {
	_, url, instance, _ := startLifecycleServer(t)
	instance.OutputDir = t.TempDir()
	err := Serve(strings.TrimPrefix(url, "http://"), instance.Workspace, false, func() *Server {
		t.Error("conflicting launch loaded the workspace")
		return New(nil, "", nil)
	})
	if err == nil || !strings.Contains(err.Error(), "different application, protocol, executable or workspace") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProbeRejectsIncompatibleInstance(t *testing.T) {
	want, err := currentInstance(Workspace{InputDir: t.TempDir(), OutputDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"application", "protocol", "executable", "input", "output", "html", "redirect", "closing"} {
		t.Run(field, func(t *testing.T) {
			got := want
			switch field {
			case "application":
				got.Application = "another-app"
			case "protocol":
				got.Protocol++
			case "executable":
				got.Executable += ".other"
			case "input":
				got.InputDir += ".other"
			case "output":
				got.OutputDir += ".other"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch field {
				case "html":
					io.WriteString(w, "<html>old version</html>")
				case "redirect":
					http.Redirect(w, r, "/login", http.StatusFound)
				case "closing":
					http.Error(w, "closing", http.StatusServiceUnavailable)
				default:
					writeJSON(w, http.StatusOK, got)
				}
			}))
			defer server.Close()
			if err := probeInstance(server.URL, want); err == nil {
				t.Fatal("incompatible instance accepted")
			}
		})
	}
}

func TestBrowserURL(t *testing.T) {
	for addr, want := range map[string]string{
		":8765":          "http://127.0.0.1:8765",
		"0.0.0.0:8765":   "http://127.0.0.1:8765",
		"[::]:8765":      "http://[::1]:8765",
		"127.0.0.1:8765": "http://127.0.0.1:8765",
		"localhost:8765": "http://localhost:8765",
		"[::1]:8765":     "http://[::1]:8765",
	} {
		if got := browserURL(addr); got != want {
			t.Errorf("browserURL(%q) = %q, want %q", addr, got, want)
		}
	}
}
