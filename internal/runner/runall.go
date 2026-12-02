package runner

import (
	"context"
	"errors"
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
	// OnTaskStart fires right before a task's process starts; cancel aborts
	// that task only. OnTaskEnd fires when the task finishes.
	OnTaskStart func(id string, cancel context.CancelFunc)
	OnTaskEnd   func(id string)
	// ShouldSkip is consulted before a task starts; returning true marks the
	// task as stopped without running it (used for "stop this queued task").
	ShouldSkip func(id string) bool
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
			if opts.ShouldSkip != nil && opts.ShouldSkip(t.ID) {
				results[i] = skippedByUser()
				callDone(onDone, i, results[i])
				continue
			}
			tc, tcancel := taskContext(runCtx, opts.Timeout)
			if opts.OnTaskStart != nil {
				opts.OnTaskStart(t.ID, tcancel)
			}
			results[i] = Run(tc, t.AppPath, t.Args, w(t.ID))
			if opts.OnTaskEnd != nil {
				opts.OnTaskEnd(t.ID)
			}
			tcancel()
			if opts.FailFast && isFailure(results[i]) {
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
				if opts.ShouldSkip != nil && opts.ShouldSkip(tasks[idx].ID) {
					results[idx] = skippedByUser()
					callDone(onDone, idx, results[idx])
					continue
				}
				tc, tcancel := taskContext(runCtx, opts.Timeout)
				if opts.OnTaskStart != nil {
					opts.OnTaskStart(tasks[idx].ID, tcancel)
				}
				results[idx] = Run(tc, tasks[idx].AppPath, tasks[idx].Args, w(tasks[idx].ID))
				if opts.OnTaskEnd != nil {
					opts.OnTaskEnd(tasks[idx].ID)
				}
				tcancel()
				if opts.FailFast && isFailure(results[idx]) {
					cancel()
				}
				callDone(onDone, idx, results[idx])
			}
		}()
	}
	wg.Wait()
	return results
}

func isFailure(r Result) bool {
	return !r.Success && !r.Skipped && !(r.Stopped && errors.Is(r.Error, context.Canceled))
}

func skipped(ctx context.Context) Result {
	return Result{StartTime: time.Now(), Skipped: true, Error: ctx.Err()}
}

// skippedByUser marks a queued task the user stopped before it started.
func skippedByUser() Result {
	return Result{StartTime: time.Now(), Skipped: true}
}

func taskContext(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}
	// Always derive a cancellable context so a single task can be stopped.
	return context.WithCancel(ctx)
}

func callDone(onDone func(int, Result), i int, r Result) {
	if onDone != nil {
		onDone(i, r)
	}
}
