//go:build windows

package runner

import (
	"context"
	"io"
	"testing"
	"time"
)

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
