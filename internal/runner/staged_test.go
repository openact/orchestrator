//go:build windows

package runner

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"
)

func TestRunStagedOrder(t *testing.T) {
	tasks := []Task{
		{ID: "a", Stage: 1, AppPath: "cmd.exe", Args: []string{"/c", "echo a"}},
		{ID: "b", Stage: 0, AppPath: "cmd.exe", Args: []string{"/c", "echo b"}},
		{ID: "c", Stage: 2, AppPath: "cmd.exe", Args: []string{"/c", "echo c"}},
		{ID: "d", Stage: 0, AppPath: "cmd.exe", Args: []string{"/c", "echo d"}},
	}
	var mu sync.Mutex
	var order []int
	w := func(string) io.Writer { return io.Discard }
	res := RunStaged(context.Background(), tasks, w, Options{Parallelism: 1}, nil,
		func(stage int, indices []int) {
			mu.Lock()
			order = append(order, stage)
			mu.Unlock()
		})
	for i, r := range res {
		if !r.Success {
			t.Fatalf("task %d failed: %+v", i, r)
		}
	}
	if len(order) != 3 || order[0] != 0 || order[1] != 1 || order[2] != 2 {
		t.Fatalf("stage order = %v, want [0 1 2]", order)
	}
}

func TestRunStagedFailFastSkipsLaterStages(t *testing.T) {
	tasks := []Task{
		{ID: "bad", Stage: 0, AppPath: "cmd.exe", Args: []string{"/c", "exit", "1"}},
		{ID: "ok", Stage: 0, AppPath: "cmd.exe", Args: []string{"/c", "echo ok"}},
		{ID: "later", Stage: 1, AppPath: "cmd.exe", Args: []string{"/c", "echo later"}},
	}
	w := func(string) io.Writer { return io.Discard }
	res := RunStaged(context.Background(), tasks, w, Options{Parallelism: 1, FailFast: true}, nil, nil)
	if res[0].Success {
		t.Fatalf("task 0 should fail: %+v", res[0])
	}
	if !res[1].Skipped {
		t.Fatalf("task 1 (same stage, after fail-fast) should be skipped: %+v", res[1])
	}
	if !res[2].Skipped {
		t.Fatalf("task 2 (later stage) should be skipped: %+v", res[2])
	}
}

func TestRunStagedConcurrentWithinStage(t *testing.T) {
	// Two ~2s sleeps in the same stage must finish ~2s (parallel), and a later
	// stage must wait for them.
	tasks := []Task{
		{ID: "a", Stage: 0, AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "3", "127.0.0.1"}},
		{ID: "b", Stage: 0, AppPath: "cmd.exe", Args: []string{"/c", "ping", "-n", "3", "127.0.0.1"}},
		{ID: "c", Stage: 1, AppPath: "cmd.exe", Args: []string{"/c", "echo c"}},
	}
	w := func(string) io.Writer { return io.Discard }
	start := time.Now()
	res := RunStaged(context.Background(), tasks, w, Options{Parallelism: 2}, nil, nil)
	elapsed := time.Since(start)
	for i, r := range res {
		if !r.Success {
			t.Fatalf("task %d failed: %+v", i, r)
		}
	}
	if elapsed > 3500*time.Millisecond {
		t.Fatalf("staged parallel run took %v, want ~2s", elapsed)
	}
}
