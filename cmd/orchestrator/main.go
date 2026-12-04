// Command orchestrator is the entrypoint: web UI (default) or headless run
// (-headless). It loads a tasklist CSV and runs selected tasks.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/openact/kit/cli"
	"github.com/openact/orchestrator/internal/core"
	"github.com/openact/orchestrator/internal/logfile"
	"github.com/openact/orchestrator/internal/runner"
	"github.com/openact/orchestrator/internal/store"
	"github.com/openact/orchestrator/internal/web"
)

var version = "dev"

func main() {
	common := cli.RegisterCommonFlags()
	showVersion := flag.Bool("version", false, "print version and exit")
	runHeadless := flag.Bool("headless", false, "run tasks and exit (no web UI)")
	addr := flag.String("addr", "127.0.0.1:8765", "HTTP listen address")
	noBrowser := flag.Bool("no-browser", false, "do not open browser")
	runIDs := flag.String("run", "", "comma-separated task IDs to run (default: all enabled)")
	tasklist := flag.String("tasklist", "", "tasklist CSV path (default: <input-dir>/tasklist.csv)")
	jobs := flag.Int("jobs", 1, "number of tasks to run concurrently (1 = sequential)")
	timeout := flag.Duration("timeout", 0, "per-task timeout (0 = no limit)")
	flag.Parse()

	// The orchestrator's runtime data dir is ".work" (hidden). An explicit
	// -output-dir still wins; a legacy "output" dir is migrated once.
	if !flagWasSet("output-dir") {
		common.OutputDir = ".work"
		migrateLegacyOutputDir()
	}

	if *showVersion {
		fmt.Println("orchestrator", version)
		return
	}

	paths, err := common.Resolve()
	if err != nil {
		fatalf("resolve paths: %v", err)
	}
	// The kit always creates <output>/.work; with output ".work" that would be
	// ".work/.work" — drop it when empty.
	if filepath.Base(paths.OutputDir) == ".work" {
		_ = os.Remove(paths.WorkDir)
	}

	if *runHeadless {
		headless(paths, *runIDs, *tasklist, *jobs, *timeout)
		return
	}
	serveMode(paths, *addr, !*noBrowser)
}

func serveMode(paths *cli.ResolvedPaths, addr string, openBrowser bool) {
	workspace := web.Workspace{InputDir: paths.InputDir, OutputDir: paths.OutputDir}
	if err := web.Serve(addr, workspace, openBrowser, func() *web.Server {
		return loadServer(paths)
	}); err != nil {
		fatalf("serve: %v", err)
	}
}

func loadServer(paths *cli.ResolvedPaths) *web.Server {
	reg := loadRegistry(paths.OutputDir)
	_ = reg.Scan(paths.InputDir)
	reg.Prune()

	csvPath := filepath.Join(paths.InputDir, core.TasklistFilename)
	srv := web.New(nil, paths.OutputDir, reg)
	srv.SetInputDir(paths.InputDir)

	// Priority: last active list → input/tasklist.csv → the only CSV in input.
	candidates := []string{reg.ActivePath(), csvPath}
	if singles := inputCSVs(paths.InputDir); len(singles) == 1 {
		candidates = append(candidates, singles[0])
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		tl, err := core.LoadTasklist(candidate)
		if err != nil {
			if !errors.Is(err, core.ErrTasklistNotFound) {
				srv.SetLoadError(err.Error())
			}
			continue
		}
		reg.Touch(store.Entry{Path: tl.Path, ModTime: tl.ModTime})
		reg.SetActive(tl.Path)
		srv.SetTasklist(tl)
		break
	}
	_ = reg.Save()
	srv.StartWatcher()
	return srv
}

// inputCSVs returns the .csv files directly under dir.
func inputCSVs(dir string) []string {
	items, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, it := range items {
		if it.IsDir() || !strings.EqualFold(filepath.Ext(it.Name()), ".csv") {
			continue
		}
		out = append(out, filepath.Join(dir, it.Name()))
	}
	return out
}

// flagWasSet reports whether the named flag was explicitly passed.
func flagWasSet(name string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

// migrateLegacyOutputDir renames a sibling "output" dir to ".work" when the
// new dir does not exist yet, preserving the registry, run history and logs.
func migrateLegacyOutputDir() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	base := filepath.Dir(exe)
	newDir := filepath.Join(base, ".work")
	oldDir := filepath.Join(base, "output")
	if _, err := os.Stat(newDir); !os.IsNotExist(err) {
		return
	}
	if _, err := os.Stat(oldDir); err != nil {
		return
	}
	_ = os.Rename(oldDir, newDir)
}

func loadRegistry(outputDir string) *store.Registry {
	path := filepath.Join(outputDir, "workspace.json")
	reg, err := store.Load(path)
	if err != nil {
		fmt.Printf("⚠️  could not load registry: %v\n", err)
		return store.New(path)
	}
	return reg
}

func headless(paths *cli.ResolvedPaths, runIDs, tasklist string, jobs int, timeout time.Duration) {
	csvPath := tasklist
	if csvPath == "" {
		csvPath = filepath.Join(paths.InputDir, core.TasklistFilename)
	}
	tl, err := core.LoadTasklist(csvPath)
	if err != nil {
		fatalf("load tasklist: %v", err)
	}

	tasks := selectTasks(tl.Tasks, runIDs)
	if len(tasks) == 0 {
		fmt.Printf("⚠️  no enabled tasks in %s\n", csvPath)
		fmt.Println("   编辑该 CSV 添加并启用任务，或运行 `orchestrator`（不带参数）打开网页界面添加。")
		os.Exit(1)
	}
	for _, t := range tasks {
		if err := t.Validate(); err != nil {
			fatalf("invalid task: %v", err)
		}
	}

	fmt.Printf("📋 orchestrator — %d task(s), %d stage(s):\n", len(tasks), core.DistinctStages(tasks))
	for i, t := range tasks {
		fmt.Printf("   %d. [S%d] [%s] %s\n", i+1, t.Stage, t.ID, t.TaskName)
	}
	fmt.Println(strings.Repeat("=", 60))

	runID := time.Now().Format("20060102T150405.000")
	runLog := openRunLog(paths.OutputDir, runID)
	if runLog != nil {
		defer runLog.Close()
	}

	rts := make([]runner.Task, len(tasks))
	for i, t := range tasks {
		rts[i] = runner.Task{ID: t.ID, AppPath: t.AppPath, Args: core.BuildArgs(t), Stage: int(t.Stage), DependsOn: t.DependsOnList()}
	}
	writer := func(id string) io.Writer { return runWriter(os.Stdout, runLog) }

	start := time.Now()
	results, err := runner.RunDAG(context.Background(), rts, writer, runner.Options{Parallelism: jobs, Timeout: timeout}, nil,
		func(level int, indices []int) {
			fmt.Printf("\n▶ Level %d (%d task(s))\n", level+1, len(indices))
			for _, idx := range indices {
				fmt.Printf("▶ [%s] %s\n", tasks[idx].ID, tasks[idx].TaskName)
			}
		})
	if err != nil {
		fatalf("run: %v", err)
	}

	failed := 0
	for i, r := range results {
		switch {
		case r.Success:
			fmt.Printf("✅ [%s] done (%.1fs)\n", tasks[i].ID, r.Duration.Seconds())
		case r.Stopped:
			fmt.Printf("⏹  [%s] stopped (%.1fs)\n", tasks[i].ID, r.Duration.Seconds())
		case r.Skipped:
			fmt.Printf("⏭  [%s] skipped\n", tasks[i].ID)
		default:
			failed++
			fmt.Printf("❌ [%s] failed (%.1fs): %v\n", tasks[i].ID, r.Duration.Seconds(), r.Error)
		}
	}

	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Summary: %d total, %d failed, %.2fs\n", len(tasks), failed, time.Since(start).Seconds())
	if failed > 0 {
		os.Exit(1)
	}
	fmt.Println("✅ all tasks completed")
}

func openRunLog(outputDir, runID string) *os.File {
	f, err := logfile.Open(outputDir, runID, time.Now())
	if err != nil {
		fmt.Printf("⚠️  could not open log file: %v\n", err)
		return nil
	}
	fmt.Printf("📝 log: %s\n", f.Name())
	return f
}

func runWriter(stdout io.Writer, logFile *os.File) io.Writer {
	if logFile == nil {
		return stdout
	}
	return io.MultiWriter(stdout, logFile)
}

func selectTasks(tasks []*core.Task, runIDs string) []*core.Task {
	ids := splitComma(runIDs)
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
		if _, dup := byID[t.ID]; !dup {
			byID[t.ID] = t
		}
	}
	var out []*core.Task
	for _, id := range ids {
		if t, ok := byID[id]; ok {
			out = append(out, t)
		} else {
			fmt.Printf("⚠️  task not found: %s\n", id)
		}
	}
	return out
}

func splitComma(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func fatalf(format string, a ...any) {
	fmt.Printf("❌ "+format+"\n", a...)
	os.Exit(1)
}
