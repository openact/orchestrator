package runner

import (
	"context"
	"io"
	"sort"
)

// RunStaged runs tasks grouped by ascending Stage. All tasks in a stage run
// concurrently (up to Options.Parallelism), and the next stage begins only
// after the whole previous stage finishes.
//
// onDone, if non-nil, is invoked exactly once per task, with its original
// index, as it completes (from a worker goroutine; it must be safe for
// concurrent use). onStage, if non-nil, is invoked before each stage begins,
// with that stage's original indices, so the caller can mark them running.
//
// With Options.FailFast, the first failure cancels the run: the rest of the
// current stage is skipped by RunAll, and every task in later stages is marked
// skipped here.
func RunStaged(ctx context.Context, tasks []Task, w func(id string) io.Writer, opts Options, onDone func(i int, r Result), onStage func(stage int, indices []int)) []Result {
	results := make([]Result, len(tasks))

	groups := make(map[int][]int)
	for i, t := range tasks {
		groups[t.Stage] = append(groups[t.Stage], i)
	}
	stages := make([]int, 0, len(groups))
	for s := range groups {
		stages = append(stages, s)
	}
	sort.Ints(stages)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	for _, stage := range stages {
		indices := groups[stage]
		if runCtx.Err() != nil {
			for _, idx := range indices {
				results[idx] = skipped(runCtx)
				callDone(onDone, idx, results[idx])
			}
			continue
		}
		if onStage != nil {
			onStage(stage, indices)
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
