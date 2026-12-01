package runner

import (
	"context"
	"fmt"
	"io"
)

// RunDAG runs tasks respecting per-task dependencies. A task with a non-empty
// DependsOn runs only after those tasks complete; a task with empty DependsOn
// runs after every task in a smaller Stage (the stage barrier). It returns an
// error (without running anything) if the dependency graph contains a cycle.
func RunDAG(ctx context.Context, tasks []Task, w func(id string) io.Writer, opts Options, onDone func(i int, r Result), onLevel func(level int, indices []int)) ([]Result, error) {
	n := len(tasks)
	byID := make(map[string]int, n)
	for i, t := range tasks {
		byID[t.ID] = i
	}
	prereqs := make([][]int, n)
	for i, t := range tasks {
		if len(t.DependsOn) > 0 {
			for _, id := range t.DependsOn {
				if j, ok := byID[id]; ok && j != i {
					prereqs[i] = append(prereqs[i], j)
				}
			}
		} else {
			for j, other := range tasks {
				if other.Stage < t.Stage {
					prereqs[i] = append(prereqs[i], j)
				}
			}
		}
	}
	levels, ok := dagLevels(n, prereqs)
	if !ok {
		return nil, fmt.Errorf("dependency cycle detected")
	}
	return runLevels(ctx, tasks, w, opts, onDone, onLevel, levels), nil
}

// dagLevels computes BFS waves of the dependency graph via Kahn's algorithm.
// ok is false when a cycle leaves some tasks unprocessed.
func dagLevels(n int, prereqs [][]int) ([][]int, bool) {
	indegree := make([]int, n)
	dependents := make([][]int, n)
	for i := 0; i < n; i++ {
		indegree[i] = len(prereqs[i])
		for _, p := range prereqs[i] {
			dependents[p] = append(dependents[p], i)
		}
	}
	var ready []int
	for i := 0; i < n; i++ {
		if indegree[i] == 0 {
			ready = append(ready, i)
		}
	}
	var levels [][]int
	done := 0
	for len(ready) > 0 {
		levels = append(levels, ready)
		done += len(ready)
		var next []int
		for _, i := range ready {
			for _, d := range dependents[i] {
				indegree[d]--
				if indegree[d] == 0 {
					next = append(next, d)
				}
			}
		}
		ready = next
	}
	return levels, done == n
}

// runLevels runs groups of task indices in order; each group runs concurrently
// (up to Parallelism). onLevel, if non-nil, fires before each group starts.
func runLevels(ctx context.Context, tasks []Task, w func(id string) io.Writer, opts Options, onDone func(i int, r Result), onLevel func(level int, indices []int), levels [][]int) []Result {
	results := make([]Result, len(tasks))
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	for li, indices := range levels {
		if runCtx.Err() != nil {
			for _, idx := range indices {
				results[idx] = skipped(runCtx)
				callDone(onDone, idx, results[idx])
			}
			continue
		}
		if onLevel != nil {
			onLevel(li, indices)
		}
		sub := make([]Task, len(indices))
		for k, idx := range indices {
			sub[k] = tasks[idx]
		}
		subResults := RunAll(runCtx, sub, w, opts, func(k int, r Result) {
			callDone(onDone, indices[k], r)
		})
		for k, idx := range indices {
			results[idx] = subResults[k]
		}
		if opts.FailFast {
			for _, idx := range indices {
				if !results[idx].Success && !results[idx].Skipped {
					cancel()
					break
				}
			}
		}
	}
	return results
}
