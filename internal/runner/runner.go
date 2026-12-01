// Package runner executes external commands with robust process lifecycle
// control (timeout/cancellation, tree termination, orphan cleanup).
package runner

import (
	"context"
	"io"
	"os"
	"os/exec"
	"time"
)

// Result reports the outcome of running one command.
type Result struct {
	StartTime time.Time
	Duration  time.Duration
	Success   bool
	Stopped   bool // cancelled mid-run (context done)
	Skipped   bool // never started (fail-fast)
	Error     error
}

// Run executes appPath with args, streaming combined stdout/stderr to w.
//
// Cancelling ctx (or a ctx deadline) terminates the whole process tree.
// A job object (where supported) ensures descendants are reaped if this
// process exits. WaitDelay bounds how long Wait blocks after the child has
// exited while descendants keep inherited pipes open.
func Run(ctx context.Context, appPath string, args []string, w io.Writer) Result {
	res := Result{StartTime: time.Now()}

	cmd := exec.Command(appPath, args...)
	applyPlatformAttrs(cmd)
	cmd.WaitDelay = 5 * time.Second
	// ORCH_INHERIT_STDIO=1 makes the child inherit this process's console
	// stdio instead of streaming through a pipe (diagnostic: some native
	// libraries, e.g. embedded DBs, behave differently with piped stdio).
	if os.Getenv("ORCH_INHERIT_STDIO") != "" {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
	} else {
		cmd.Stdout = w
		cmd.Stderr = w
	}

	job, jobErr := newJob()
	if jobErr == nil {
		defer job.close()
	}

	if err := cmd.Start(); err != nil {
		res.Duration = time.Since(res.StartTime)
		res.Error = err
		return res
	}
	if job != 0 {
		job.assign(cmd.Process)
	}

	// Terminate the whole tree when ctx is done.
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = cancelProcess(cmd.Process)
		case <-done:
		}
	}()

	err := cmd.Wait()
	close(done)
	res.Duration = time.Since(res.StartTime)

	switch {
	case err == nil:
		res.Success = true
	case ctx.Err() != nil:
		res.Stopped = true
		res.Error = ctx.Err()
	default:
		res.Error = err
	}
	return res
}

// jobHandle is an opaque OS job/group handle (0 = unavailable).
type jobHandle uintptr

func (j jobHandle) close() {
	if j == 0 {
		return
	}
	closeJob(j)
}

func (j jobHandle) assign(p *os.Process) {
	if j == 0 {
		return
	}
	assignJob(j, p)
}
