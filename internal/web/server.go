// Package web implements the HTTP transport: a thin adapter that exposes the
// core tasklist and the runner over REST + SSE.
package web

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/openact/orchestrator/internal/core"
	"github.com/openact/orchestrator/internal/events"
	"github.com/openact/orchestrator/internal/logfile"
	"github.com/openact/orchestrator/internal/runlog"
	"github.com/openact/orchestrator/internal/runner"
	"github.com/openact/orchestrator/internal/store"
)

//go:embed static
var staticFiles embed.FS

// Server serves the tasklist and run control over HTTP.
type Server struct {
	mu        sync.Mutex
	tasks     []*core.Task
	outputDir string
	registry  *store.Registry
	bus       *events.Bus
	runs      *runlog.Store
	running   bool
	loadError string
	cancel    context.CancelFunc
	closing   bool
	shutdown  chan struct{}
}

// New creates a Server over an initial tasklist. outputDir, when non-empty,
// is where run log files are written (lazily, at run start). registry may be
// nil, in which case the tasklist-list endpoints return an empty list.
func New(tasks []*core.Task, outputDir string, registry *store.Registry) *Server {
	if tasks == nil {
		tasks = []*core.Task{}
	}
	s := &Server{tasks: tasks, outputDir: outputDir, registry: registry, bus: events.New(256), shutdown: make(chan struct{})}
	if outputDir != "" {
		s.runs = runlog.Open(outputDir)
	}
	return s
}

// SetTasks replaces the tasklist (used when a tasklist is (re)loaded).
func (s *Server) SetTasks(tasks []*core.Task) {
	s.mu.Lock()
	s.tasks = tasks
	s.mu.Unlock()
}

// SetLoadError records the tasklist load error (empty = none), surfaced via
// /api/state so the UI can show it.
func (s *Server) SetLoadError(err string) {
	s.mu.Lock()
	s.loadError = err
	s.mu.Unlock()
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(staticFiles, "static")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/tasks", s.handleTasks)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/run", s.handleRun)
	mux.HandleFunc("/api/stop", s.handleStop)
	mux.HandleFunc("/api/shutdown", s.handleShutdown)
	mux.HandleFunc("/api/events", s.handleEvents)
	mux.HandleFunc("/api/lists", s.handleLists)
	mux.HandleFunc("/api/lists/activate", s.handleListActivate)
	mux.HandleFunc("/api/lists/remove", s.handleListRemove)
	mux.HandleFunc("/api/browse-file", s.handleBrowseFile)
	mux.HandleFunc("/api/browse-dir", s.handleBrowseDir)
	mux.HandleFunc("/api/validate-path", s.handleValidatePath)
	mux.HandleFunc("/api/runs", s.handleRuns)
	mux.HandleFunc("/api/runs/log", s.handleRunLog)
	return mux
}

func (s *Server) isRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Server) currentTasks() []*core.Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tasks
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.currentTasks())
	case http.MethodPost:
		s.saveTasks(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) saveTasks(w http.ResponseWriter, r *http.Request) {
	var tasks []*core.Task
	if err := json.NewDecoder(r.Body).Decode(&tasks); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	for _, t := range tasks {
		if t == nil {
			http.Error(w, "task cannot be null", http.StatusBadRequest)
			return
		}
	}
	path := s.activeCSVPath()
	if path == "" {
		http.Error(w, "no tasklist loaded", http.StatusBadRequest)
		return
	}
	for _, t := range tasks {
		t.SourceFile = path
	}
	if err := core.SaveTasklist(tasks, path); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.SetTasks(tasks)
	s.bus.Publish("csvReloaded", map[string]string{"path": path})
	writeJSON(w, http.StatusOK, map[string]any{"status": "saved", "count": len(tasks)})
}

func (s *Server) activeCSVPath() string {
	if s.registry != nil {
		if p := s.registry.ActivePath(); p != "" {
			return p
		}
	}
	tasks := s.currentTasks()
	if len(tasks) > 0 {
		return tasks[0].SourceFile
	}
	return ""
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	loadErr := s.loadError
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"running": s.isRunning(), "error": loadErr})
}

func (s *Server) handleLists(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.registry == nil {
		writeJSON(w, http.StatusOK, map[string]any{"active": "", "lists": []store.Entry{}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"active": s.registry.ActivePath(), "lists": s.registry.Entries()})
}

func (s *Server) handleListActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	running := s.running
	s.mu.Unlock()
	if running {
		http.Error(w, "already running", http.StatusConflict)
		return
	}

	var body struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}

	tl, err := core.LoadTasklist(body.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.SetTasks(tl.Tasks)
	if s.registry != nil {
		s.registry.Upsert(store.Entry{Path: tl.Path, ModTime: tl.ModTime})
		s.registry.SetActive(tl.Path)
		_ = s.registry.Save()
	}
	s.bus.Publish("csvReloaded", map[string]string{"path": tl.Path})
	writeJSON(w, http.StatusOK, map[string]any{"path": tl.Path, "count": len(tl.Tasks)})
}

func (s *Server) handleListRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	if s.registry != nil {
		s.registry.Remove(path)
		_ = s.registry.Save()
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": true})
}

// GET /api/browse-file?title=...&initial=... — native file-open dialog.
func (s *Server) handleBrowseFile(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")
	initial := r.URL.Query().Get("initial")
	path, err := browseFile(title, initial)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": path})
}

// GET /api/browse-dir?title=...&initial=... — native folder-browser dialog.
func (s *Server) handleBrowseDir(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Query().Get("title")
	initial := r.URL.Query().Get("initial")
	path, err := browseDir(title, initial)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": path})
}

// GET /api/validate-path?path=...&kind=file|dir&mustExist=false — checks a path
// exists and is the expected kind. Empty paths are valid; mustExist=false
// allows a missing path (e.g. an output dir the app creates).
func (s *Server) handleValidatePath(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mustExist := r.URL.Query().Get("mustExist") != "false"
	ok, reason := core.ValidatePath(r.URL.Query().Get("path"), r.URL.Query().Get("kind"), mustExist)
	writeJSON(w, http.StatusOK, map[string]any{"ok": ok, "error": reason})
}

// GET /api/runs — list recorded runs, newest first.
func (s *Server) handleRuns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.runs == nil {
		writeJSON(w, http.StatusOK, []runlog.Record{})
		return
	}
	records, err := s.runs.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

// GET /api/runs/log?id=... — the recorded run's log file content.
func (s *Server) handleRunLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := r.URL.Query().Get("id")
	if id == "" || s.runs == nil {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	rec, err := s.runs.Get(id)
	if err != nil {
		http.Error(w, "run not found", http.StatusNotFound)
		return
	}
	b, err := os.ReadFile(rec.LogFile)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write(b)
}

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.Lock()
	if s.closing {
		s.mu.Unlock()
		http.Error(w, "orchestrator is shutting down", http.StatusServiceUnavailable)
		return
	}
	if s.running {
		s.mu.Unlock()
		http.Error(w, "already running", http.StatusConflict)
		return
	}
	s.running = true
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.mu.Unlock()

	var body struct {
		IDs         []string `json:"ids"`
		Parallelism int      `json:"parallelism"`
		FailFast    bool     `json:"failFast"`
		TimeoutSecs int      `json:"timeoutSecs"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	tasks := s.selectTasks(body.IDs)
	if len(tasks) == 0 {
		s.mu.Lock()
		s.running = false
		s.cancel = nil
		s.mu.Unlock()
		http.Error(w, "no tasks to run", http.StatusBadRequest)
		return
	}

	opts := runner.Options{
		Parallelism: body.Parallelism,
		FailFast:    body.FailFast,
		Timeout:     time.Duration(body.TimeoutSecs) * time.Second,
	}
	if opts.Parallelism < 1 {
		opts.Parallelism = 1
	}

	writeJSON(w, http.StatusOK, map[string]any{"started": true, "count": len(tasks)})
	go s.runTasks(ctx, cancel, tasks, opts)
}

func (s *Server) selectTasks(ids []string) []*core.Task {
	tasks := s.currentTasks()
	if len(ids) == 0 {
		var out []*core.Task
		for _, t := range tasks {
			if t.Enabled {
				out = append(out, t)
			}
		}
		return out
	}
	byID := make(map[string]*core.Task, len(tasks))
	for _, t := range tasks {
		byID[t.ID] = t
	}
	var out []*core.Task
	for _, id := range ids {
		if t, ok := byID[id]; ok {
			out = append(out, t)
		}
	}
	return out
}

func (s *Server) runTasks(ctx context.Context, cancel context.CancelFunc, tasks []*core.Task, opts runner.Options) {
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf("internal panic: %v", r)
			log.Printf("%s", msg)
			s.bus.Publish("log", map[string]any{"id": "orchestrator", "text": msg})
		}
		cancel()
		s.mu.Lock()
		s.running = false
		s.cancel = nil
		s.mu.Unlock()
		s.bus.Publish("done", map[string]any{})
	}()

	runStart := time.Now()
	runLog := s.openRunLog(tasks)
	if runLog != nil {
		defer runLog.Close()
		s.bus.Publish("logfile", map[string]any{"path": runLog.Name()})
	}

	s.bus.Publish("start", map[string]any{"total": len(tasks), "stages": core.DistinctStages(tasks)})
	for _, t := range tasks {
		s.bus.Publish("taskStatus", map[string]any{"id": t.ID, "status": "waiting"})
	}

	rts := make([]runner.Task, len(tasks))
	for i, t := range tasks {
		rts[i] = runner.Task{ID: t.ID, AppPath: t.AppPath, Args: core.BuildArgs(t), Stage: int(t.Stage), DependsOn: t.DependsOnList()}
	}

	writer := func(id string) io.Writer {
		var w io.Writer = &logWriter{bus: s.bus, taskID: id}
		if runLog != nil {
			w = io.MultiWriter(w, runLog)
		}
		return w
	}

	var completed int32
	results, err := runner.RunDAG(ctx, rts, writer, opts,
		func(i int, r runner.Result) {
			n := atomic.AddInt32(&completed, 1)
			s.bus.Publish("progress", map[string]any{"current": n, "total": len(tasks)})
			s.bus.Publish("taskStatus", map[string]any{
				"id":       tasks[i].ID,
				"status":   statusOf(r),
				"duration": fmt.Sprintf("%.1fs", r.Duration.Seconds()),
				"error":    errString(r.Error),
			})
		},
		func(level int, indices []int) {
			for _, idx := range indices {
				s.bus.Publish("taskStatus", map[string]any{"id": tasks[idx].ID, "status": "running"})
			}
		})
	if err != nil {
		s.bus.Publish("log", map[string]any{"id": "orchestrator", "text": "run aborted: " + err.Error()})
		for _, t := range tasks {
			s.bus.Publish("taskStatus", map[string]any{"id": t.ID, "status": "failed", "error": err.Error()})
		}
		return
	}
	s.recordRun(tasks, results, runLog, runStart)
}

func statusOf(r runner.Result) string {
	switch {
	case r.Success:
		return "done"
	case r.Skipped:
		return "skipped"
	case r.Stopped:
		return "stopped"
	default:
		return "failed"
	}
}

// recordRun persists a completed run's metadata and per-task timings.
func (s *Server) recordRun(tasks []*core.Task, results []runner.Result, runLog *os.File, start time.Time) {
	if s.runs == nil {
		return
	}
	rec := &runlog.Record{
		ID:       start.Format("20060102T150405.000"),
		Start:    start,
		End:      time.Now(),
		Tasklist: tasklistPath(tasks),
		Operator: currentUser(),
		Total:    len(tasks),
	}
	rec.Duration = rec.End.Sub(start).Seconds()
	if runLog != nil {
		rec.LogFile = runLog.Name()
	}
	for i, r := range results {
		t := tasks[i]
		status := statusOf(r)
		if status == "failed" {
			rec.Failed++
		}
		rec.Tasks = append(rec.Tasks, runlog.Task{
			ID:       t.ID,
			Name:     t.TaskName,
			Stage:    int(t.Stage),
			Status:   status,
			Start:    r.StartTime,
			End:      r.StartTime.Add(r.Duration),
			Duration: r.Duration.Seconds(),
			Error:    errString(r.Error),
			AppPath:  t.AppPath,
			Params:   t.ExtraArgs,
		})
	}
	if err := s.runs.Save(rec); err != nil {
		log.Printf("save run record: %v", err)
	}
}

// currentUser returns the OS username that launched the orchestrator.
func currentUser() string {
	if u := os.Getenv("USERNAME"); u != "" {
		return u
	}
	return os.Getenv("USER")
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel == nil {
		http.Error(w, "not running", http.StatusConflict)
		return
	}
	cancel()
	writeJSON(w, http.StatusOK, map[string]any{"stopping": true})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch, cancel := s.bus.Subscribe()
	defer cancel()

	// Snapshot, then recent events, then live. Late joiners see current state
	// first; rare duplicates between replay and live are deduped by Seq.
	writeSSE(w, flusher, "snapshot", map[string]any{"running": s.isRunning()})
	for _, ev := range s.bus.Replay() {
		fmt.Fprintf(w, "data: %s\n\n", mustJSON(ev))
	}
	flusher.Flush()

	for {
		select {
		case ev := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", mustJSON(ev))
			flusher.Flush()
		case <-r.Context().Done():
			return
		case <-s.shutdown:
			writeSSE(w, flusher, "shutdown", map[string]any{})
			return
		}
	}
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, typ string, data any) {
	fmt.Fprintf(w, "data: %s\n\n", mustJSON(map[string]any{"type": typ, "data": data}))
	flusher.Flush()
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// logWriter forwards child output to the bus as log events.
type logWriter struct {
	bus    *events.Bus
	taskID string
}

func (w *logWriter) Write(p []byte) (int, error) {
	w.bus.Publish("log", map[string]any{"id": w.taskID, "text": string(p)})
	return len(p), nil
}

// openRunLog lazily opens a run log file. It returns nil when logging is
// disabled (empty outputDir) or the file cannot be opened.
func (s *Server) openRunLog(tasks []*core.Task) *os.File {
	if s.outputDir == "" {
		return nil
	}
	src := tasklistPath(tasks)
	f, err := logfile.Open(s.outputDir, core.TasklistBase(src), time.Now(), src)
	if err != nil {
		log.Printf("open run log: %v", err)
		return nil
	}
	return f
}

func tasklistPath(tasks []*core.Task) string {
	if len(tasks) > 0 {
		return tasks[0].SourceFile
	}
	return ""
}
