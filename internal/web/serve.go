package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Workspace identifies the paths used by a web instance.
type Workspace struct {
	InputDir  string `json:"inputDir"`
	OutputDir string `json:"outputDir"`
}

type instanceInfo struct {
	Application string `json:"application"`
	Protocol    int    `json:"protocol"`
	Executable  string `json:"executable"`
	Workspace
}

func currentInstance(workspace Workspace) (instanceInfo, error) {
	executable, err := os.Executable()
	if err != nil {
		return instanceInfo{}, err
	}
	input, err := filepath.Abs(workspace.InputDir)
	if err != nil {
		return instanceInfo{}, err
	}
	output, err := filepath.Abs(workspace.OutputDir)
	if err != nil {
		return instanceInfo{}, err
	}
	return instanceInfo{
		Application: "orchestrator",
		Protocol:    1,
		Executable:  executable,
		Workspace:   Workspace{InputDir: input, OutputDir: output},
	}, nil
}

// Serve loads a workspace only after acquiring its listener. A second launch
// reopens a compatible instance without loading or overwriting its registry.
func Serve(addr string, workspace Workspace, openBrowser bool, load func() *Server) error {
	instance, err := currentInstance(workspace)
	if err != nil {
		return fmt.Errorf("identify instance: %w", err)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if !addressInUse(err) {
			return err
		}
		url := browserURL(addr)
		if probeErr := probeInstance(url, instance); probeErr != nil {
			return fmt.Errorf("%w; cannot reuse listener: %v; exit the old instance or use another -addr", err, probeErr)
		}
		log.Printf("reusing orchestrator web UI at %s", url)
		if openBrowser {
			return openURL(url)
		}
		return nil
	}
	defer ln.Close()

	srv := load()
	url := browserURL(ln.Addr().String())
	log.Printf("orchestrator web UI at %s", url)
	if openBrowser {
		go func() {
			if err := openURL(url); err != nil {
				log.Printf("open browser (%s): %v", url, err)
			}
		}()
	}
	return serveListener(ln, srv, instance)
}

func browserURL(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr
	}
	switch host {
	case "", "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func samePath(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func probeInstance(url string, want instanceInfo) error {
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Timeout:   time.Second,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Get(url + "/api/instance")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("instance endpoint returned HTTP %d", resp.StatusCode)
	}
	var got instanceInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<10)).Decode(&got); err != nil {
		return fmt.Errorf("unrecognized instance: %w", err)
	}
	if got.Application != want.Application || got.Protocol != want.Protocol ||
		!samePath(got.Executable, want.Executable) ||
		!samePath(got.InputDir, want.InputDir) || !samePath(got.OutputDir, want.OutputDir) {
		return fmt.Errorf("different application, protocol, executable or workspace")
	}
	return nil
}

func serveListener(ln net.Listener, srv *Server, instance instanceInfo) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/instance", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		srv.mu.Lock()
		closing := srv.closing
		srv.mu.Unlock()
		if closing {
			http.Error(w, "orchestrator is shutting down", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, instance)
	})
	mux.Handle("/", srv.Handler())
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	serveDone := make(chan struct{})
	shutdownDone := make(chan error, 1)
	go func() {
		select {
		case <-srv.shutdown:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			err := server.Shutdown(ctx)
			if err != nil {
				err = errors.Join(err, server.Close())
			}
			shutdownDone <- err
		case <-serveDone:
		}
	}()
	err := server.Serve(ln)
	close(serveDone)
	if errors.Is(err, http.ErrServerClosed) {
		return <-shutdownDone
	}
	return err
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// A custom header blocks cross-origin forms and non-preflighted fetches.
	origin := r.Header.Get("Origin")
	if r.Header.Get("X-Orchestrator-Client") != "web" ||
		(origin != "" && origin != "http://"+r.Host && origin != "https://"+r.Host) {
		http.Error(w, "shutdown requires a same-origin client", http.StatusForbidden)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		http.Error(w, "tasks are running; stop them before exiting", http.StatusConflict)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"shuttingDown": true})
	if !s.closing {
		s.closing = true
		close(s.shutdown)
	}
}

func openURL(url string) error {
	// Server 2019 may default to IE11, which cannot run the Vue UI.
	for _, p := range chromeCandidates() {
		if _, err := os.Stat(p); err == nil {
			return startBrowser(exec.Command(p, url))
		}
	}
	return startBrowser(exec.Command("cmd", "/c", "start", "", url))
}

func startBrowser(cmd *exec.Cmd) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func chromeCandidates() []string {
	var out []string
	for _, base := range []string{
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
		os.Getenv("LocalAppData"),
	} {
		if base != "" {
			out = append(out, filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	return out
}
