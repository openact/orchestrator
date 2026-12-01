//go:build windows

package runner

import (
	"context"
	"io"
	"sync"
	"testing"
)

func TestRunDAGDependsOn(t *testing.T) {
	tasks := []Task{
		{ID: "b", AppPath: "cmd.exe", Args: []string{"/c", "echo b"}, DependsOn: []string{"a"}},
		{ID: "a", AppPath: "cmd.exe", Args: []string{"/c", "echo a"}},
		{ID: "c", AppPath: "cmd.exe", Args: []string{"/c", "echo c"}, DependsOn: []string{"b"}},
	}
	var mu sync.Mutex
	var levels []int
	w := func(string) io.Writer { return io.Discard }
	res, err := RunDAG(context.Background(), tasks, w, Options{Parallelism: 1}, nil,
		func(level int, indices []int) {
			mu.Lock()
			levels = append(levels, level)
			mu.Unlock()
		})
	if err != nil {
		t.Fatalf("RunDAG: %v", err)
	}
	for i, r := range res {
		if !r.Success {
			t.Fatalf("task %d: %+v", i, r)
		}
	}
	// a → b → c: three sequential waves.
	if len(levels) != 3 {
		t.Fatalf("levels = %v, want 3", levels)
	}
}

func TestRunDAGCycle(t *testing.T) {
	tasks := []Task{
		{ID: "a", AppPath: "cmd.exe", Args: []string{"/c", "echo a"}, DependsOn: []string{"b"}},
		{ID: "b", AppPath: "cmd.exe", Args: []string{"/c", "echo b"}, DependsOn: []string{"a"}},
	}
	w := func(string) io.Writer { return io.Discard }
	if _, err := RunDAG(context.Background(), tasks, w, Options{Parallelism: 1}, nil, nil); err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestRunDAGStageFallback(t *testing.T) {
	tasks := []Task{
		{ID: "a", Stage: 1, AppPath: "cmd.exe", Args: []string{"/c", "echo a"}},
		{ID: "b", Stage: 0, AppPath: "cmd.exe", Args: []string{"/c", "echo b"}},
	}
	var mu sync.Mutex
	var levels [][]int
	w := func(string) io.Writer { return io.Discard }
	if _, err := RunDAG(context.Background(), tasks, w, Options{Parallelism: 1}, nil,
		func(level int, indices []int) {
			mu.Lock()
			levels = append(levels, append([]int(nil), indices...))
			mu.Unlock()
		}); err != nil {
		t.Fatalf("RunDAG: %v", err)
	}
	// stage 0 (task b, index 1) runs before stage 1 (task a, index 0).
	if len(levels) != 2 || levels[0][0] != 1 || levels[1][0] != 0 {
		t.Fatalf("levels = %v", levels)
	}
}
