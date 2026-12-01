package runner

import (
	"context"
	"io"
	"sync"
	"time"
)

// Task is a unit of concurrent work.
type Task struct {
	ID        string
	AppPath   string
	Args      []string
	Stage     int
	DependsOn []string
}

// Options controls concurrent execution.
type Options struct {
	Parallelism int           // <= 1 means sequential
	FailFast    bool          // cancel the whole run on the first failure
	Timeout     time.Duration // per-task timeout (0 = no limit)
}

// RunAll executes tasks concurrently (up to Parallelism at a time) and returns
// one Result per task, in input order. w(id) returns the output sink for a
// task. onDone, if non-nil, is invoked exactly once per task as it completes
// (from a worker goroutine; it must be safe for concurrent use).
func RunAll(ctx context.Context, tasks []Task, w func(id string) io.Writer, opts Options, onDone func(i int, r Result)) []Result {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([]Result, len(tasks))

	if opts.Parallelism <= 1 {
		for i, t := range tasks {
			if runCtx.Err() != nil {
				results[i] = skipped(runCtx)
				callDone(onDone, i, results[i])
				continue
			}
			tc, tcancel := taskContext(runCtx, opts.Timeout)
			results[i] = Run(tc, t.AppPath, t.Args, w(t.ID))
			tcancel()
			if opts.FailFast && !results[i].Success {
				cancel()
			}
			callDone(onDone, i, results[i])
		}
		return results
	}

	jobs := make(chan int, len(tasks))
	for i := range tasks {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	for n := 0; n < opts.Parallelism; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				if runCtx.Err() != nil {
					results[idx] = skipped(runCtx)
					callDone(onDone, idx, results[idx])
					continue
				}
				tc, tcancel := taskContext(runCtx, opts.Timeout)
				results[idx] = Run(tc, tasks[idx].AppPath, tasks[idx].Args, w(tasks[idx].ID))
				tcancel()
				if opts.FailFast && !results[idx].Success {
					cancel()
				}
				callDone(onDone, idx, results[idx])
			}
		}()
	}
	wg.Wait()
	return results
}

func skipped(ctx context.Context) Result {
	return Result{StartTime: time.Now(), Skipped: true, Error: ctx.Err()}
}

func taskContext(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}
	return ctx, func() {}
}

func callDone(onDone func(int, Result), i int, r Result) {
	if onDone != nil {
		onDone(i, r)
	}
}
