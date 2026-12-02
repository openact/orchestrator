//go:build windows

package runner

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

func TestRunAllCancelSingleTask(t *testing.T) {
	tasks := []Task{
		{ID: "slow", AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "30", "127.0.0.1"}},
		{ID: "fast", AppPath: "cmd.exe", Args: []string{"/c", "echo", "hi"}},
	}
	opts := Options{
		Parallelism: 2,
		OnTaskStart: func(id string, cancel context.CancelFunc) {
			if id == "slow" {
				go func() {
					time.Sleep(300 * time.Millisecond)
					cancel()
				}()
			}
		},
	}
	res := RunAll(context.Background(), tasks, func(string) io.Writer { return io.Discard }, opts, nil)
	if !res[0].Stopped {
		t.Fatalf("slow task should be stopped, got %+v", res[0])
	}
	if !res[1].Success {
		t.Fatalf("fast task should succeed, got %+v", res[1])
	}
}

func TestManualStopDoesNotTriggerFailFast(t *testing.T) {
	for _, parallelism := range []int{1, 2} {
		tasks := []Task{
			{ID: "stopped", AppPath: "cmd.exe", Args: []string{"/c", "echo stopped"}},
			{ID: "other", AppPath: "cmd.exe", Args: []string{"/c", "echo other"}},
		}
		opts := Options{
			Parallelism: parallelism,
			FailFast:    true,
			OnTaskStart: func(id string, cancel context.CancelFunc) {
				if id == "stopped" {
					cancel()
				}
			},
		}
		w := func(string) io.Writer { return io.Discard }
		res := RunAll(context.Background(), tasks, w, opts, nil)
		if !res[0].Stopped || !errors.Is(res[0].Error, context.Canceled) || !res[1].Success {
			t.Fatalf("parallelism %d: %+v", parallelism, res)
		}
		tasks[1].Stage = 1
		res, err := RunDAG(context.Background(), tasks, w, opts, nil, nil)
		if err != nil || !res[0].Stopped || !res[1].Success {
			t.Fatalf("DAG stopped unrelated later stage: %+v, %v", res, err)
		}
	}
}

func TestManualStopLeavesConcurrentTaskRunning(t *testing.T) {
	tasks := []Task{
		{ID: "stopped", AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "30", "127.0.0.1"}},
		{ID: "other", AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "2", "127.0.0.1"}},
	}
	res := RunAll(context.Background(), tasks, func(string) io.Writer { return io.Discard }, Options{
		Parallelism: 2,
		FailFast:    true,
		OnTaskStart: func(id string, cancel context.CancelFunc) {
			if id == "stopped" {
				go func() {
					time.Sleep(100 * time.Millisecond)
					cancel()
				}()
			}
		},
	}, nil)
	if !res[0].Stopped || !res[1].Success {
		t.Fatalf("single stop affected another active task: %+v", res)
	}
}

func TestTimeoutStillTriggersFailFast(t *testing.T) {
	tasks := []Task{
		{ID: "timeout", AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "30", "127.0.0.1"}},
		{ID: "later", AppPath: "cmd.exe", Args: []string{"/c", "echo later"}, Stage: 1},
	}
	res, err := RunDAG(context.Background(), tasks, func(string) io.Writer { return io.Discard },
		Options{FailFast: true, Timeout: 100 * time.Millisecond}, nil, nil)
	if err != nil || !errors.Is(res[0].Error, context.DeadlineExceeded) || !res[1].Skipped {
		t.Fatalf("timeout did not trigger fail-fast: %+v, %v", res, err)
	}
}

func TestRunAllSkipRequestedTask(t *testing.T) {
	tasks := []Task{
		{ID: "a", AppPath: "cmd.exe", Args: []string{"/c", "echo", "a"}},
		{ID: "b", AppPath: "cmd.exe", Args: []string{"/c", "echo", "b"}},
	}
	opts := Options{
		Parallelism: 1,
		ShouldSkip:  func(id string) bool { return id == "b" },
	}
	res := RunAll(context.Background(), tasks, func(string) io.Writer { return io.Discard }, opts, nil)
	if !res[0].Success {
		t.Fatalf("a should succeed, got %+v", res[0])
	}
	if !res[1].Skipped {
		t.Fatalf("b should be skipped without running, got %+v", res[1])
	}
}

func TestRunAllSequential(t *testing.T) {
	tasks := []Task{
		{ID: "a", AppPath: "cmd.exe", Args: []string{"/c", "echo a"}},
		{ID: "b", AppPath: "cmd.exe", Args: []string{"/c", "echo b"}},
	}
	w := func(string) io.Writer { return io.Discard }
	res := RunAll(context.Background(), tasks, w, Options{Parallelism: 1}, nil)
	if len(res) != 2 || !res[0].Success || !res[1].Success {
		t.Fatalf("res = %+v", res)
	}
}

func TestRunAllConcurrent(t *testing.T) {
	// Two ~2s sleeps (ping -n 3) in parallel must finish ~2s, not ~4s serial.
	tasks := []Task{
		{ID: "a", AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "3", "127.0.0.1"}},
		{ID: "b", AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "3", "127.0.0.1"}},
	}
	w := func(string) io.Writer { return io.Discard }
	start := time.Now()
	res := RunAll(context.Background(), tasks, w, Options{Parallelism: 2}, nil)
	elapsed := time.Since(start)
	if len(res) != 2 || !res[0].Success || !res[1].Success {
		t.Fatalf("res = %+v", res)
	}
	if elapsed > 3500*time.Millisecond {
		t.Fatalf("parallel run took %v, expected ~2s (serial would be ~4s)", elapsed)
	}
}

func TestRunAllFailFastSequential(t *testing.T) {
	tasks := []Task{
		{ID: "bad", AppPath: "cmd.exe", Args: []string{"/c", "exit", "1"}},
		{ID: "good", AppPath: "cmd.exe", Args: []string{"/c", "echo ok"}},
	}
	w := func(string) io.Writer { return io.Discard }
	res := RunAll(context.Background(), tasks, w, Options{Parallelism: 1, FailFast: true}, nil)
	if res[0].Success {
		t.Fatalf("task 0 should fail: %+v", res[0])
	}
	if !res[1].Skipped {
		t.Fatalf("task 1 should be skipped: %+v", res[1])
	}
}

func TestRunAllTimeout(t *testing.T) {
	tasks := []Task{{ID: "slow", AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "10", "127.0.0.1"}}}
	w := func(string) io.Writer { return io.Discard }
	res := RunAll(context.Background(), tasks, w, Options{Parallelism: 1, Timeout: 200 * time.Millisecond}, nil)
	if res[0].Success || !res[0].Stopped {
		t.Fatalf("expected stopped, got %+v", res[0])
	}
}
